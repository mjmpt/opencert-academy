---
id: dbx-l-5.1
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-5.1]
lang: en
title: "Using masking techniques as guardrails to meet a performance objective"
summary: "Masking replaces structured sensitive values while interactions continue. Blocking remains right for unsafe requests and custom secret hits. Pattern checks handle card and identifier formats deterministically. Masking must precede logging and storage, not follow display. Triggered and false positive samples prove the performance objective."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/service-policies
    title: "Guardrails for AI services (Databricks docs)"
    checked: 2026-12-10
    expect: ["Guardrails for AI services"]
  - url: https://docs.databricks.com/aws/en/data-governance/unity-catalog/
    title: "What is Unity Catalog (Databricks docs)"
    checked: 2026-12-10
    expect: ["Unity Catalog"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support assistant must keep answers useful while card numbers and national identifiers in retrieved passages never reach users or logs. Blocking every response that contains a sensitive pattern would break legitimate billing help, since users often need the last digits discussion masked rather than refused. The engineer must use masking as a guardrail that meets the response performance objective without leaking structured sensitive data.
:::

## What you need to know

### Masking preserves the interaction while removing the secret

A masking guardrail replaces matched sensitive values with redacted placeholders so the conversation continues without exposing the underlying data. Blocking suits requests that should not proceed at all, while masking suits responses whose legitimate content surrounds a replaceable secret. The performance objective in the scenario is twofold: sensitive values must not appear, and billing help must remain usable. Masking is the technique that satisfies both halves, where a blanket block satisfies only the first. Databricks sensitive data detection illustrates the distinction, since pattern based checks can mask structured values such as card numbers instead of only denying interactions. Exam stems encode the objective in a clause about keeping the service useful, and masking is the matching technique.

### Match masking to structured patterns and custom values

Pattern based masking works well for structured sensitive data with recognisable formats, such as payment card numbers and government identifiers, including checksum style validation where the platform provides it. Organisation specific secrets, such as project codenames, need custom rules because no generic pattern knows them. Those custom cases may block rather than mask when even the placeholder context is sensitive. Place masking checks on the boundaries where secrets travel: retrieval content entering prompts, and output leaving for users and logs. A stem describing a codename in a passage points at filtering plus custom output rules, while a stem describing card numbers in otherwise legitimate answers points at pattern masking. Naming the data shape selects the technique.

### Mask before logging, storage, and display

A secret masked only at display time has already been copied into prompts, traces, inference tables, and tool arguments along the way. Guardrail placement must therefore mask at ingestion and retrieval boundaries as well as at output, so stored chunks and logs never carry the raw values. The performance objective includes operability: masked values in logs stay useful for debugging counts and patterns without becoming a secret archive. Reviewers should inspect a sample log line and a sample prompt trace after configuration. Exam options that mask the final answer but log raw requests invert the protection order and fail the scenario clause that mentions logs or stored evidence.

### Test masking with triggered and legitimate samples

Masking tests include triggered samples for each pattern, legitimate samples that resemble sensitive formats without being secrets, and end to end runs proving billing help still completes. False positive rates matter because overmasking destroys the performance objective from the other direction. Deterministic pattern checks behave consistently, which makes regression samples stable across model changes. Record per pattern trigger counts and false positives in monitoring so new document types do not silently widen exposure. The exam expects this measurement habit. A masking proposal with no triggered samples, no false positive samples, and no log inspection is a promise, not a guardrail.

## How it works in practice

The example encodes placeholder replacement for structured patterns as a reviewable function shape. Production masking uses the platform guardrail checks attached to the service, with custom rules for organisation specific values.

```python
PATTERNS_TO_MASK = ['payment card', 'national identifier']

def mask_value(value):
    # Production checks match structured formats and checksums before replacement.
    return '***MASKED***' if value else value
```

The placeholder function marks the contract rather than reimplementing detectors: matched structured values are replaced, surrounding legitimate text survives, and the raw value never reaches display or storage. Billing staff can still discuss the masked reference with the customer, which is the performance objective preserved. Custom codenames follow the adjacent custom rule path from domain three, blocking where placeholders would still leak context. When review asks where masking sits, answer with boundaries: incoming retrieved content, outgoing responses, and every log or table those flows touch. Mask late and the secret has already travelled. Mask at the boundaries and the whole pipeline stays useful without carrying raw values.

Masking reviews should inspect stored artefacts, not only live answers. Sample chunk tables, prompt traces, and inference records after configuration and search for raw patterns with the same detectors used at the boundary. A clean final answer beside dirty stored traces means masking was placed too late in the flow. Treat the search itself as a release gate with recorded results per store. Exam stems occasionally mention logs explicitly to test this placement reasoning. The correct design masks at ingestion and retrieval as well as output, then proves cleanliness in the stores reviewers can query later, because secrets at rest are the breach that survives the conversation ending.

### Comparison

| Technique | Interaction outcome | Best fit |
| --- | --- | --- |
| Masking | Answer continues with values replaced | Structured secrets inside legitimate help |
| Blocking | Interaction denied | Unsafe requests and custom codename hits |
| Log only | Full content flows, signal recorded | Observation periods before enforcement |
| Source filtering | Sensitive passages never enter prompts | Secrets known at ingestion time |

Masking meets a dual objective: no raw sensitive values, and helpful interactions that continue.

A masking rule removes every number, including the product code needed to route a repair. Test the rule against paired examples containing product references and personal identifiers. Measure protected values missed, useful values lost and time added to the request.

:::predict The assistant must help with billing while card numbers and national identifiers in retrieved passages never reach users or logs. Blocking every reply containing a sensitive pattern would stop legitimate help. Which guardrail best meets both goals?
Mask matched structured values at input, retrieval, output, and logging boundaries while preserving surrounding legitimate text. Use blocking for custom codenames or unsafe requests where replacement is insufficient, and inspect stored traces and tables with the same detectors.
:::

```oca-lab
{
  "id": "dbx-genai-5-1-mask-boundary",
  "type": "branch",
  "title": "Mask sensitive values without breaking billing help",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "A billing answer needs to discuss a card reference, but the retrieved passage includes a full card number. Blocking every response with a card pattern would also stop legitimate billing help. What should the service do?",
      "choices": [
        {
          "label": "Mask the matched structured number and preserve the surrounding billing explanation.",
          "verdict": "best",
          "outcome": "The answer remains useful without exposing the raw value",
          "explain": "Masking fits structured sensitive values in legitimate help. It replaces the value while allowing surrounding context to continue.",
          "next": "logs"
        },
        {
          "label": "Allow the full response because the customer asked about billing.",
          "verdict": "avoid",
          "outcome": "The raw card value reaches the user",
          "explain": "A legitimate request does not justify exposing a full sensitive identifier. The output boundary still needs a control."
        }
      ]
    },
    "logs": {
      "prompt": "The displayed answer is masked, but an inference trace still contains the original value. Is the guardrail complete?",
      "choices": [
        {
          "label": "Yes. Only customer-visible output needs the mask.",
          "verdict": "avoid",
          "outcome": "Raw sensitive values remain queryable in stored records",
          "explain": "Logs and stored traces can expose the same value after a conversation ends. They are part of the guardrail boundary."
        },
        {
          "label": "No. Apply the same detection and masking policy to retrieved content and stored traces, then verify tables and logs.",
          "verdict": "best",
          "outcome": "Sensitive data is checked across display and storage boundaries",
          "explain": "Masking only the final answer is too late if raw content already reached logs or tables. Review stored artefacts with the same detectors."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Blocking every triggered response and breaking legitimate billing help workflows.
- Masking only the displayed answer while logs and traces retain raw values.
- Assuming generic patterns catch organisation specific codenames without custom rules.
- Skipping false positive samples so overmasking quietly destroys usefulness.
- Treating masking as prompt wording instead of a boundary guardrail check.
:::

:::exam-lens Exam focus
- Choose masking when structured secrets sit inside otherwise legitimate interactions.
- Prefer managed sensitive data checks and add custom rules for local secrets.
- Mask at retrieval, output, and logging boundaries before storage occurs.
- Test triggered samples, false positives, and end to end task completion.
:::

## Summary

- Masking replaces structured sensitive values while interactions continue.
- Blocking remains right for unsafe requests and custom secret hits.
- Pattern checks handle card and identifier formats deterministically.
- Masking must precede logging and storage, not follow display.
- Triggered and false positive samples prove the performance objective.
