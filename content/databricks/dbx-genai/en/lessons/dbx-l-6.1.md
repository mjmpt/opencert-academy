---
id: dbx-l-6.1
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-6.1]
lang: en
title: "Selecting LLM size and architecture from quantitative evaluation metrics"
summary: "Model size selection is threshold filtering over a quantitative panel. Hard failures eliminate candidates regardless of quality leadership. Architecture features must be exercised by the actual workload to justify cost. Quality and cost decide only among threshold survivors. The record states deciding metrics so future changes can reopen the choice."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
  - url: https://docs.databricks.com/aws/en/machine-learning/foundation-model-apis
    title: "Databricks Foundation Model APIs (Databricks docs)"
    checked: 2026-12-10
    expect: ["Foundation Model APIs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An experiment panel compares a large reasoning model, a mid size chat model, and a small fast model on the application labelled set. The large model leads narrowly on a quality scorer. The mid size model matches it on grounded answers, wins on latency and cost, and the small model fails safety checks. The team must select size and architecture from the quantitative metrics and application thresholds, rather than defaulting to the largest entry.
:::

## What you need to know

### Size is a measured trade off, not a status symbol

Larger models often buy quality headroom at steep latency and cost, while smaller models buy speed and economy at quality risk. Quantitative evaluation turns that folk wisdom into application specific numbers: quality scorers, safety failures, format compliance, latency percentiles, and cost per completed request on the same labelled set. Architecture matters beside size, because a model tuned for tool calling or long context behaviour can beat a larger general entry on the attributes this application needs. Exam stems give you the panel numbers in prose. The selection reads the whole panel against thresholds, exactly as domain three taught, with size as one variable among them.

### Thresholds eliminate before quality ranking begins

Safety failures, format breaks, and latency budget breaches eliminate candidates regardless of size. The small fast model in the scenario fails the safety threshold and exits. Among survivors, grounded quality and cost per request decide, with architecture fit as evidence. A narrow quality lead by the large model does not survive a cost and latency deficit when both models pass quality thresholds the application set in advance. Stating thresholds before reading the panel prevents enlarging them afterwards to favour a preferred model. Options that crown the largest model on a single scorer, while a threshold breach sits in the same stem, are the planted trap.

### Architecture fit is probed on application tasks

Long context architecture earns its cost when prompts genuinely carry long evidence, and wastes it when retrieval keeps prompts short. Tool calling tuned architectures earn their cost when the agent must select tools reliably. Multilingual tuned entries earn theirs when user languages demand it. Probes from domain three, run at production prompt shapes, reveal which architecture features the workload actually exercises. A model whose headline architecture feature never fires in your prompts is paying rent for nothing. Exam facts about prompt lengths, tool counts, and languages are architecture selection inputs. Read them as requirements, not background colour.

### The selection record states the metrics that decided

Close with a record naming thresholds applied, deciding metrics, accepted trade offs, and revisit triggers such as traffic growth or latency budget change. In the scenario the record selects the mid size model: safety and format thresholds passed, grounded quality within tolerance of the large model, latency and cost materially better. That sentence lets a future team reopen the decision when facts change instead of relitigating taste. It also documents why the smallest model was rejected despite speed. Exam options describing this record are correct. Options reporting only the winning quality score are incomplete decisions.

## How it works in practice

The example applies threshold elimination over a size panel. Values are illustrative measurements a team replaces with its labelled set results at production prompt shapes.

```python
PANEL = {
    'large': {'quality': 0.93, 'safety_fail': 0.00, 'p95_s': 6.0, 'cost': 5.0},
    'mid': {'quality': 0.91, 'safety_fail': 0.00, 'p95_s': 1.9, 'cost': 1.2},
    'small': {'quality': 0.86, 'safety_fail': 0.07, 'p95_s': 0.8, 'cost': 0.4},
}

def survivors(panel):
    return [n for n, r in panel.items() if r['safety_fail'] == 0 and r['p95_s'] <= 2.0]
```

Only the mid size model passes both the safety and latency thresholds in this panel, so the large models narrow quality lead never decides anything. That feels counterintuitive in a demo culture that equates size with quality, which is why the exam drills threshold order. In a different application with relaxed latency and a quality threshold the large model alone passes, the same method selects large without embarrassment. Size is the output of the method, never its input. Architecture probes then confirm that the survivor exercises the features this workload needs, at prompt lengths production actually sends. Record thresholds, deciding metrics, and revisit triggers, and the model size conversation becomes engineering instead of fashion.

Panel reruns deserve scheduled triggers as well as launch decisions. Traffic growth, prompt length changes, and new labelled failure classes can move the feasible set between model sizes without any model release occurring. Calendar based panel reviews, plus event based reviews after major application changes, keep size selection honest over the service life. Each review archives thresholds and deciding metrics with the same ceremony as the original selection. Exam scenarios occasionally present yesterday panel results applied to todays changed workload. The correct response is a fresh matched comparison under current conditions, because model choice is a function of workload facts that drift over time.

### Comparison

| Panel attribute | Threshold role | Scenario consequence |
| --- | --- | --- |
| Safety failures | Hard eliminator | Small fast model exits despite lowest cost |
| Latency percentile | Hard under interactive budgets | Large model exits for live use |
| Grounded quality score | Preference among survivors | Decides only inside the feasible set |
| Cost per completed request | Preference with finance weight | Materially favours the mid size survivor |

Thresholds first, quality ranking second. Size follows from the method applied to application numbers.

A compact model meets the response deadline on short questions but loses accuracy on long policy comparisons. Split the evaluation by context length and measure both groups against the required thresholds. Report the workload mix beside the average.

:::predict On the labelled set, a large model leads a quality scorer narrowly, a mid-size model matches grounded answers with better latency and cost, and a small model fails safety checks. Which should advance for an interactive assistant?
Apply safety and interactive latency as hard gates first, then compare grounded quality among survivors. The small model is out; the mid-size candidate is favored if it meets the quality threshold. The narrow scorer lead does not justify a slower or costlier release automatically.
:::

```oca-lab
{
  "id": "dbx-genai-6-1-model-panel",
  "type": "branch",
  "title": "Apply model gates before ranking",
  "start": "panel",
  "nodes": {
    "panel": {
      "prompt": "On the labelled set, a large model leads the quality scorer narrowly, a mid-size model matches grounded answers with better latency and cost, and a small model fails safety checks. Which candidate should advance for interactive use?",
      "choices": [
        {
          "label": "Advance the mid-size candidate if it meets the grounded-quality threshold; eliminate the safety-failing model.",
          "verdict": "best",
          "outcome": "The feasible candidate set is ranked after hard gates",
          "explain": "Safety and interactive latency are hard requirements. Among survivors, quality and cost can guide selection.",
          "next": "recheck"
        },
        {
          "label": "Advance the large model because it has the highest quality score, regardless of latency and cost.",
          "verdict": "avoid",
          "outcome": "The choice ignores application constraints",
          "explain": "A narrow scorer lead does not override an interactive latency budget or cost objective. Apply thresholds first."
        }
      ]
    },
    "recheck": {
      "prompt": "The panel was run before a workload change that increased typical prompt length. What should the team do before release?",
      "choices": [
        {
          "label": "Apply yesterday's rankings because the model versions did not change.",
          "verdict": "avoid",
          "outcome": "Changed workload conditions are ignored",
          "explain": "Unchanged model versions do not guarantee unchanged latency or cost when prompt sizes and application conditions have moved."
        },
        {
          "label": "Repeat a matched comparison under current prompt sizes and archive the deciding metrics and thresholds.",
          "verdict": "best",
          "outcome": "The selection reflects the current workload",
          "explain": "Model choice depends on workload facts that can drift. Reusing an old panel may misstate latency, cost, or quality for current requests."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Selecting the largest model by default on a narrow quality lead alone.
- Ignoring safety or latency threshold breaches in the same experiment panel.
- Paying for long context or tool architectures the workload never exercises.
- Moving thresholds after results to rationalise a preferred model size.
- Omitting revisit triggers when traffic or budgets change the feasible set.
:::

:::exam-lens Exam focus
- Compare model sizes and architectures on one quantitative application panel.
- Eliminate on safety, format, and latency thresholds before quality ranking.
- Probe architecture features at production prompt and tool shapes.
- Record deciding metrics, trade offs, and revisit triggers for the selection.
:::

## Summary

- Model size selection is threshold filtering over a quantitative panel.
- Hard failures eliminate candidates regardless of quality leadership.
- Architecture features must be exercised by the actual workload to justify cost.
- Quality and cost decide only among threshold survivors.
- The record states deciding metrics so future changes can reopen the choice.
