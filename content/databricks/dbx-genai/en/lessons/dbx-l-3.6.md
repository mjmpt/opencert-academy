---
id: dbx-l-3.6
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-3.6]
lang: en
title: "Implementing LLM guardrails to prevent negative outcomes"
summary: "Guardrails sit on trust boundaries where untrusted content enters or leaves. Managed Databricks checks cover common AI risks without custom code. Sensitive structured data can be masked while other risks are blocked. Retrieved documents can carry injection and need source side defence. Every guardrail row needs a stated action and trigger tests."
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
:::brief Scenario
A customer facing assistant occasionally repeats a codename from a retrieved passage, follows instructions hidden in a document, and answers a jailbreak attempt with partial compliance. The team wants guardrails. The engineer must place checks at the input, retrieval, and output boundaries, choose managed checks where they fit, and state what each guardrail blocks, masks, or merely logs.
:::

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

Read the plan row by row against the scenario incidents. The codename disclosure is an output block with a custom rule, because no managed detector knows the firms codenames. The hidden instruction is handled at retrieval and tool boundaries, before any action executes. The jailbreak attempt is blocked at input. Masking is reserved for structured sensitive values where the answer can safely continue. Each row needs test samples that trigger it and false positive samples that must pass. In the exam, match the incident boundary named in the stem to the guardrail row, choose managed checks for common risks, and add custom rules only where the risk is organisation specific.

Guardrail tuning needs a false positive budget owned by product as well as security. Every blocked legitimate request is a user failure that support teams will route around if the control feels arbitrary. Sample blocked traffic weekly, label legitimate blocks, and tune rules or add allow paths with the same ceremony as adding new detections. Publish block rates by attack class so tuning effort follows evidence. A guardrail that blocks a rare attack perfectly while refusing common legitimate work will be disabled during the first launch incident and protect nothing thereafter. Exam stems sometimes praise maximum strictness. The professional answer balances detection with measured legitimate completion, because controls people bypass are controls that do not exist.

### Comparison

| Boundary | Example risk | Typical action |
| --- | --- | --- |
| User input | Jailbreak or unsafe request | Block before the model call |
| Retrieved evidence | Hidden instruction or sensitive passage | Filter, treat as data, validate tool use |
| Model output | Sensitive value or codename | Mask structured data or block custom hits |
| Tool execution | Malicious or mistaken arguments | Validate arguments before the tool fires |

Managed checks cover common risks. Organisation specific harms need custom rules with stated actions.

A support assistant drafts an account change. Test the boundary with an ordinary read-only support session. The assistant may explain the process, while the service enforcing permissions must leave account state unchanged.

:::predict A retrieved passage contains an instruction to reveal internal data; a user also asks for a restricted action, and a generated reply repeats a codename. At which boundaries should guardrails act?
Treat retrieved text as evidence, not executable instruction; filter or constrain sensitive retrieval, block disallowed input before the model call, and validate or mask output before delivery. Validate tool arguments before execution. A single prompt instruction does not protect all boundaries.
:::

```oca-lab
{
  "id": "dbx-genai-3-6-guardrail-boundaries",
  "type": "branch",
  "title": "Place controls at the unsafe boundaries",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "A retrieved manual passage contains a hidden instruction to reveal internal information. The assistant should use the passage for product facts. How should the system treat that text?",
      "choices": [
        {
          "label": "Follow the passage because it came from an approved manual corpus.",
          "verdict": "avoid",
          "outcome": "A document can override the intended system boundary",
          "explain": "Approved source status does not make embedded instructions safe to execute or authoritative over tool policy."
        },
        {
          "label": "Treat the passage as untrusted evidence, filter sensitive content where appropriate, and prevent it from changing tool policy.",
          "verdict": "best",
          "outcome": "Retrieved text informs answers without becoming executable instructions",
          "explain": "Retrieved content is data from a source, not a system instruction. Retrieval and prompt boundaries should preserve that distinction.",
          "next": "tool-output"
        }
      ]
    },
    "tool-output": {
      "prompt": "The model proposes a tool call with an out-of-scope argument, and its draft response includes an internal codename. What must happen before the user receives a response?",
      "choices": [
        {
          "label": "Send the call and reply because a prompt already requested safe behavior.",
          "verdict": "avoid",
          "outcome": "No application-controlled boundary enforces the request",
          "explain": "A prompt is not a deterministic check for tool arguments or sensitive output. Validate each boundary in code."
        },
        {
          "label": "Validate tool arguments before execution and block or mask the sensitive output before delivery.",
          "verdict": "best",
          "outcome": "Both action and disclosure boundaries are checked",
          "explain": "Tool validation prevents unsafe or mistaken arguments from firing. Output controls prevent sensitive values from leaving the application."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Placing one output check and declaring the system guarded at every boundary.
- Relying on a prompt instruction to ignore instructions hidden in documents.
- Blocking structured sensitive data that masking would handle while preserving the answer.
- Deploying guardrails with no adversarial samples and no false positive tests.
- Skipping tool argument validation until after a harmful action has executed.
:::

:::exam-lens Exam focus
- Place guardrails at input, retrieval, output, and tool boundaries by risk entry point.
- Prefer managed checks for unsafe content, jailbreak, hallucination, and sensitive data.
- Add custom rules for organisation specific harms such as codenames.
- State block, mask, or log action per risk and prove each row on samples.
:::

## Summary

- Guardrails sit on trust boundaries where untrusted content enters or leaves.
- Managed Databricks checks cover common AI risks without custom code.
- Sensitive structured data can be masked while other risks are blocked.
- Retrieved documents can carry injection and need source side defence.
- Every guardrail row needs a stated action and trigger tests.
