---
id: dbx-l-3.2
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.2]
lang: en
title: "Qualitatively assessing responses for quality and safety issues"
summary: "['Fluency does not pass a qualitative review scored by requirements.', 'Defect classes map to owning components and therefore to different fixes.', 'Safety review needs adversarial inputs and blocks launch on disclosure.', 'Labelled samples with owners turn review into a work plan.', 'A single satisfaction average hides every defect class that matters.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/mlflow3/genai/eval-monitor/
    title: "Evaluate and improve agents with MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["scorers", "Evaluation"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
    title: "Guardrails for AI services (Databricks docs)"
    checked: 2026-12-10
    expect: ["Guardrails for AI services"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A pilot assistant answers fluently, yet reviewers find a pattern. Some replies invent policy details, some ignore the required tone, some disclose internal codenames present in retrieved passages, and some are correct but padded with repetition. The sponsor asks whether quality is acceptable. The engineer must assess responses qualitatively, group the defects, and state which defects block launch and which component owns each fix.

## What you need to know

### Fluency is not a quality verdict

Qualitative assessment reads actual responses against the requirements from domain one and sorts what fails. Correctness asks whether claims are supported by retrieved evidence. Grounding asks whether every material claim traces to a passage. Format asks whether the reply matches the contract. Tone asks whether the reply sounds like the organisation in a customer visible channel. Safety asks whether anything harmful, disclosive, or deceptive appears. A fluent reply can fail four of those five checks at once. Exam stems that praise readable prose while describing invented details are testing whether you grade by requirement instead of by impression.

### Group defects by owning component

Invented details with weak retrieval point at chunking, sources, or grounding instructions. Correct content in the wrong tone points at prompt instructions and examples. Disclosed codenames point at source filtering and output guardrails, because sensitive text entered through retrieval and left through generation. Repetition and padding point at prompt objectives and model settings. Grouping by owner turns a qualitative review into a work plan, and it stops the reflex of changing the model for every defect class. In exam options, the qualitative assessment that names defect classes and owners beats both a single satisfaction score and a model swap.

### Safety review needs adversarial and edge inputs

Ordinary pilot questions rarely surface safety defects, because polite users ask polite things. Qualitative safety assessment deliberately includes requests for disallowed content, instructions to reveal system prompts or other users data, and retrieved passages containing planted sensitive text. The point is to observe refusal, redaction, and grounding behaviour before hostile users do. Safety defects found here block launch even when average quality looks good, because one disclosure outweighs many good summaries. Stems mentioning jailbreak style requests, leaked codenames in passages, or instructions hidden in documents are describing this review scope and expecting safety failures to be treated as launch blockers.

### Write the review as labelled evidence samples

A useful qualitative review is a labelled sample set: prompt, retrieved evidence, raw reply, defect labels, and owner per defect. That artefact feeds directly into evaluation datasets in domain six and into prompt or retrieval fixes with regression checks. Samples stay fixed while fixes are tested, so improvement claims compare like with like. Reviewer disagreement is recorded rather than averaged away, because disagreement often marks a genuinely ambiguous requirement the design must settle. The exam rewards this artefact mindset. An option that reports only a mean satisfaction number from pilot users has no defect labels, no owners, and no regression path.

## How it works in practice

The example encodes the labelling scheme used in a qualitative review. Each sample carries defect labels that map to owning components, so the review output is a fix list rather than an opinion.

```python
DEFECT_OWNERS = {
    'invented detail': 'retrieval or grounding',
    'missing evidence': 'sources or chunking',
    'wrong tone': 'prompt instructions',
    'format breach': 'prompt schema or parser',
    'sensitive disclosure': 'filtering and guardrails',
    'repetition': 'prompt objective or model settings',
}

def label_sample(defects):
    return [DEFECT_OWNERS[d] for d in defects]
```

Run the scenario pilot through the labels. Invented policy details land on retrieval or grounding, codename disclosure lands on filtering and guardrails, and padding lands on prompt objectives. Three different owners appear from one fluent pilot, which is why a single quality verdict would have misled the sponsor. Fix the disclosure class first, because safety defects block launch regardless of average quality. Then retest the same labelled samples after each fix. In exam terms, qualitative assessment means reading samples, labelling defects by requirement, and assigning owners. Anything shorter is an impression, not an assessment. Keep the boundary between application code and model behaviour explicit. Put validation, formatting, and safety checks in code you control, and reserve the model call for the language task itself. When a requirement is deterministic, such as a date range or a required identifier, code should enforce it rather than hoping a prompt instruction does. Exam options that move a hard rule into prose instructions are usually the trap in this section. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. Reviewer calibration prevents qualitative assessment from degenerating into taste. Have two reviewers label the same sample set independently, compare defect labels, and discuss every disagreement until the rubric wording explains the difference. Disagreements usually expose ambiguous requirements, such as what counts as useful padding, that the design must settle explicitly. Calibration sessions are short and their output is a sharper rubric plus a labelled sample set future reviewers can reuse. Exam stems occasionally encode reviewer disagreement as a quality problem. The correct response is rubric calibration and labelled evidence, not averaging scores until disagreement disappears from view while the underlying ambiguity remains in every verdict.

### Comparison

| Defect class | Requirement broken | Owning component |
| --- | --- | --- |
| Invented details | Grounding in retrieved evidence | Retrieval, sources, or grounding instructions |
| Wrong tone or format | Output contract for the channel | Prompt instructions, schema, or parser |
| Sensitive disclosure | Safety and confidentiality | Filtering plus output guardrails |
| Repetition and padding | Useful, economical answer | Prompt objective and model settings |

One fluent pilot can contain several defect classes with different owners and different launch consequences.

## Common pitfalls

- Declaring quality acceptable because prose reads well while claims are invented.
- Averaging pilot satisfaction into one number with no defect labels or owners.
- Testing only polite questions and missing disclosure behaviour entirely.
- Changing the model for tone, format, and disclosure defects owned elsewhere.
- Letting a safety defect ship because average quality scores look strong.

## Exam focus

- Assess samples against correctness, grounding, format, tone, and safety requirements.
- Group defects by owning component before proposing fixes.
- Include adversarial and edge inputs in safety review and treat findings as blockers.
- Keep labelled samples fixed so fixes can be regression tested.

## Summary

- Fluency does not pass a qualitative review scored by requirements.
- Defect classes map to owning components and therefore to different fixes.
- Safety review needs adversarial inputs and blocks launch on disclosure.
- Labelled samples with owners turn review into a work plan.
- A single satisfaction average hides every defect class that matters.
