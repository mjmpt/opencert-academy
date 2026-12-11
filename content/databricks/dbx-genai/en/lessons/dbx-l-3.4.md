---
id: dbx-l-3.4
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.4]
lang: en
title: "Augmenting prompts with user context from key fields, terms, and intents"
summary: "['Elliptical questions need resolved fields before retrieval or generation.', 'Fields, terms, and intent are the three augmentation sources.', 'Labelled facts and entitlement filters belong in the augmented prompt.', 'Unresolved references trigger clarification, never a model guess.', 'Cross user context leakage is an augmentation design failure.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
  - url: https://docs.databricks.com/aws/en/large-language-models/ai-playground
    title: "AI Playground (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Playground"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Users ask short questions such as what about last month, or the premium one, assuming the assistant knows their account, region, and product tier from the form they submitted. The bare prompt answers generically or guesses. The engineer must augment the prompt with structured context extracted from key fields, terms, and detected intent, without leaking one users context into another conversation.

## What you need to know

### Short questions need resolved context before retrieval

Elliptical questions are normal human behaviour and broken application inputs. The phrase last month needs an account and a date interpretation. The premium one needs a product tier from the submitted form. Augmentation resolves these references from structured user input before retrieval or generation, so the prompt carries explicit facts instead of pronouns. Key fields are the form values the application already holds, such as account identifier, region, product, and entitlement. Resolving them in code, then presenting them to the model as labelled context, is deterministic and testable. Letting the model guess the missing referents from prose is the defect in the scenario.

### Terms and intents shape retrieval and instructions

Beyond form fields, user text carries terms that identify entities and an intent that identifies the task. Extracting a product name, a policy number pattern, or a date expression lets retrieval filter to the right subset and lets the prompt state the task precisely. Intent detection routes the request: a billing question, a coverage question, and a how to question need different evidence and different answer shapes. Augmentation therefore has three sources, fields, terms, and intent, each with a different extraction method. Exam stems describing a vague question answered correctly after context was added are testing this three source model, and options that add only a generic be helpful instruction miss it.

### Augment with labelled facts, not raw dumps

Context belongs in the prompt as labelled, bounded facts: account region is X, requested period is last month interpreted as a named date range, product tier is premium. Raw dumps of the whole form, or worse another conversation history, waste budget and invite cross user leakage. Entitlement fields also act as filters, because evidence the user may not see must never enter the prompt at all. The augmentation step therefore sits before retrieval, applying resolved fields as filters and as prompt context. Stems mentioning one user seeing another tier of pricing are describing augmentation without entitlement discipline, and the fix is labelled fields plus retrieval filters owned by per user rights.

### Missing context is a designed outcome

Sometimes the needed field is absent or ambiguous. The correct behaviour is a clarifying question or a refusal to guess, stated in the design before launch. Augmentation code should mark unresolved references explicitly rather than passing hopeful blanks to the model. Evaluation includes elliptical questions with missing fields, because that is where invented referents appear. In the exam, an option that asks the model to infer the account from tone, or that carries the previous users context forward, is the trap. The disciplined option resolves fields in code, labels them, filters by entitlement, and asks when resolution fails.

## How it works in practice

The example resolves an elliptical question using form fields and presents the result as labelled context. Retrieval filters would use the same resolved values in a full application.

```python
def augment(question, form):
    facts = []
    if form.get('region'):
        facts.append(f"region: {form['region']}")
    if form.get('tier'):
        facts.append(f"product tier: {form['tier']}")
    return {
        'question': question,
        'context': facts,
        'needs_clarification': 'last month' in question and not form.get('account_id'),
    }
```

The function never guesses an account identifier. It labels what the form supplied, flags the unresolved date reference for clarification, and returns a structure retrieval can filter on. In the full application the resolved region and tier would constrain the index search before any passage reached the prompt, which prevents wrong tier evidence from being retrieved at all. Notice that intent handling would sit beside this function, classifying the question into billing or coverage before instructions were assembled. Exam scenarios compress these steps into one tempting prompt edit. The correct design keeps resolution in code, labels context for the model, filters by entitlement, and clarifies when a reference cannot be resolved. Read failures qualitatively before you reach for a larger model. Sort a sample of bad answers into groups such as missing evidence, wrong evidence, ignored format, unsafe content, and correct content in the wrong tone. Each group points at a different component, and only some groups respond to model choice at all. This sorting step is slow for an hour and fast for the rest of the project, because it stops the team from paying for a bigger model to fix a data problem. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. Intent handling deserves explicit precedence rules when signals conflict. A form field saying premium tier and a question mentioning standard plan cannot both steer retrieval, so the design states which source wins and when clarification is required instead. Precedence rules belong in augmentation code with tests for conflicting inputs, because the model will otherwise average contradictory context into confident fiction. Log the resolved context per request in traces, so a wrong tier answer can be traced to a resolution error rather than blamed on retrieval. Exam stems plant conflicting fields deliberately. The disciplined answer resolves them in code by stated precedence, labels the result for the model, and clarifies when precedence cannot settle the reference.

### Comparison

| Context source | Example | Used for |
| --- | --- | --- |
| Key form fields | Region, tier, account identifier | Retrieval filters and labelled prompt facts |
| Terms in the question | Product name or policy pattern | Entity aware search and filters |
| Detected intent | Billing versus coverage versus how to | Evidence selection and answer shape |
| Missing fields | Unresolved account or date | Clarifying question instead of a guess |

Context must be resolved, labelled, and entitlement checked before retrieval, not guessed by the model.

## Common pitfalls

- Letting the model infer account, tier, or dates from tone and phrasing.
- Dumping the whole form or a prior conversation into the prompt as raw context.
- Retrieving before resolving fields, so wrong tier evidence enters the prompt.
- Passing blank unresolved references to the model instead of clarifying.
- Carrying one users context into another session through shared prompt state.

## Exam focus

- Resolve elliptical references from structured fields before retrieval runs.
- Extract terms and intent to guide filters, evidence choice, and answer shape.
- Present context as labelled bounded facts with entitlement filters applied.
- Clarify when a needed reference cannot be resolved from supplied fields.

## Summary

- Elliptical questions need resolved fields before retrieval or generation.
- Fields, terms, and intent are the three augmentation sources.
- Labelled facts and entitlement filters belong in the augmented prompt.
- Unresolved references trigger clarification, never a model guess.
- Cross user context leakage is an augmentation design failure.
