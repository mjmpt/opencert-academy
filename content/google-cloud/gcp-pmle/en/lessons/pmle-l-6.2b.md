---
id: pmle-l-6.2b
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-6.2]
lang: en
title: "Testing and continuously evaluating AI solutions"
summary: "Evaluation sets need versioning and refreshing. Continuous scoring tracks deployed quality over time. Stratified samples balance cost and coverage. Gates combine quality, segment and safety tests. Overrides expire and name an owner."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/model-registry/introduction
    title: "Introduction to Model Registry (Gemini platform)"
    checked: 2026-12-10
    expect: ["Introduction to Model Registry"]
  - url: https://docs.cloud.google.com/gemini/platform/models/safety/responsible-ai
    title: "Responsible AI (Gemini platform)"
    checked: 2026-12-10
    expect: ["Responsible AI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support summarisation model passes launch evaluation, then quality complaints rise after a prompt change and a model version bump in the same week. Nobody can separate the causes because evaluation ran only at launch on the old prompt. The ML lead institutes continuous evaluation: a versioned evaluation set, scheduled scoring of live samples, segment breakdowns and promotion gates tied to evaluation artefacts. Testing becomes a standing system rather than a launch ceremony.
:::

## What you need to know

### Offline evaluation sets that stay honest

Model evaluation in the platform frames assessment as observability for model performance, reviewing metrics after training before deployment and periodically after deployment with fresh data. An evaluation set is a versioned collection of inputs with ground truth, such as human judged labels for classification or reference answers for generative tasks. Freeze evaluation sets for comparison rounds, refresh them on a schedule that reflects population change, and keep the set identifier in every result. Stale evaluation sets certify models for a world that no longer exists.

Set design needs segment coverage and difficulty spread. Include rare but costly cases, adversarial phrasing for language systems and every important customer segment. Human labelling quality needs the same guide discipline as training labels, with disagreement review. Metrics should map to business decisions: threshold based costs for classifiers, groundedness and completeness for summarisation, error in currency for pricing. An evaluation report that cannot state its set version and segment results cannot support a promotion decision.

### Continuous evaluation after deployment

Continuous evaluation scores production samples against fresh ground truth as labels mature. Live traffic sampling, delayed labels and human review queues feed the evaluation service pattern of batch inference plus ground truth comparison. Cadence follows label delay: hourly where labels arrive fast, weekly where human judgement is the ground truth. Results trend by model version, prompt version and retrieval index version, so changes attribute correctly. The same week incident from the scenario becomes diagnosable when prompt and model versions each carry evaluation trends.

Evaluation budgets need sampling discipline. Scoring everything is expensive and often unnecessary. Stratified sampling by segment, confidence band and traffic source gives representative evidence at controlled cost. Low confidence and high impact cases deserve oversampling because they carry the risk. Record sampling rules beside results, since a biased sample produces biased trends that look precise.

### Gates, regressions and test ownership

Promotion gates consume evaluation artefacts with thresholds and segment floors, as designed in the pipeline lessons. Regression policy states how much degradation blocks promotion, how long a block lasts before retest, and who can accept a risk override with expiry. Overrides recorded without expiry become permanent exceptions nobody reviews. Test ownership sits with the model owner for metrics and thresholds, the data owner for ground truth quality and the product owner for business acceptance criteria.

Testing extends beyond metrics to contract and safety tests. Endpoint golden requests, fallback behaviour, refusal correctness and privacy checks on outputs belong in the same gate suite. A model can pass quality metrics while failing refusal policy on disallowed requests. The exam expects continuous evaluation to cover quality drift, segment performance and safety behaviour as one testing system with versioned evidence.

## How it works in practice

The evaluation plan below fixes set versions, cadence and gates before the next release train. The team treats changes to any field as a reviewed evaluation policy change.

```text
Continuous evaluation plan: support summariser
Eval set: summariser-gold-v12, refreshed monthly
Live sample: stratified by queue and confidence band
Cadence: weekly scoring as human labels mature
Gate: groundedness floor plus per queue floors
Versions scored: model id, prompt id, index id
```

The plan separates the three version axes that caused the original confusion. Weekly scoring trends each axis independently, so a prompt change shows its effect against the same model and index. Stratification keeps small queues visible in per queue floors rather than averaged away. When a gate blocks, the report travels with the release ticket and the override path requires an expiry and an owner. Review the plan monthly: set freshness, sampling adequacy as queues change and gate thresholds against incident history. Evaluation that is reviewed stays honest. Evaluation that is merely scheduled rots quietly.

Sampling design for continuous evaluation balances cost against segment truth. Stratified sampling draws volumes per queue and confidence band proportional to risk rather than traffic alone, so low volume high impact queues still produce estimates stable enough for gates. Human labelling capacity rotates across strata with disagreement tracking, and label guide changes version the gold set with bridge scoring on overlapping samples to keep trends interpretable. Automated checks score groundedness, format compliance and refusal behaviour on larger samples between human rounds, with human audits calibrating the automated metrics periodically. Trend dashboards label every axis that can move: model version, prompt version, retrieval index snapshot and evaluation set version. A quality dip correlating with an index refresh routes to search owners, while a dip correlating with prompt edits routes to the language team. Gate thresholds review quarterly against incident history, tightening where escapes occurred and loosening where false blocks starved releases without customer benefit. Evaluation then operates as a measurement programme with budgets, strata and calibration, which is why its results can overrule launch enthusiasm when production evidence disagrees with demo transcripts.

Human labelling capacity planning belongs in the evaluation budget beside compute. Gold set refreshes and live sample reviews consume expert judgement hours that must be scheduled against product deadlines, or continuous evaluation quietly degrades into automated checks nobody calibrates. The plan therefore reserves labelling sessions per quarter, tracks disagreement rates as a quality signal for the guide itself and retrains labellers when definitions shift. Automated metrics carry the frequent scoring load between human rounds, with calibration deltas reported so leaders see where automation and judgement diverge. Evaluation programmes survive when the human cost is planned as deliberately as the infrastructure cost.

### Comparison

| Testing layer | Artefact | Gate question |
| --- | --- | --- |
| Offline gold set | Versioned inputs and ground truth | Does the candidate beat the incumbent fairly |
| Live continuous scoring | Sampled production results by version | Is deployed quality holding over time |
| Segment breakdown | Per group and queue metrics | Where is harm or failure concentrated |
| Contract and safety tests | Golden requests and refusal checks | Does the system behave safely at the edges |
| Override record | Decision, owner and expiry | Who accepted which risk until when |

Testing AI solutions is a standing evidence system. Versioned gold sets prove candidates, continuous live scoring proves production behaviour, and contract tests prove edges. Ownership and override discipline keep the system honest after launch enthusiasm fades.

:::predict Prompt p9 and model m31 were deployed in the same change window. Weekly groundedness fell from 0.93 to 0.81 on a 400-case sample, while the retrieval index stayed at snapshot i44 and the evaluation set stayed at v12. What evidence should the evaluator collect next to distinguish prompt from model effects?
Score a controlled comparison that changes one version axis at a time on the same v12 cases and fixed i44 snapshot. Compare p9 with the prior prompt on m31, then compare m31 with the prior model under a fixed prompt. The weekly aggregate cannot attribute a simultaneous change, but the stable index and set remove two confounders.

Continuous evaluation also needs disciplined interpretation of delayed ground truth. If only resolved support cases receive a label, a weekly sample can overrepresent quick resolutions and omit difficult cases still open. One explanation for a metric change may be model quality; another may be a change in which cases have matured enough to score. Keep the sampling rule and label maturity distribution beside each trend, and compare like-for-like cohorts where possible. If high-impact queues have small counts, report uncertainty and collect targeted human review rather than presenting a volatile point estimate as a firm regression. Automated groundedness checks can provide frequent signals, but periodic human review should test whether those checks still match product expectations. The gate can then define which evidence blocks release, which prompts investigation and who may accept a time-limited exception. This keeps continuous scoring useful without treating every fluctuation as proof of a release failure.
:::

```oca-lab
{
  "id": "pmle-gcp-62b-evaluation-attribution",
  "type": "branch",
  "title": "Separate evaluation change effects",
  "prompt": "Use controlled comparisons to attribute the groundedness regression.",
  "start": "versions",
  "nodes": {
    "versions": {
      "prompt": "Prompt p9 and model m31 changed together. Groundedness fell from 0.93 to 0.81 on the same 400 cases; index i44 and evaluation set v12 did not change. What test best separates the causes?",
      "choices": [
        {
          "label": "Repeat the combined deployment on a larger sample and attribute any further drop to whichever change is newer.",
          "verdict": "avoid",
          "outcome": "More cases do not remove confounding",
          "explain": "Both changes remain coupled in the proposed replay. Sample size cannot identify which simultaneous change caused the difference."
        },
        {
          "label": "Compare prompts on fixed m31 and i44, then compare models with a fixed prompt and i44 on v12.",
          "verdict": "best",
          "outcome": "One axis changes in each comparison",
          "explain": "The frozen cases and index control two factors; changing one version axis at a time can distinguish prompt and model effects.",
          "next": "decision"
        }
      ]
    },
    "decision": {
      "prompt": "The controlled replay shows p9 lowers groundedness by 0.10 on both m30 and m31; changing the model shifts results by less than 0.01. What should the owner do?",
      "choices": [
        {
          "label": "Treat the prompt as the leading cause, review its affected outputs, and revise or revert p9 before re-evaluating.",
          "verdict": "best",
          "outcome": "The controlled result isolates the prompt effect",
          "explain": "The repeated prompt effect across both models is materially larger than the model difference. Inspect representative failures and test the revised prompt on the same set."
        },
        {
          "label": "Roll back m31 alone because model versions are easier to audit.",
          "verdict": "avoid",
          "outcome": "Operational convenience conflicts with measured attribution",
          "explain": "The controlled comparisons show little model effect. Reverting the model alone would leave the strong prompt-associated regression in place."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Launch only evaluation with no continuous live scoring.
- Stale gold sets certifying models for a changed population.
- Averaging away small queues or segments with high impact.
- Prompt, model and index changes evaluated as one muddy bundle.
- Overrides with no owner or expiry becoming permanent.
:::

:::exam-lens Exam focus
- Version evaluation sets and refresh them on evidence.
- Score live samples continuously as labels mature.
- Stratify sampling by risk and segment.
- Gate promotion on quality, segment and safety evidence.
- Record overrides with owners and expiry dates.
:::

## Summary

- Evaluation sets need versioning and refreshing.
- Continuous scoring tracks deployed quality over time.
- Stratified samples balance cost and coverage.
- Gates combine quality, segment and safety tests.
- Overrides expire and name an owner.
