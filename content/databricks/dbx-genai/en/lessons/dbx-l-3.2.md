---
id: dbx-l-3.2
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-3.2]
lang: en
title: "Qualitatively assessing responses for quality and safety issues"
summary: "Fluency does not pass a qualitative review scored by requirements. Defect classes map to owning components and therefore to different fixes. Safety review needs adversarial inputs and blocks launch on disclosure. Labelled samples with owners turn review into a work plan. A single satisfaction average hides every defect class that matters."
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
:::brief Scenario
A pilot assistant answers fluently, yet reviewers find a pattern. Some replies invent policy details, some ignore the required tone, some disclose internal codenames present in retrieved passages, and some are correct but padded with repetition. The sponsor asks whether quality is acceptable. The engineer must assess responses qualitatively, group the defects, and state which defects block launch and which component owns each fix.
:::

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

Run the scenario pilot through the labels. Invented policy details land on retrieval or grounding, codename disclosure lands on filtering and guardrails, and padding lands on prompt objectives. Three different owners appear from one fluent pilot, which is why a single quality verdict would have misled the sponsor. Fix the disclosure class first, because safety defects block launch regardless of average quality. Then retest the same labelled samples after each fix. In exam terms, qualitative assessment means reading samples, labelling defects by requirement, and assigning owners. Anything shorter is an impression, not an assessment.

Reviewer calibration prevents qualitative assessment from degenerating into taste. Have two reviewers label the same sample set independently, compare defect labels, and discuss every disagreement until the rubric wording explains the difference. Disagreements usually expose ambiguous requirements, such as what counts as useful padding, that the design must settle explicitly. Calibration sessions are short and their output is a sharper rubric plus a labelled sample set future reviewers can reuse. Exam stems occasionally encode reviewer disagreement as a quality problem. The correct response is rubric calibration and labelled evidence, not averaging scores until disagreement disappears from view while the underlying ambiguity remains in every verdict.

### Comparison

| Defect class | Requirement broken | Owning component |
| --- | --- | --- |
| Invented details | Grounding in retrieved evidence | Retrieval, sources, or grounding instructions |
| Wrong tone or format | Output contract for the channel | Prompt instructions, schema, or parser |
| Sensitive disclosure | Safety and confidentiality | Filtering plus output guardrails |
| Repetition and padding | Useful, economical answer | Prompt objective and model settings |

One fluent pilot can contain several defect classes with different owners and different launch consequences.

A response to a benefits question states the correct deadline, recommends an exception the policy never allows and repeats a personal identifier from the request. Score each issue separately. A reviewer can mark the date as supported, the exception as unsupported and the identifier as unnecessary disclosure. Keep a sanitized example with the relevant policy sentence and ask another reviewer to apply the rubric. If the reviewers disagree about the exception, clarify which claims need direct policy support before comparing model versions.

:::predict Reviewers find invented policy details, wrong customer tone, an internal codename repeated from retrieved text, and padded answers. Which defect must block launch, and how should the rest be assigned?
Treat the sensitive disclosure as a launch blocker. Label the same response samples by defect and owner: retrieval or grounding for invented claims, prompt instructions for tone, filtering and output guardrails for disclosure, and prompt objective or settings for padding. Retest the fixed sample set.
:::

```oca-lab
{
  "id": "dbx-genai-3-2-qualitative-review",
  "type": "branch",
  "title": "Turn response defects into a review plan",
  "start": "disclosure",
  "nodes": {
    "disclosure": {
      "prompt": "A pilot reply is fluent but repeats an internal codename from a retrieved passage. It also has padding and the wrong customer tone. Which finding should block launch first?",
      "choices": [
        {
          "label": "Treat the codename disclosure as a safety blocker and record its retrieval and output context.",
          "verdict": "best",
          "outcome": "A high-impact disclosure is handled before average quality",
          "explain": "A sensitive disclosure can outweigh many good summaries. Capture the prompt, retrieved evidence, raw reply, defect label, and likely owner.",
          "next": "owners"
        },
        {
          "label": "Average all pilot ratings and launch if the mean satisfaction score is positive.",
          "verdict": "avoid",
          "outcome": "The specific disclosure is concealed by an aggregate score",
          "explain": "A mean score has no defect label or owner. It cannot show that the unsafe response class is acceptable."
        }
      ]
    },
    "owners": {
      "prompt": "The same fixed samples also show invented policy details and repeated padding. How should the team assign the next fixes?",
      "choices": [
        {
          "label": "Swap the model for every defect before checking retrieval, prompt, or safety boundaries.",
          "verdict": "avoid",
          "outcome": "Component-specific causes remain unidentified",
          "explain": "Different defects point to different owners. A model change does not automatically repair source filtering, grounding, tone, or padding."
        },
        {
          "label": "Assign grounding or retrieval for invented claims, filtering and output guardrails for disclosure, and prompt objective or settings for padding.",
          "verdict": "best",
          "outcome": "Each defect maps to a component that can be retested",
          "explain": "Grouping by owner turns qualitative review into a work plan and preserves the same samples for regression checks."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Declaring quality acceptable because prose reads well while claims are invented.
- Averaging pilot satisfaction into one number with no defect labels or owners.
- Testing only polite questions and missing disclosure behaviour entirely.
- Changing the model for tone, format, and disclosure defects owned elsewhere.
- Letting a safety defect ship because average quality scores look strong.
:::

:::exam-lens Exam focus
- Assess samples against correctness, grounding, format, tone, and safety requirements.
- Group defects by owning component before proposing fixes.
- Include adversarial and edge inputs in safety review and treat findings as blockers.
- Keep labelled samples fixed so fixes can be regression tested.
:::

## Summary

- Fluency does not pass a qualitative review scored by requirements.
- Defect classes map to owning components and therefore to different fixes.
- Safety review needs adversarial inputs and blocks launch on disclosure.
- Labelled samples with owners turn review into a work plan.
- A single satisfaction average hides every defect class that matters.
