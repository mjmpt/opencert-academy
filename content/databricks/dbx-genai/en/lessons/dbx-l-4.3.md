---
id: dbx-l-4.3
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.3]
lang: en
title: "Coding a simple chain according to requirements"
summary: "['A simple chain is requirement sentences turned into stages.', 'Plain functions express fixed flows without framework ceremony.', 'Citations need identifier carrying stages from retrieval to return.', 'Empty retrieval takes a coded refusal branch before any model call.', 'Test each stage separately, including the boring branches.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
  - url: https://docs.databricks.com/aws/en/agents/custom-agents/non-conversational-agents
    title: "Non-conversational AI agents using MLflow (Databricks docs)"
    checked: 2026-12-10
    expect: ["Non-conversational AI agents using MLflow"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

Requirements for a first releasable assistant are deliberately narrow. Accept a question, retrieve passages from the manuals index, build a grounded prompt, call the model, and return the answer with citations. No agents, no tools, no multi step reasoning. The engineer must code this simple chain plainly, with each requirement visible as a stage, rather than reaching for framework machinery the requirements never asked for.

## What you need to know

### Requirements map one to one onto stages

Simple chain coding starts by turning each requirement sentence into a stage with an input and output. Accept question becomes the entry function. Retrieve passages becomes the index call. Build prompt becomes the template step. Call model becomes the endpoint call. Return with citations becomes the post processing step. When a requirement has no stage, the code will not do it, and when a stage has no requirement, it is gold plating the exam will punish. This mapping discipline is the plain code counterpart of the framework selection lesson. Read the requirement list aloud and point at the stage for each line before writing function bodies.

### Plain functions beat framework ceremony at this size

A linear flow with four stages needs no agent runtime, no callback system, and no dependency graph hidden inside a framework. Small functions with explicit arguments are easier to test, easier to explain in review, and easier to serve later inside a pyfunc wrapper from the previous lesson. Frameworks remain welcome when the component inventory grows, as domain three covered. The error is adopting machinery for a fixed flow because a tutorial did. Exam stems describing a simple requirement set and a baroque proposed implementation are testing restraint. Choose the plainest code that expresses every requirement stage clearly.

### Citations are produced by a stage, not by hope

Returning citations requires the retrieval stage to preserve passage identifiers alongside text, the prompt stage to expose those identifiers, and the answer stage to carry the identifiers the generation actually used. Code that returns only concatenated passage text cannot manufacture citations afterwards without a second lookup dance. Design the return record early: answer text, citation identifiers, and refusal flag. That record shape then dictates what post processing validates. Stems that demand sourced answers and offer code returning bare text are missing the citation stage. Naming the record before coding prevents the retrofit scramble.

### Refusal on empty retrieval is a coded branch

When retrieval returns no covering passage, the simple chain should return the structured refusal from the design instead of calling the model with an empty evidence block and inviting invention. The branch is three lines and it carries the grounding contract of the whole course. Tests cover it with a question outside the corpus. Likewise, malformed questions fail validation in the entry stage. Simple does not mean permissive. The exam rewards chains whose boring branches are explicit, because production incidents live in those branches while demos live on the happy path.

## How it works in practice

The example codes the four stage chain with plain functions and an explicit refusal branch. Retriever and model calls are helper functions a deployment binds to platform clients.

```python
def answer_question(question, retrieve, call_model):
    if not question.strip():
        return {'answer': '', 'citations': [], 'refused': True}
    passages = retrieve(question)
    if not passages:
        return {'answer': '', 'citations': [], 'refused': True}
    evidence = '\n'.join(p['text'] for p in passages)
    prompt = f'Answer from the evidence.\n{evidence}\nQuestion: {question}'
    reply = call_model(prompt)
    return {
        'answer': reply,
        'citations': [p['id'] for p in passages],
        'refused': False,
    }
```

Each requirement is visible. Entry validation handles the empty question, retrieval produces passages with identifiers, the prompt stage joins evidence and question, and the return record carries citations from the same passages the model saw. Swap the helper functions for platform clients and the structure survives unchanged, which is how this code later becomes the pyfunc artefact from the adjacent lesson. Note what is absent: no agent loop, no tool dispatch, no framework import. Requirements asked for a fixed chain, and the code is exactly that fixed chain. In the exam, match code shape to requirement shape and distrust implementations that add runtime drama the requirements never requested. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Configuration drift is the quiet enemy of assembled systems. Endpoint names, index identities, prompt aliases, and embedding bindings are recorded at release time, then edited informally during incidents and forgotten. Schedule drift audits that compare live configuration against the release record and investigate every difference as either an approved change missing paperwork or an incident shortcut needing reversal. Drift audits are cheap when bindings are named in code and configuration, and nearly impossible when they live in notebook state. Treat the release record as the configuration source of truth, and make production edits flow through the same pipeline stages that created the record originally. Simple chains benefit from one deliberate omission review before release. List capabilities the code does not have, such as agents, tools, memory, and multi step reasoning, and confirm each omission matches the requirements rather than an overlooked need. That negative checklist prevents both gold plating and silent gaps, because reviewers can challenge an omission directly instead of hunting for absent features in code. Requirements changes later re-enter through the same list, turning scope growth into explicit additions with tests. Exam options sometimes praise a simple chain for doing everything imaginable. The correct simple chain does exactly its requirements, visibly, and nothing else without a requirement demanding it.

### Comparison

| Requirement | Code stage | Test that proves it |
| --- | --- | --- |
| Accept a question | Entry validation function | Empty question returns a refusal record |
| Retrieve covering passages | Retriever helper with identifiers | Uncovered question hits the refusal branch |
| Ground the answer | Prompt built from retrieved evidence | Evidence block matches retrieved passages |
| Return with citations | Record carrying passage identifiers | Citations equal the passages supplied |

Every requirement sentence needs a visible stage. Extra machinery without a requirement is a design smell.

## Common pitfalls

- Adding an agent runtime to a fixed four stage flow the requirements describe plainly.
- Returning bare text when citations were required and identifiers were discarded.
- Calling the model on empty retrieval instead of taking the refusal branch.
- Hiding stage boundaries inside one long function nobody can test separately.
- Letting helper functions fade into notebook state instead of explicit parameters.

## Exam focus

- Map each requirement sentence to a visible chain stage with a contract.
- Code fixed flows plainly and reserve frameworks for growing component inventories.
- Carry passage identifiers through to a citation bearing return record.
- Code validation and refusal branches explicitly, not as prompt hopes.

## Summary

- A simple chain is requirement sentences turned into stages.
- Plain functions express fixed flows without framework ceremony.
- Citations need identifier carrying stages from retrieval to return.
- Empty retrieval takes a coded refusal branch before any model call.
- Test each stage separately, including the boring branches.
