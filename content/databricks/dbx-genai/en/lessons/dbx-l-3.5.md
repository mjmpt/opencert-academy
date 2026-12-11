---
id: dbx-l-3.5
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.5]
lang: en
title: "Creating prompts that adjust responses from a baseline to a desired output"
summary: "['Baseline to desired adjustment changes presentation, not the task contract.', 'Invariants for grounding and refusal stay fixed across prompt versions.', 'A target example specifies desired shape better than style adjectives.', 'One variable at a time keeps regressions attributable.', 'Facts and presentation are scored separately on the same labelled set.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
    title: "AI Playground (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Playground"]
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

A baseline prompt produces accurate but terse answers that support staff consider unusable. The desired output keeps the same facts, adds a short greeting, explains the next step in plain language, and ends with a clear offer of help. The team must adjust the prompt from baseline to desired output and prove the facts did not change while the presentation did.

## What you need to know

### Baseline to desired is a controlled prompt change

The objective describes moving a working prompt toward a target behaviour while holding the task constant. The method is a diff discipline: keep the evidence instructions, grounding rules, and task definition stable, and change only the presentation layer such as tone, structure, greeting, and closing. Then evaluate the same labelled questions under both prompts and compare fact accuracy beside presentation checks. If facts move when only presentation should have changed, the prompt edit leaked into task instructions. Exam stems encode this by describing a baseline that is correct in content and a desired output that differs in style or shape. The correct response edits the presentation layer and retests facts, rather than rewriting the whole prompt.

### Desired output needs an example of the target shape

Abstract style words such as friendly or professional produce inconsistent results. A concrete example answer, with facts left as placeholders tied to evidence, shows the model the greeting length, paragraph shape, plain language level, and closing move the team wants. Instructions then name the non negotiable facts that must survive the style change, such as amounts, dates, and refusal behaviour. Example driven adjustment also gives reviewers a target to grade against. Stems mentioning a desired output sample are inviting you to use it as the specification, with instructions that protect the factual core while the presentation is imitated.

### Adjust one presentation variable at a time

Tone, length, structure, and persona are separate variables. Changing all four in one edit makes regressions undebuggable, because a fact error might come from the new length instruction rather than the greeting. Move one variable, rerun the labelled set, and record fact accuracy and presentation scores separately. Iterate until presentation passes without fact movement. This is the same one variable discipline from earlier lessons, applied to prompt revision. The exam trap is the wholesale rewrite that improves tone in a demo and quietly drops grounding instructions that were protecting facts.

### Guardrails and refusals survive the style change

A friendlier prompt must refuse the same disallowed requests, cite the same evidence, and abstain on uncovered questions with the same discipline. Presentation instructions sit downstream of safety and grounding rules in precedence, so a warm closing never overrides a refusal. Test the adjusted prompt on the safety and abstention samples from qualitative review, not only on happy path questions. When a stem describes a desired output that is warmer and shorter, the correct design states which baseline behaviours are invariant. Style adjusts presentation. It never renegotiates grounding or safety.

## How it works in practice

The example pairs a baseline instruction block with presentation only additions and scores the same questions under both. The invariant block is deliberately unchanged between versions.

```python
INVARIANTS = (
    'Answer only from the evidence. Cite passages. '
    'Refuse when no passage covers the question.'
)
BASELINE = INVARIANTS + '\nReply in plain sentences.'
DESIRED = INVARIANTS + (
    '\nOpen with a brief greeting. Explain the next step in plain '
    'language. End by asking whether the customer needs anything else.'
)
```

The invariants string is byte identical in both versions, which is the point. Presentation changed, grounding and refusal did not. Evaluators then score the same labelled questions twice: fact support must stay level while greeting, next step clarity, and closing checks rise. If fact support falls, the presentation edit is revised rather than accepted, however charming the sample answers look. In the exam, look for the option that preserves task invariants and changes presentation with an example, then retests both dimensions. Options that rewrite everything, or that let tone instructions outrank refusal rules, break the contract this objective teaches. Keep the boundary between application code and model behaviour explicit. Put validation, formatting, and safety checks in code you control, and reserve the model call for the language task itself. When a requirement is deterministic, such as a date range or a required identifier, code should enforce it rather than hoping a prompt instruction does. Exam options that move a hard rule into prose instructions are usually the trap in this section. Development speed in this area hides a trap: it is easy to change prompts, models, and chunking in the same afternoon and attribute the result to whichever change felt most promising. Resist that attribution until a controlled run isolates the variable. A shared evaluation notebook where one variable changes per run, with results logged beside dataset and scorer versions, pays for itself within the first confusing regression. Skilled teams treat that notebook as infrastructure, not as a personal scratchpad, and they protect its labelled sets from casual edits. The discipline feels slow for a day and then makes every later decision faster, because evidence replaces debate in design reviews. One presentation variable deserves special care: length guidance. Asking for warmer or more helpful answers often inflates output length until latency and user patience suffer, while the facts stay unchanged. Measure answer length before and after the adjustment on the same labelled set, and treat length growth as a cost of the style change to be approved consciously. If length doubles for a greeting and closing, tighten the example rather than accepting the tax silently. The exam occasionally encodes desired output changes with unchanged length expectations. Candidates who measure presentation dimensions separately, including length, catch regressions that fact scores alone would hide completely.

### Comparison

| Prompt layer | Baseline behaviour | Desired adjustment |
| --- | --- | --- |
| Task invariants | Grounding, citations, refusal | Unchanged, byte for byte where practical |
| Presentation | Plain sentences only | Greeting, plain next step, helpful closing |
| Target example | None supplied | One sample showing the desired shape |
| Evaluation | Baseline scores recorded | Same set rescored on facts and presentation |

Style changes presentation only. Grounding, citation, and refusal behaviour are invariants to retest, not variables to redecorate.

## Common pitfalls

- Rewriting the whole prompt for a tone change and losing grounding instructions.
- Describing desired style with adjectives instead of a concrete target example.
- Changing tone, length, and structure at once so regressions cannot be attributed.
- Retesting only friendly happy path questions and missing refusal changes.
- Letting a warm closing instruction override abstention on uncovered questions.

## Exam focus

- Hold task invariants stable while adjusting presentation from baseline to desired.
- Specify the desired output with a concrete example answer shape.
- Change one presentation variable at a time and rescore the same set.
- Retest grounding, citations, and refusals after every style adjustment.

## Summary

- Baseline to desired adjustment changes presentation, not the task contract.
- Invariants for grounding and refusal stay fixed across prompt versions.
- A target example specifies desired shape better than style adjectives.
- One variable at a time keeps regressions attributable.
- Facts and presentation are scored separately on the same labelled set.
