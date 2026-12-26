---
id: pmle-l-1.2c
exam: gcp-pmle
exam_version: "Professional Machine Learning Engineer exam guide with Gemini Enterprise Agent Platform"
objective_ids: [pmle-1.2]
lang: en
title: "Building production solutions on foundational models: grounding, evaluation and controls"
summary: "Grounding quality is a property of the full system. Citations must be verified against retrieved passages. Evaluation sets guard every promotion and change. Safety and refusal paths protect high impact answers. Logs connect incidents to retrieval and model versions."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/reference/models/inference
    title: "Generate content with the Gemini API (Gemini platform)"
    checked: 2026-12-10
    expect: ["Generate content with the Gemini API"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/machine-learning/evaluation/introduction
    title: "Model evaluation in Gemini platform (Google Cloud)"
    checked: 2026-12-10
    expect: ["Model evaluation in Gemini platform"]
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
A retailer launches a shopping assistant that answers product questions from catalogue pages and policy documents. Early demos impress the team, but two answers invent a delivery promise and one answer repeats text from a neighbouring product. The ML lead freezes the launch and asks for a production design: grounded prompts, a scored evaluation set, safety controls, logging and a rollback path. The question is no longer whether a foundational model can answer. It is whether the surrounding system can prove each answer came from the right source.
:::

## What you need to know

### Grounding as a system property

Retrieval augmented generation grounds a model by placing relevant source passages into the request context and instructing the model to answer from them. The quality chain has three links: the retriever must fetch the right passages, the prompt must make the source boundary clear, and the model must stay inside it. Most production incidents break the first link. Invented delivery promises usually trace to a policy passage that was not retrieved, while cross product contamination traces to a passage from another item ranking too highly. Fix ranking, filters and passage trimming before you blame generation settings.

Citations turn grounding into something a reviewer can check. Require the response format to name the passage identifiers it used, then verify mechanically that each cited identifier exists in the retrieved set for that request. Answers with missing or foreign citations go to a safe fallback or human review queue. This design also protects against prompt injection in retrieved content: treat retrieved text as data, keep instructions in the system portion of the prompt, and never let a product page rewrite your assistant rules. The exam tests grounding by asking where an invented fact came from, and the correct diagnosis usually sits in retrieval and prompt structure.

### Evaluation sets for generative behaviour

Generative evaluation needs a set of representative questions with expected behaviour, scored on dimensions the business cares about: factual support, completeness, tone and refusal correctness. Agent Platform model evaluation frames evaluation as observability for model performance, with continuous evaluation after deployment when metrics degrade. For a shopping assistant, score groundedness automatically where possible by checking claims against retrieved passages, and keep a human reviewed sample for judgement calls. Report results by question type, because a strong average can hide failure on returns questions that drive support costs.

Regression discipline matters as much as launch discipline. Every prompt change, retrieval change, model version change and index refresh can move behaviour. Run the evaluation set before promotion and keep the results with the release record. If a cheaper model passes the groundedness bar, the evaluation programme is what proves the saving is safe. Without that programme, cost debates become opinion contests and quality regressions surface as customer complaints. Treat the evaluation set like a test suite for software: versioned, repeated and required for promotion.

### Safety controls, logging and fallback behaviour

Responsible AI guidance for generative systems covers fairness, explainability, privacy and safety practices, including safety filters and attention to model limitations such as hallucination, bias amplification and limited domain expertise. Apply those controls proportionately: safety settings on generation, input checks for disallowed requests, output checks for sensitive data leakage, and clear refusal behaviour for questions outside the catalogue. A refusal that offers a human channel protects trust better than a confident invention. High impact answers, such as medical or financial guidance, need human review gates regardless of demo quality.

Logging closes the loop. Record the prompt version, retrieved passage identifiers, model identifier, response and any automated check results for sampled or flagged traffic, under the data handling rules for your product. That record supports incident review, evaluation sampling and user dispute handling. Fallback behaviour completes the design: when retrieval returns nothing relevant, when citations fail verification, or when safety checks trip, the assistant says it cannot answer from available sources and offers the next step. Production trust comes from those boring paths, not from the happiest demo transcript.

## How it works in practice

The lead adds a verification step between generation and display. The snippet checks that every citation identifier in the answer belongs to the retrieved set for that request, and routes failures to fallback handling.

```python
def verify_citations(answer: str, retrieved_ids: set) -> bool:
    cited = extract_citation_ids(answer)
    return cited.issubset(retrieved_ids)

response = client.models.generate_content(
    model="gemini-2.5-flash",
    contents=grounded_prompt,
)
if not verify_citations(response.text, retrieved_ids):
    answer_user_fallback()
else:
    show_answer(response.text)
```

The helper functions named in the snippet are application code the team owns: one extracts citation identifiers from the formatted answer, and the fallback presents the cannot answer path with a link to support. The design point is the gate itself. Generation alone never reaches the user unchecked, and a failed citation check is a routing decision, not an exception that crashes the chat. Log the gate outcome with the request identifiers so the weekly quality review can count fallback reasons and fix the retriever when missing passages dominate.

Index freshness is a grounding control teams often forget. The retrieval corpus behind product answers changes daily as prices, stock and policies move, so every index refresh is a behaviour change requiring the same evaluation pass as a prompt edit. Version the index snapshot beside prompt and model versions in logs, and score the gold set against each new snapshot before promotion. Answers citing passages from a superseded snapshot expose staleness quickly in incident review. Rollback then has three levers, prompt, model and index, each independently reversible to a recorded version. Production assistants fail most often through the lever nobody versioned.

### Comparison

| Failure seen in demo | Likely weak link | First fix to try |
| --- | --- | --- |
| Invented delivery promise | Policy passage not retrieved | Retrieval filters and query rewrite |
| Answer mixes two products | Wrong passage ranked highly | Passage trimming and product filters |
| Confident answer with no source | No citation requirement | Citation format plus verification gate |
| Good average, bad returns answers | Evaluation hides question types | Score results by question type |
| Answer repeats injected text | Retrieved text treated as instructions | Keep instructions separate from data |

Diagnose by link in the chain. Retrieval faults, prompt faults and generation faults need different fixes, and the citation verification gate tells you which link failed before a user does. That gate plus an evaluation set is the minimum production design.

:::warning Common pitfalls
- Blaming the model for facts that retrieval never supplied.
- Showing answers with citations that do not exist in the retrieved set.
- Averaging evaluation scores so a failing question type stays hidden.
- Letting retrieved content act as instructions for the assistant.
- No fallback path when retrieval finds nothing relevant to answer from.
:::

:::exam-lens Exam focus
- Locate grounding failures in retrieval, prompt or generation.
- Require and verify citations against retrieved passages.
- Evaluate generative answers on business dimensions by type.
- Apply safety filters and human review for high impact answers.
- Log prompt, model and retrieval identifiers for incidents.
:::

## Summary

- Grounding quality is a property of the full system.
- Citations must be verified against retrieved passages.
- Evaluation sets guard every promotion and change.
- Safety and refusal paths protect high impact answers.
- Logs connect incidents to retrieval and model versions.

### Case evidence and decision

A launch team reports strong aggregate performance, but the review sheet shows that a small language group has twice the false negative rate of the largest group. The first explanation is random variation because that group has fewer examples. The second is a genuine coverage problem caused by underrepresented phrasing. Neither should be accepted from the aggregate score. Check the sample count, confidence interval, label agreement, and error examples for each group. Confirm that the group definition was available lawfully and consistently for evaluation. If labels are noisy, adjudicate a sample before changing the model. If the examples are valid and errors cluster around a product-specific vocabulary, add representative data and test a targeted change against a held-out set. A threshold adjustment may help only if the workflow permits group-aware thresholds and governance approves them. Until evidence supports a change, route uncertain cases to review and state the measured limitation. This is a decision about service quality and evidence, not a cosmetic metric improvement.

:::predict Aggregate performance is stable, but a small language cohort has twice the false negative rate. What evidence should determine whether to collect data or alter the threshold?
Validate cohort sample size, labels, and error patterns first. Repeated vocabulary-linked errors support targeted data collection, while noisy labels require adjudication before model changes.
:::
