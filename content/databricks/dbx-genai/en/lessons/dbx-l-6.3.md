---
id: dbx-l-6.3
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-6.3]
lang: en
title: "Evaluating agent performance using MLflow scoring and tracing"
summary: "Agent failures live in steps that final answers conceal. MLflow traces make tool choices and arguments inspectable evidence. Outcome, trajectory, and step scorers catch different fault classes. Evaluation runs the agent, captures traces, and scores per version. Incident traces become regression cases with trajectory expectations."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/tracing/overview
    title: "MLflow Tracing overview (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow Tracing"]
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A tool using support agent behaves inconsistently on the same question. Final answers sometimes cite the warranty tool, sometimes skip it, and sometimes call it with a malformed serial. The team needs agent level evaluation, not just answer scoring. The engineer must use MLflow traces to observe each step and scorers to grade behaviour across a labelled agent dataset.
:::

## What you need to know

### Traces expose step behaviour that answers hide

Agent evaluation starts from traces because the failures live in steps: wrong tool chosen, arguments malformed, evidence ignored, or a correct path followed too slowly. MLflow tracing records spans for model decisions, tool calls with arguments and results, and retriever calls, so a labelled run becomes inspectable evidence per step. Grading only final text mislabels a lucky answer from a broken path as success. Exam stems describing right answers reached by wrong tool use, or identical questions answered inconsistently, point at trace based agent evaluation. Capture traces for the evaluation dataset first, then score behaviour from them with full knowledge of what the agent did.

### Scorers grade steps, trajectories, and outcomes

Scorer design for agents covers three levels. Outcome scorers grade the final answer for correctness and grounding as before. Trajectory scorers check that required tools were called, forbidden tools were avoided, and arguments matched expectations. Step scorers inspect individual calls for validity and evidence use. Built in LLM judge scorers handle outcome qualities, while code based scorers handle countable trajectory facts deterministically. The labelled agent dataset states expected behaviour at the level each scorer checks. Stems mentioning an agent that reaches good answers through forbidden tools are testing trajectory scoring, because outcome scores alone would pass the release.

### Evaluation runs the agent, captures traces, then scores

The MLflow GenAI evaluation flow runs the application on dataset inputs, with tracing on, and applies the scorer set to the resulting traces inside the experiment. Direct evaluation calls the agent predict function, while endpoint evaluation wraps a deployed endpoint, keeping the method aligned with the artefact under test. Results attach as feedback to traces and summarise per version, which supports the model and prompt comparisons from domain three. Exam options that score saved final answers without rerunning the agent miss the step evidence entirely. Run, trace, score, and compare versions is the assessed sequence.

### Failures become dataset cases with expected trajectories

Each inspected failure enters the labelled set with its expected tool path and argument constraints, so fixes are regression tested at trajectory level. Dataset growth follows incident history rather than imagination. Scorer thresholds then gate promotion in the pipeline from domain four. This closes the loop from production monitoring samples into agent evaluation sets. The exam encodes the loop completion in stems where a field incident repeats because no dataset case captured it. The corrective answer adds the traced failure to evaluation with trajectory expectations, then gates the next version on it.

## How it works in practice

The example shows the run, trace, and score shape in pseudocode binding actual workspace objects. Scorers named here illustrate outcome and trajectory levels a team configures in MLflow.

```python
import mlflow

# dataset: labelled agent inputs with expected behaviour
# predict_fn: the agent entry point under test
results = mlflow.genai.evaluate(
    data=dataset,
    predict_fn=predict_fn,
    scorers=[Correctness(), Safety(), ToolPathScorer()],
)
```

The evaluation call is short because the machinery is the point: the harness runs the agent on labelled inputs, tracing captures every model and tool span, and scorers attach judgements to those traces for version comparison. In review, ask which scorer would have caught the malformed serial argument. If the answer is none, the scorer set has a trajectory blind spot regardless of outcome scores. Add a code based trajectory scorer for required tools and valid arguments, keep LLM judges for answer quality, and gate promotion on both. Exam stems reward exactly that completeness. Right answers by wrong paths must fail, and MLflow trace scoring is how the failure becomes visible and repeatable.

