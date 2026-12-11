---
id: dbx-l-6.10
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.10]
lang: en
title: "Incorporating SME feedback to improve agent performance"
summary: "['SME feedback improves agents only as labelled dataset cases.', 'Defect classes route fixes to owning components and owners.', 'Expert disagreement signals missing policy or source decisions.', 'Release gates over SME cases prove fixes and stop recurrence.', 'Monitoring harvests new expert failures into the same loop.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Subject matter experts review live answers weekly and leave comments in a shared document that engineers skim when time permits. The same factual errors recur for months, and fixes ship by developer intuition. The team must incorporate SME feedback systematically into datasets, scorers, prompts, and source fixes, with owners and regression checks per feedback class.

## What you need to know

### SME feedback becomes labelled evidence, not comments

Expert review creates value when each comment is converted into a labelled case: the question, retrieved evidence, agent answer and trajectory, the expert verdict, and the expected correct behaviour. That record enters the evaluation dataset with its class, such as source gap, chunking fault, prompt fault, or expert disagreement. Skimmed comments in a shared document cannot gate releases, reproduce failures, or prove fixes. Exam stems describing recurring errors despite expert review point at this missing conversion step. The assessed habit is turning commentary into dataset cases with owners per class, then rerunning those cases after every fix.

### Route each feedback class to its owning fix

SME findings classify by component owner. A wrong source document routes to source admission. Missing governing context routes to chunking. Correct evidence misused routes to prompt instructions. Tone and format findings route to presentation layers. Safety findings route to guardrails with launch blocking priority. Routing prevents the two failure modes of expert loops: developers fixing their favourite layer regardless of evidence, and experts relitigating settled classes. The lesson tracker shows open cases by owner and class, so backlog shape is visible in reviews. Stems plant one class per incident clause. Match the fix owner to the clause and the loop becomes a work plan instead of a discussion.

### Disagreement among experts is design information

When SMEs disagree on the expected answer, the dataset records the disagreement with rationale instead of forcing a silent majority vote. Disagreement often reveals a missing policy decision, an ambiguous source, or two valid audiences needing different answers. Resolving it produces a design decision, such as authoritative source precedence from domain two, which then updates sources, prompts, or ground truth. Averaging disagreement away corrupts labels and reintroduces the argument at release time. Exam scenarios mentioning conflicting expert verdicts expect recorded rationale and an ownership decision, not a coin flip. Treat disagreement as a requirements defect found early.

### Close the loop by gating releases on SME cases

Feedback incorporation proves itself when SME labelled cases join the release gate dataset and fixes must pass them before promotion. Production monitoring samples keep harvesting new expert reviewed failures into the same loop. Metrics show recurrence by class, so leadership sees whether source fixes or prompt fixes are actually reducing expert found defects. Without gating, incorporated feedback decays into a suggestion box. The exam expects this closed loop stated plainly: capture as labelled cases, route by owner, resolve disagreements as design decisions, and gate the next release on the accumulated set. Anything less is commentary collection theatre.

## How it works in practice

The example encodes an SME case record a team would store beside the evaluation dataset. Class and owner fields are what convert a comment into a routable fix.

```python
def sme_case(question, answer, verdict, defect_class):
    owners = {
        'source gap': 'data preparation',
        'prompt misuse': 'prompt owner',
        'chunking': 'data preparation',
        'safety': 'governance owner',
    }
    return {
        'question': question,
        'answer': answer,
        'verdict': verdict,
        'class': defect_class,
        'owner': owners[defect_class],
    }
```

The record shape is the systematisation. Verdict without question and evidence cannot reproduce the failure. Defect class without owner cannot route the fix. Owner without a release gate cannot prove recurrence stopped. Extend the record with retrieved identifiers and trajectory expectations from domain six agent evaluation, and SME cases become indistinguishable in quality from engineered dataset cases, which is the goal. Review the backlog by class each cycle and staffing follows evidence, such as a source steward when source gaps dominate. In the exam, choose the option that industrialises expert feedback into labelled, owned, gated cases. Comment collection without routing or gating is the scenario defect restated. Keep evaluation and monitoring connected by using the same scorers and the same trace shape in both phases. Then a production quality drop can be compared directly with the offline result that justified release, and a scorer change does not create two different definitions of good. When a stem contrasts a pre-release experiment with live traffic analysis, that continuity is usually the intended distinction, and the wrong options swap the two phases. Cost reviews belong in the same meeting as quality reviews. A quality fix that doubles prompt tokens, a latency fix that doubles model spend, and a traffic spike that looks like an outage all become clearest when quality, latency, error, and cost trends share one timeline aligned to change events. Teams that review cost quarterly in a finance forum discover multipliers months after engineers could have removed them. Teams that review weekly with builders present fix retry storms and context bloat while the evidence is warm. Put the four trend families on one page, mark every release and corpus event, and let the cheapest safe lever per break be decided by the people who own the components. SME capacity planning closes the loop sustainably. Expert hours are the scarcest resource in the feedback system, so sampling should target high risk and high disagreement areas rather than uniform review of every answer. Publish turnaround expectations and backlog by defect class, and escalate classes whose recurrence rate stays flat despite fixes, since those signal missing source or policy decisions only leadership can settle. Protect expert time by pre labelling with scorers and presenting only cases needing judgement. Exam scenarios sometimes encode expert overload as the reason feedback decays. The professional design respects SME capacity as a budgeted input, which keeps the loop alive after launch enthusiasm fades.

### Comparison

| SME feedback stage | Artefact produced | Proof it worked |
| --- | --- | --- |
| Capture | Labelled case with evidence and verdict | Failure reproducible from the record alone |
| Classify and route | Defect class with named owner | Fix lands in the owning component |
| Resolve disagreement | Recorded rationale and design decision | Sources or ground truth updated explicitly |
| Gate and monitor | Cases in the release dataset, recurrence tracked | Recurring class stops blocking promotion |

Expert comments become improvements only as labelled, owned, gated dataset cases.

## Common pitfalls

- Collecting SME comments in documents nobody converts into dataset cases.
- Fixing the favourite layer regardless of the defect class evidence shows.
- Averaging expert disagreement away and corrupting ground truth labels.
- Shipping fixes with no regression run over the accumulated SME cases.
- Letting the same defect class recur for months with no owner tracking.

## Exam focus

- Convert SME comments into labelled cases with evidence, verdict, and class.
- Route each class to its owning component and named owner.
- Record expert disagreement rationale as design decisions to resolve.
- Gate releases on accumulated SME cases and track recurrence by class.

## Summary

- SME feedback improves agents only as labelled dataset cases.
- Defect classes route fixes to owning components and owners.
- Expert disagreement signals missing policy or source decisions.
- Release gates over SME cases prove fixes and stop recurrence.
- Monitoring harvests new expert failures into the same loop.
