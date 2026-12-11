---
id: dbx-l-3.12
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.12]
lang: en
title: "Comparing evaluation and monitoring phases of the GenAI lifecycle"
summary: "['Evaluation proves a version on labelled data before release.', 'Monitoring watches shipped behaviour under uncontrolled live traffic.', 'Offline proof expires when the corpus, traffic, or world changes.', 'Shared scorers keep phase results comparable without merging them.', 'Monitoring discoveries become the next evaluation dataset.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/production-monitoring
    title: "Set up production monitoring (Databricks docs)"
    checked: 2026-12-10
    expect: ["production monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A release review mixes two reports. One shows labelled set scores from before launch comparing prompt versions. The other shows live traffic quality sampled from production traces, latency, and token spend trending upward after a corpus update. A manager asks why both reports exist if evaluation already passed the release. The engineer must separate the evaluation phase from the monitoring phase and state what each one proves.

## What you need to know

### Evaluation proves readiness before release

Evaluation runs controlled experiments on labelled datasets before launch or promotion. Inputs are fixed, expected behaviour is known, and changes are isolated one variable at a time. Its proof carries a version scope: this prompt, model, index, and code combination met these thresholds on these samples. Evaluation answers the question should this version ship. That is why evaluation artefacts include dataset versions and scorer configurations beside scores. Exam stems describing pre release comparisons, labelled sets, or threshold gates belong to evaluation. Options that move those activities after launch, or that call live dashboards pre release evidence, confuse the phases on purpose.

### Monitoring watches behaviour after release

Monitoring observes production traffic through traces, inference logs, quality sampling, latency, errors, and cost signals. Inputs are uncontrolled and expectations are statistical rather than exact, because live users ask unscripted questions against a changing corpus. Monitoring answers the question is the shipped version still behaving, and is the world around it changing. The corpus update in the scenario is a monitoring discovery, not an evaluation failure, because evaluation correctly scoped its proof to the corpus it tested. Stems mentioning drift, live incidents, spend trends, or sampled production quality belong to monitoring, and the correct response names the production signal that detected the change.

### The phases share scorers but not conclusions

Good lifecycle design reuses the same scorers and trace shapes in both phases, so a production quality drop is comparable with the offline score that justified release. Shared machinery does not merge the conclusions. An offline pass never guarantees production behaviour under new traffic, and a calm production week never proves the next candidate version is better. Keeping the phase boundary explicit prevents two errors: shipping on monitoring vibes without controlled evaluation, and relaxing after evaluation as if the proof were permanent. Exam options frequently swap the verbs, and the swap is the tell.

### Feedback flows from monitoring into evaluation

Production traces that surprise the team become new labelled evaluation samples after human review. Monitoring finds the questions, failures, and behaviours the original dataset missed. Evaluation then proves fixes against an expanded set before the next release. This loop is the lifecycle in one sentence: evaluate to ship, monitor to learn, evaluate again to fix. Cost and latency signals join the loop because a quality fix that doubles token spend needs a monitored decision, not a silent regression. Scenarios ending with user reports of wrong answers expect you to route those reports into monitoring samples and then into the next evaluation set.

## How it works in practice

The example encodes the phase boundary as two functions with different inputs. Evaluation receives labelled data and a version, monitoring receives live traces over time.

```python
def evaluate_version(labelled_set, scorers):
    # Pre-release: fixed inputs, known expectations, threshold decision.
    return {'phase': 'evaluation', 'inputs': 'labelled', 'decision': 'ship or hold'}

def monitor_live(traces, scorers):
    # Post-release: sampled live traces, drift and cost signals.
    return {'phase': 'monitoring', 'inputs': 'production', 'decision': 'stay or investigate'}
```

The functions look similar because the scorer machinery is shared. Their contracts differ in everything that matters: input source, expectation knowledge, timing relative to release, and the decision each supports. In the scenario, the pre release report proves the shipped combination on its labelled set, while the production report detects that a corpus change altered live behaviour afterwards. Both reports can be correct at once. A manager who asks why monitoring exists after evaluation passed has spotted the boundary, and the answer is that evaluation proof expires when the world changes. Name the phase, its inputs, and its decision, and lifecycle questions in the exam resolve quickly. Treat every prompt change during development as an experiment with one variable at a time. Change the instruction, or the retrieved context, or the model, then rerun the same small labelled set. Changing three things at once produces a score and no explanation, and the explanation is the part you need when the score falls in production. A short run log that names the single changed variable beside the outcome is enough discipline for most teams. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. Phase confusion often hides inside slide decks that merge offline scores and live charts into one success story. Separate the artefacts physically: evaluation reports carry dataset and scorer versions with threshold decisions, while monitoring reports carry time windows, traffic segments, and change aligned trends. A combined slide invites the audience to treat an offline pass as a live guarantee, which expires silently when corpora or traffic change. Keeping artefacts distinct forces the expiry conversation into every release review. The exam encodes this confusion by mixing report types in one stem. Naming each artefact phase, inputs, and decision is the fastest way to untangle it correctly under time pressure.

### Comparison

| Dimension | Evaluation phase | Monitoring phase |
| --- | --- | --- |
| Timing | Before release or promotion | After release, continuously |
| Inputs | Labelled datasets with known expectations | Live production traces and usage signals |
| Decision supported | Ship, hold, or compare versions | Stay, investigate, or roll back |
| Failure discovered | Candidate version defects | Drift, incidents, cost, and traffic change |

Shared scorers do not merge phases. Evaluation proof is scoped to its version and dataset.

## Common pitfalls

- Treating a pre release pass as a permanent guarantee under changing production traffic.
- Calling live dashboard watching an evaluation of the next candidate version.
- Using different scorers offline and online so drops cannot be compared.
- Ignoring cost and latency signals because quality scores passed in evaluation.
- Failing to route surprising production traces back into labelled evaluation sets.

## Exam focus

- Place labelled pre release experiments in evaluation and live signals in monitoring.
- State the decision each phase supports and the version scope of its proof.
- Reuse scorers and trace shapes across phases without merging conclusions.
- Close the loop by promoting reviewed production failures into evaluation sets.

## Summary

- Evaluation proves a version on labelled data before release.
- Monitoring watches shipped behaviour under uncontrolled live traffic.
- Offline proof expires when the corpus, traffic, or world changes.
- Shared scorers keep phase results comparable without merging them.
- Monitoring discoveries become the next evaluation dataset.