Trajectory expectations should be written with the same care as answer expectations. For each labelled agent case, record which tools must be called, which are forbidden, and which argument fields must match source evidence. Reviewers then judge whether the agent behaved correctly even when the final answer reads well. Dataset reviewers should also include near miss trajectories, where the agent called the right tool with a subtly wrong argument, because those cases teach scorer thresholds where they matter. Exam scenarios encode trajectory faults in single clauses about skipped or malformed calls. Explicit expected paths in the dataset turn those clauses into deterministic release gates.

### Comparison

| Evaluation level | Scorer examples | Failure it catches |
| --- | --- | --- |
| Outcome | Correctness, safety, relevance judges | Wrong or unsafe final answers |
| Trajectory | Required tool and forbidden tool checks | Right answer reached by a forbidden path |
| Step and arguments | Code based argument and evidence checks | Malformed serials and ignored evidence |
| Version comparison | Same scorers over the labelled set | Regressions tied to a candidate version |

Agent evaluation grades trajectories and steps from traces, not only final text outcomes.

An agent earns a high score for its final response but invokes the same lookup four times. Compare the trace with a successful single-lookup run. Check whether the arguments changed, whether earlier calls failed and how much time each call added. A repeated call after a transient error has a different explanation from a loop over identical successful results. Track task success and unnecessary calls separately so a performance fix cannot conceal a drop in answer quality for difficult questions.

:::predict A support agent sometimes cites the warranty tool, sometimes skips it, and sometimes sends a malformed serial; final-answer scoring alone misses the behavior. What evaluation evidence should be added?
Capture MLflow traces and score required tool paths and argument validity in addition to answer correctness and safety. Use labelled cases that include the malformed serial and skipped-tool path, then compare the same scorers across versions and gate promotion on trajectory results.
:::

```oca-lab
{
  "id": "dbx-genai-6-3-agent-trajectory",
  "type": "branch",
  "title": "Score the agent path as well as the answer",
  "start": "trace",
  "nodes": {
    "trace": {
      "prompt": "The same warranty question sometimes skips the warranty tool and sometimes calls it with a malformed serial, yet the final answer scorer passes a few runs. What evidence should be added?",
      "choices": [
        {
          "label": "Keep only answer correctness scoring because the final response is what users see.",
          "verdict": "avoid",
          "outcome": "Skipped and malformed tool calls remain invisible",
          "explain": "The same answer may be reached by an unsafe or unsupported trajectory. The workflow requirement includes the tool path."
        },
        {
          "label": "Capture MLflow traces and add a trajectory scorer for required tool use and serial argument validity.",
          "verdict": "best",
          "outcome": "A correct-looking answer from a faulty path can be detected",
          "explain": "Outcome scoring alone cannot show whether the agent called the required tool or used valid arguments. Trace-aware scoring makes the behavior visible.",
          "next": "gate"
        }
      ]
    },
    "gate": {
      "prompt": "The new trajectory scorer identifies skipped calls. How should it affect release evaluation?",
      "choices": [
        {
          "label": "Review one trace informally and promote if its final answer is plausible.",
          "verdict": "avoid",
          "outcome": "The release decision lacks reproducible trajectory evidence",
          "explain": "One informal trace does not show whether the defect recurs or whether a candidate regressed against the expected tool path."
        },
        {
          "label": "Run it on fixed labelled cases and gate promotion on both trajectory and answer-quality results.",
          "verdict": "best",
          "outcome": "Release evidence covers steps and outcomes",
          "explain": "Fixed cases make the behavior repeatable across versions. Both correct answers and required tool behavior matter for this agent."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Scoring final answers while tool misuse hides behind lucky outcomes.
- Evaluating with no tracing, so step failures cannot be inspected or labelled.
- Omitting trajectory checks for required and forbidden tool paths.
- Comparing versions on different datasets or scorer sets between runs.
- Letting field incidents recur because no traced case entered the dataset.
:::

:::exam-lens Exam focus
- Capture MLflow traces for every labelled agent evaluation run.
- Score outcomes, trajectories, and step arguments as separate levels.
- Run the agent through the evaluation harness rather than grading saved text alone.
- Promote traced failures into dataset cases with expected trajectories.
:::

## Summary

- Agent failures live in steps that final answers conceal.
- MLflow traces make tool choices and arguments inspectable evidence.
- Outcome, trajectory, and step scorers catch different fault classes.
- Evaluation runs the agent, captures traces, and scores per version.
- Incident traces become regression cases with trajectory expectations.
