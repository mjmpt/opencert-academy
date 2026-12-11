---
id: dbx-l-3.6
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-3.6]
lang: en
title: "Implementing LLM guardrails to prevent negative outcomes"
summary: "['Guardrails sit on trust boundaries where untrusted content enters or leaves.', 'Managed Databricks checks cover common AI risks without custom code.', 'Sensitive structured data can be masked while other risks are blocked.', 'Retrieved documents can carry injection and need source side defence.', 'Every guardrail row needs a stated action and trigger tests.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
    title: "Guardrails for AI services (Databricks docs)"
    checked: 2026-12-10
    expect: ["Guardrails for AI services"]
  - url: https://docs.databricks.com/aws/en/ai-gateway/overview-serving-endpoints
    title: "AI Gateway for serving endpoints (Databricks docs)"
    checked: 2026-12-10
    expect: ["AI Guardrails", "inference tables"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
## Scenario

A customer facing assistant occasionally repeats a codename from a retrieved passage, follows instructions hidden in a document, and answers a jailbreak attempt with partial compliance. The team wants guardrails. The engineer must place checks at the input, retrieval, and output boundaries, choose managed checks where they fit, and state what each guardrail blocks, masks, or merely logs.

## What you need to know

### Guardrails belong at every trust boundary

User input is untrusted, retrieved documents are untrusted, and model output is untrusted until checked. Placement follows those boundaries. Input guardrails screen requests for injection and unsafe content before the model sees them. Retrieval side controls filter sensitive passages before they enter a prompt. Output guardrails screen replies for sensitive data, unsafe content, and unsupported claims before users see them. A single output check placed at the end misses injection that already steered retrieval, while a single input check cannot catch a codename that arrived inside a legitimate document. Exam stems name the boundary where the negative outcome entered, and the correct guardrail sits on that boundary.

### Managed checks cover common risks quickly

Databricks guardrail offerings attach managed checks to model and MCP services without custom code, covering risks such as unsafe content, jailbreak attempts, hallucinations, and sensitive data detection. Sensitive data checks can block or mask matched structured values such as card numbers, which differs from judge based checks that deny an interaction. Choosing managed checks first is sound when the risk is common, because the team inherits maintained detectors. Custom rules remain for organisation specific harms, such as a confidential project name appearing in output. The exam expects this ordering: managed coverage for standard risks, custom rules for named local risks, each stated with its action.

### Injection through retrieved text needs source side defence

Documents are a classic injection path, because text the system retrieves as evidence can contain instructions aimed at the model. Defences include filtering instructions out of ingested content where feasible, treating retrieved text as data in the prompt design, validating tool arguments, and screening outputs for actions the user never requested. Tool calling systems need argument checks before execution, since prevention after a tool fires is too late. A stem describing a document that tells the assistant to reveal data is testing source side defence plus output screening together. Prompt wording alone, such as telling the model to ignore instructions in documents, is a weak single layer and rarely the expected complete answer.

### Every guardrail needs a stated action and a test

Block, mask, and log are different actions with different user and operational consequences. Blocking suits unsafe requests. Masking suits structured sensitive values that can be replaced while the answer continues. Log only suits signals under observation before enforcement. State the action per risk, test with adversarial and edge samples, and monitor false positives so legitimate work is not strangled. Guardrail placement also interacts with streaming and endpoint features, so the design notes where checks can actually run. The assessed habit is a small table of risk, boundary, check, and action, proven on samples. Vague promises to be safe fail that habit on sight.

## How it works in practice

The example encodes a guardrail plan as data: risk, boundary, action. A Databricks service policy can then implement the managed rows, with custom rules added for the codename case.

```python
PLAN = [
    {'risk': 'jailbreak in user text', 'boundary': 'input', 'action': 'block'},
    {'risk': 'card number in output', 'boundary': 'output', 'action': 'mask'},
    {'risk': 'project codename in output', 'boundary': 'output', 'action': 'block'},
    {'risk': 'instruction hidden in document', 'boundary': 'retrieval and tools', 'action': 'block and validate'},
]
```

Read the plan row by row against the scenario incidents. The codename disclosure is an output block with a custom rule, because no managed detector knows the firms codenames. The hidden instruction is handled at retrieval and tool boundaries, before any action executes. The jailbreak attempt is blocked at input. Masking is reserved for structured sensitive values where the answer can safely continue. Each row needs test samples that trigger it and false positive samples that must pass. In the exam, match the incident boundary named in the stem to the guardrail row, choose managed checks for common risks, and add custom rules only where the risk is organisation specific. Treat every prompt change during development as an experiment with one variable at a time. Change the instruction, or the retrieved context, or the model, then rerun the same small labelled set. Changing three things at once produces a score and no explanation, and the explanation is the part you need when the score falls in production. A short run log that names the single changed variable beside the outcome is enough discipline for most teams. Edge case hunting should be scheduled, not left to inspiration. Maintain a list of awkward inputs known to break language systems, such as instructions embedded in evidence, missing fields, conflicting sources, very long inputs, and requests in each supported language. Run that list after every material change to prompts, models, retrieval, or guardrails, even when headline metrics improve. Headline metrics average over the traffic you already handle well. Edge lists probe the traffic you handle badly. Exam scenarios are built from edge lists in prose form, which is why candidates who practise with awkward inputs recognise the planted defect in a stem before reading the options. Guardrail tuning needs a false positive budget owned by product as well as security. Every blocked legitimate request is a user failure that support teams will route around if the control feels arbitrary. Sample blocked traffic weekly, label legitimate blocks, and tune rules or add allow paths with the same ceremony as adding new detections. Publish block rates by attack class so tuning effort follows evidence. A guardrail that blocks a rare attack perfectly while refusing common legitimate work will be disabled during the first launch incident and protect nothing thereafter. Exam stems sometimes praise maximum strictness. The professional answer balances detection with measured legitimate completion, because controls people bypass are controls that do not exist.

### Comparison

| Boundary | Example risk | Typical action |
| --- | --- | --- |
| User input | Jailbreak or unsafe request | Block before the model call |
| Retrieved evidence | Hidden instruction or sensitive passage | Filter, treat as data, validate tool use |
| Model output | Sensitive value or codename | Mask structured data or block custom hits |
| Tool execution | Malicious or mistaken arguments | Validate arguments before the tool fires |

Managed checks cover common risks. Organisation specific harms need custom rules with stated actions.

## Common pitfalls

- Placing one output check and declaring the system guarded at every boundary.
- Relying on a prompt instruction to ignore instructions hidden in documents.
- Blocking structured sensitive data that masking would handle while preserving the answer.
- Deploying guardrails with no adversarial samples and no false positive tests.
- Skipping tool argument validation until after a harmful action has executed.

## Exam focus

- Place guardrails at input, retrieval, output, and tool boundaries by risk entry point.
- Prefer managed checks for unsafe content, jailbreak, hallucination, and sensitive data.
- Add custom rules for organisation specific harms such as codenames.
- State block, mask, or log action per risk and prove each row on samples.

## Summary

- Guardrails sit on trust boundaries where untrusted content enters or leaves.
- Managed Databricks checks cover common AI risks without custom code.
- Sensitive structured data can be masked while other risks are blocked.
- Retrieved documents can carry injection and need source side defence.
- Every guardrail row needs a stated action and trigger tests.
