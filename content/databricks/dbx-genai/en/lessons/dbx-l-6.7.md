---
id: dbx-l-6.7
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-6.7]
lang: en
title: "Identifying evaluation judges that require ground truth"
summary: "['Reference based judges compare outputs with known expected answers.', 'Reference free judges score intrinsic properties without expected answers.', 'Code scorers validate structures and trajectories deterministically.', 'Stale ground truth can invert scores on correct new behaviour.', 'Hybrid sets match judge classes to offline and live phase needs.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/custom-scorer-dev-workflow
    title: "Develop code-based scorers (Databricks docs)"
    checked: 2026-12-10
    expect: ["custom code-based scorers", "MLflow Tracing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A team assembles scorers for a manuals assistant. The list mixes a relevance judge, a safety judge, a correctness judge that expects known answers, and a custom code scorer checking citations. Reviewers ask which judges need ground truth supplied and which can score live traces without reference answers. The engineer must classify judges by their ground truth requirement before wiring production monitoring.

## What you need to know

### Reference based judges compare against known expectations

Some scorers need ground truth because their judgement is a comparison: expected answer text, expected facts, or expected citations supplied with the evaluation sample. Correctness style judges in reference mode ask whether the output matches what is known to be right for that input. Without the reference, the judge has nothing to compare against and the score becomes an impression. Ground truth datasets are therefore curated assets with owners, versions, and coverage discipline. Exam stems signal this class with phrases such as expected answer provided, known correct facts, or reference response. Those phrases mean the judge cannot run on bare production traffic until samples are labelled.

### Reference free judges score properties of the output itself

Other scorers judge intrinsic properties that need no expected answer: relevance of the reply to the question, safety of the content, fluency, guideline compliance, and format validity. A safety judge can screen a live response directly. A relevance judge can compare question and answer as given. Code based checks can validate citations structures, required fields, and refusal flags deterministically. These judges fit production monitoring because live traffic arrives without references. Stems describing live scoring of arbitrary user questions point at this class. Selecting judges by ground truth requirement prevents designing monitoring around references that production traffic does not carry.

### Ground truth quality caps reference based scores

A correctness judge is only as trustworthy as the references it compares against. Stale expected answers make right outputs score wrong after a corpus refresh, and thin references make partial answers score right. Ground truth curation therefore includes freshness review tied to source documents, coverage of topics and edge cases, and disagreement handling among labellers. Refresh duties belong in the evaluation lifecycle from domain three. Exam scenarios describing scores dropping after a correct corpus update often indict stale ground truth rather than the application. Check reference currency before blaming the model, prompt, or index.

### Hybrid sets cover offline depth and live breadth

Mature scorer sets combine classes deliberately. Offline evaluation uses reference based correctness for depth on labelled sets, reference free quality and safety judges for breadth, and code scorers for structure and trajectory facts. Production monitoring leans on reference free and code scorers over sampled traces, escalating surprising cases into labelled ground truth for the next offline cycle. This hybrid design is the practical answer to which judges need ground truth: name the class per scorer, its dataset requirement, and its phase fit. Exam options that demand references for every judge, or forbid references anywhere, each miss half the design space.

## How it works in practice

The example encodes scorer classes with their ground truth needs. A team extends the list with its configured judges and dataset bindings before wiring evaluation or monitoring.

```python
JUDGES = [
    {'name': 'correctness with reference', 'needs_ground_truth': True},
    {'name': 'relevance to query', 'needs_ground_truth': False},
    {'name': 'safety screen', 'needs_ground_truth': False},
    {'name': 'citation structure check', 'needs_ground_truth': 'code based'},
]
```

Classify before wiring. The correctness entry demands a labelled dataset with expected answers, so it belongs to offline evaluation and to harvested production samples once labelled. Relevance and safety entries can run over live sampled traces immediately. The citation check is code based, needing structure rules rather than human references. Hybrid sets like this explain how a team can claim both deep offline correctness evidence and broad live monitoring without contradiction. In the exam, phrases about expected answers, reference facts, or known responses mark the ground truth class. Options that run reference judges on unlabelled live traffic, or that refuse all references offline, fail the classification this objective teaches. Monitoring choices should follow the question you need to answer after launch. If the question is whether answers stayed correct, you need sampled quality scoring. If the question is whether the service stayed available and affordable, you need latency, error, and token volume signals joined by endpoint and time. Collecting every signal by default produces dashboards nobody reads, while collecting none leaves the first sign of trouble to user complaints. Match the signal to the decision it will support. Cost reviews belong in the same meeting as quality reviews. A quality fix that doubles prompt tokens, a latency fix that doubles model spend, and a traffic spike that looks like an outage all become clearest when quality, latency, error, and cost trends share one timeline aligned to change events. Teams that review cost quarterly in a finance forum discover multipliers months after engineers could have removed them. Teams that review weekly with builders present fix retry storms and context bloat while the evidence is warm. Put the four trend families on one page, mark every release and corpus event, and let the cheapest safe lever per break be decided by the people who own the components. Ground truth curation needs disagreement handling built into labelling workflow. When labellers conflict, route the case to an SME decision with rationale recorded, then update the labelling guide so the same ambiguity is decided consistently afterwards. Majority voting without rationale encodes noise as truth and teaches judges the wrong boundary. Periodic re-labelling of a frozen sample measures label drift as guidelines evolve. Exam scenarios occasionally present correctness scores falling while experts say answers improved, which usually means stale or noisy references. The disciplined response audits ground truth currency and labeller agreement before questioning the application that the references were built to judge.

### Comparison

| Judge class | Ground truth needed | Phase fit |
| --- | --- | --- |
| Correctness against expected answers | Yes, curated references per sample | Offline evaluation and labelled incident samples |
| Relevance and safety judges | No, properties of question and output | Live sampled monitoring and offline breadth |
| Guideline and format checks | Rules and thresholds, no references | Both phases, deterministic where coded |
| Code based structure checks | Expected structures and constraints | Both phases, trajectory and citation facts |

Reference requirement is a per scorer property that decides dataset needs and phase fit.

## Common pitfalls

- Running reference based correctness judges over unlabelled production traffic.
- Rejecting all ground truth and losing deep offline correctness evidence.
- Trusting scores from stale references after a corpus refresh changed truth.
- Classifying code based structure checks as human judgement tasks.
- Wiring production monitoring around references live traffic does not carry.

## Exam focus

- Classify each judge by whether it needs reference answers or facts.
- Reserve reference based correctness for labelled offline and harvested sets.
- Use reference free judges for live sampled monitoring breadth.
- Curate ground truth freshness alongside source document currency.

## Summary

- Reference based judges compare outputs with known expected answers.
- Reference free judges score intrinsic properties without expected answers.
- Code scorers validate structures and trajectories deterministically.
- Stale ground truth can invert scores on correct new behaviour.
- Hybrid sets match judge classes to offline and live phase needs.
