---
id: dbx-l-1.3
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-1.3]
lang: en
title: "Selecting chain components for desired inputs and outputs"
summary: "A chain is a sequence of stages, each with an input shape and an output shape. Work backwards from the desired final output to find the stages that must exist. Retrieval must precede prompt construction when evidence belongs in the prompt. Validation and parsing after the model call are chain stages, not afterthoughts. Diagnose by testing one stage with a fixed input at a time."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/retrieval-augmented-generation
    title: "RAG on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["retrieval-augmented generation", "Delta Lake"]
  - url: https://docs.databricks.com/aws/en/mlflow/
    title: "MLflow on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["MLflow", "Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A team has a working prompt and a model endpoint, yet the application still fails. Users type short questions, the system needs supporting passages from a document store, the prompt must combine question and evidence, and the reply must return as text plus citations. The lead asks the engineer to draw the chain component by component and justify each component from the inputs and outputs the stage requires, instead of describing the whole application as one prompt.
:::

## What you need to know

### A chain is a sequence of typed stages

Each component in a chain consumes one shape of data and produces another. A retriever consumes a question and produces passages. A prompt template consumes passages and a question and produces a formatted text or message list. A model component consumes that prompt and produces generated text. A parser consumes generated text and produces a record or a display form. Drawing the chain this way exposes missing stages immediately. If no component produces citations, the application cannot return citations no matter how good the prompt sounds. Exam stems that describe a desired final output are asking you to work backwards through the stages that could produce it.

### Components are chosen by their contract

Select each component by asking what it accepts and what it returns. A vector store retriever returns passages ranked by similarity to an embedded query. A keyword component returns passages matched on terms. A SQL component returns rows. None of these is universally better; the question and the data decide. The same logic applies at the end of the chain. A plain text model call suits a human reader, while a structured output component suits a parser. When two options differ only in component order, test the order against the contracts. Evidence must be retrieved before it can be inserted into a prompt, and a prompt must be built before the model can consume it.

### Pre-processing and post-processing are components too

Upstream code that rewrites a user question, extracts a year or a product name, or filters retrieved passages by document date is part of the chain even though it never calls a model. Downstream code that validates a reply, attaches citations, or converts text to a record is also part of the chain. Leaving these stages implicit is how applications end up with formats that only work for the inputs the developer tried. In exam scenarios, a stage described as cleaning the question or checking the answer before display is a chain component with a contract, and omitting it from your drawing is a design error the stem is inviting you to catch.

### Swap one component at a time during diagnosis

When a chain misbehaves, replace one stage with a known good input and observe the output. Feed the prompt builder a fixed passage set and a fixed question. If the output is still wrong, the fault sits in the prompt or the model stage. If the output becomes correct, the fault sits upstream in retrieval. This isolation method mirrors how the exam constructs stems, with one stage described as correct and the symptom located in another. Naming the faulty stage by its contract, rather than by a vague feeling about the application, is the assessed skill in this objective.

## How it works in practice

The example sketches a chain as small functions with explicit inputs and outputs. Each function can be tested alone, which is exactly how a misbehaving application gets diagnosed in practice.

```python
def retrieve(question):
    return ["Passage A", "Passage B"]

def build_prompt(question, passages):
    evidence = "\n".join(passages)
    return f"Question: {question}\nEvidence:\n{evidence}"

def run_chain(question):
    passages = retrieve(question)
    prompt = build_prompt(question, passages)
    return prompt  # the model call consumes this prompt downstream
```

Read the functions as contracts. retrieve accepts a question and returns passages, build_prompt accepts both and returns one prompt, and the model stage downstream accepts that prompt. If a requirement appears, such as returning citations, a new stage must be added or an existing stage must change its return shape. That is the reasoning the objective tests. A stem might state that the model receives a bare question with no evidence and ask which component is missing. The answer is the retriever stage, placed before prompt construction, because the prompt builder has nothing to insert without it.

One more contract check catches a frequent drafting slip. Write the desired final output on a card before drawing stages, including whether citations, identifiers, or only display text must survive to the end. Then trace that card backwards through parser, model, prompt, and retriever stages. A required output with no producing stage is visible immediately when the trace is drawn in that direction, while forward drafting from the user question tends to forget the tail of the chain until integration testing. Keep the card in the design ticket, because reviewers can then audit the chain against the promised output without reconstructing intent from code.

### Comparison

| Chain stage | Input | Output |
| --- | --- | --- |
| Retriever | User question | Ranked passages or rows |
| Prompt builder | Question plus retrieved evidence | Formatted prompt for the model |
| Model call | Formatted prompt | Generated text |
| Parser or validator | Generated text | Record, display text, or citation list |

If a desired output has no producing stage in the drawing, the design is incomplete regardless of prompt quality.

:::predict Users ask a short question, but the reply must include text and citations from a document store. The endpoint receives only the question and returns uncited prose. Which missing handoff should the engineer add?
Add retrieval that returns ranked passages, then build a prompt from the question and evidence. The model produces text; a parser or validator must preserve the cited passage identifiers in the final output. Each stage needs an explicit input and output contract.
:::

```oca-lab
{
  "id": "dbx-genai-1-3-chain-handoffs",
  "type": "branch",
  "title": "Build the question-to-citation chain",
  "start": "retrieve",
  "nodes": {
    "retrieve": {
      "prompt": "Users ask short questions and need supporting passages from a document store. The current endpoint receives only the question. Which stage should be added before prompt construction?",
      "choices": [
        {
          "label": "Make the prompt longer and ask the model to cite the internal manuals from memory.",
          "verdict": "avoid",
          "outcome": "The chain still has no retrieved evidence",
          "explain": "A stronger prompt cannot supply passages that were never fetched. The model may produce plausible but unsupported citations."
        },
        {
          "label": "Retrieve ranked passages or rows from the approved store using the question.",
          "verdict": "best",
          "outcome": "The next stage receives evidence as well as the question",
          "explain": "The required answer depends on corpus evidence. A retriever supplies candidate passages; the prompt builder can then combine those passages with the user question.",
          "next": "format"
        }
      ]
    },
    "format": {
      "prompt": "The model returns generated text, but the application needs text plus passage identifiers. What should complete the chain?",
      "choices": [
        {
          "label": "Return the generated text as-is and let the display infer the cited passage.",
          "verdict": "avoid",
          "outcome": "The required citation output has no producing stage",
          "explain": "The display cannot reliably infer which retrieved passage supports the answer. The output contract must explicitly carry source identifiers."
        },
        {
          "label": "Add a parser or validator that checks the response and returns text with citation identifiers.",
          "verdict": "best",
          "outcome": "The final output matches the application contract",
          "explain": "A defined final stage converts model output into the required text and citation structure, and can reject a response that omits its evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Describing the application as a single prompt when retrieval and parsing stages are also required.
- Placing prompt construction before retrieval, so evidence has nowhere to enter the prompt.
- Choosing a component by popularity instead of by the input and output contract it offers.
- Forgetting pre-processing that extracts fields or rewrites the question before retrieval.
- Diagnosing the whole chain from the final answer instead of testing one stage at a time.
:::

:::exam-lens Exam focus
- Draw a chain as stages with explicit inputs and outputs for a given requirement.
- Select and order components by matching their contracts to the desired shapes.
- Include pre-processing and post-processing stages in the drawing.
- Isolate a faulty stage by feeding it a fixed input and checking its output.
:::

## Summary

- A chain is a sequence of stages, each with an input shape and an output shape.
- Work backwards from the desired final output to find the stages that must exist.
- Retrieval must precede prompt construction when evidence belongs in the prompt.
- Validation and parsing after the model call are chain stages, not afterthoughts.
- Diagnose by testing one stage with a fixed input at a time.
