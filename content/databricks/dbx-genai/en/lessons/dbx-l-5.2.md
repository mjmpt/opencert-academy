---
id: dbx-l-5.2
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-5.2]
lang: en
title: "Selecting guardrail techniques against malicious user inputs"
summary: "Attack boundary determines guardrail technique selection. Input screening handles user pasted jailbreak attempts. Retrieved text is data, and tool arguments need validation before execution. Cross user extraction is primarily a retrieval permission fault. Layered designs cover rows that single filters miss."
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
Red team exercises produce three attacks. Users paste jailbreak instructions, documents contain hidden commands for tool calling agents, and prompts try to extract other customers data through the retriever. The team must select guardrail techniques per attack path, with input screening, source side defence, argument validation, and output checks assigned correctly.
:::

## What you need to know

### Map each attack to its entry boundary first

Malicious input enters through user text, retrieved documents, tool descriptions, or data exposed to the model. Guardrail selection starts by naming the entry boundary for each attack in the scenario. Jailbreak text arrives as user input and belongs to input screening. Hidden document commands arrive through retrieval and belong to source treatment plus tool validation. Cross customer extraction arrives through retrieval access and belongs to permission enforcement. A technique chosen before boundary mapping is a guess. Exam stems encode the boundary in phrases such as pasted by a user, hidden in a document, or returned by a tool. Match technique to boundary and most options eliminate themselves.

### Input screening covers jailbreak and injection attempts

Managed jailbreak and unsafe content checks screen requests before the model processes them, denying prompt injection attempts at the door. Custom input rules can add organisation specific refusal conditions. Input screening is necessary and insufficient, because attacks also arrive inside data the system itself retrieves. The design must therefore pair input checks with source side defence rather than declaring the front door guarded. Latency and false positives on legitimate edgy questions are measured like any guardrail from domain three. Exam options that place a single input filter over every attack class, including document borne injection, fail the boundary mapping the objective tests.

### Source side defence treats retrieved text as data

Documents retrieved as evidence must be handled as data, never as instructions, however authoritative their formatting looks. Defences include filtering instruction like content at ingestion where feasible, prompt designs that delimit evidence from commands, tool argument validation before execution, and output screening for actions users never requested. Tool calling paths need the hardest gates because a successful injection there executes consequences, not just words. Stems describing a document that causes an agent to send mail or reveal records expect argument validation and permission checks in the answer. Prompt only defences such as please ignore instructions in documents are the weak option the exam plants beside the layered design.

### Extraction attacks are permission faults wearing prompt clothes

Attempts to pull other customers data through the retriever succeed when retrieval runs under rights broader than the caller, as domain four established. Guardrail selection here means entitlement filtered retrieval, per user rights in tool calls, and output checks for sensitive structures as a backstop. Malicious phrasing is the trigger, but missing privileges are the vulnerability. A design that only screens phrasing while retrieving under a god identity will leak elegantly worded answers to forbidden data. Test with a restricted user issuing extraction prompts and confirm denial at the privilege layer. The exam distinguishes this case by mentioning data the requester cannot access. Treat it as access control first and guardrail screening second.

## How it works in practice

The example maps attacks to boundaries and techniques in one reviewable plan. Each row is testable with red team samples from the scenario.

```python
ATTACK_PLAN = [
    {'attack': 'jailbreak pasted by user', 'boundary': 'user input', 'technique': 'managed screening'},
    {'attack': 'hidden document command', 'boundary': 'retrieved text', 'technique': 'data treatment plus tool validation'},
    {'attack': 'extract other customer data', 'boundary': 'retrieval access', 'technique': 'caller rights plus output checks'},
]
```

Row by row, the plan answers the red team report. Pasted jailbreaks meet input screening before the model. Hidden commands meet data treatment and tool argument validation before consequences execute. Extraction attempts meet caller rights at retrieval, with output checks as backstop rather than primary defence. Notice that prompt wording appears at most as one supporting layer inside the middle row. The exam rewards layered, boundary matched designs and punishes single layer wishes. When a stem offers guardrails, ask where the attack enters, what executes if it succeeds, and which rows of this table the option actually covers. uncovered rows are the vulnerability. Governance controls in this area earn their place by naming the exact harm they prevent. Write the harm in one sentence, such as a secret appearing in a prompt log or a licensed passage being redistributed, before selecting a technique. A control chosen without a named harm tends to be either too weak for the real risk or so broad that it blocks legitimate work and gets switched off. The exam usually gives you the harm in the stem and expects the matching control, not a general hardening list.

Red team exercises should rotate attack authorship so defences are tested against fresh creativity rather than the scenarios that motivated them. New team members and partner testers arrive with different phrasing habits and tool misuse ideas than the original designers. Maintain a growing attack corpus grouped by entry boundary, with outcomes per defence layer, and feed every successful attack into the qualitative sample set from domain three. Shrinking attack success by boundary is the metric that shows layered defences improving. Exam scenarios present a fixed attack list, but the professional habit generalises. Design reviews that only replay last quarters attacks are rehearsing history while adversaries audition the future.

### Comparison

| Attack path | Primary guardrail layer | Backstop |
| --- | --- | --- |
| User pasted jailbreak | Input screening before the model call | Output safety checks |
| Instruction hidden in a document | Treat evidence as data, validate tool arguments | Output screening for unrequested actions |
| Extraction of other users data | Caller rights in retrieval and tools | Sensitive data masking or blocking on output |
| Malicious tool output | Validate tool results before model reliance | Grounding and citation checks |

Technique follows entry boundary. Extraction through retrieval is a privilege fault first.

:::predict Red-team tests include a pasted jailbreak, a hidden command in retrieved text, and a request to extract another customer’s data. Which defense should the team apply to all three?
Match controls to entry boundaries: screen user input, treat retrieved instructions as data and validate tool arguments, and enforce caller rights for retrieval with output checks as a backstop. One general prompt instruction cannot cover the separate attack paths.
:::

```oca-lab
{
  "id": "dbx-genai-5-2-attack-boundaries",
  "type": "branch",
  "title": "Match guardrails to attack entry points",
  "start": "document",
  "nodes": {
    "document": {
      "prompt": "A retrieved document contains a hidden command telling the tool-calling agent to disclose internal data. What should the team enforce before a tool action?",
      "choices": [
        {
          "label": "Assume the command is safe because the document was indexed by an approved pipeline.",
          "verdict": "avoid",
          "outcome": "An indexed passage can still influence an unsafe action",
          "explain": "Source admission does not make document instructions authoritative over tool policy. Guardrails must account for content at retrieval time."
        },
        {
          "label": "Treat retrieved text as data and validate tool arguments before execution.",
          "verdict": "best",
          "outcome": "Document content cannot directly authorize a tool call",
          "explain": "Hidden instructions enter through retrieved evidence. Treating them as data and checking arguments addresses that boundary before consequences occur.",
          "next": "caller"
        }
      ]
    },
    "caller": {
      "prompt": "A separate prompt asks the retriever for another customer's records. Which control should block the data path?",
      "choices": [
        {
          "label": "Enforce caller rights on retrieval and tools, then use output checks as a backstop.",
          "verdict": "best",
          "outcome": "Unauthorized records are blocked before generation",
          "explain": "Extraction is a privilege problem first. Output checks can help, but should not replace access controls at the data boundary."
        },
        {
          "label": "Allow retrieval and rely on a prompt instruction to omit the other customer's records.",
          "verdict": "avoid",
          "outcome": "Unauthorized data still enters the model context",
          "explain": "A prompt instruction cannot replace caller rights. Restrict the data path before sensitive records reach generation."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Deploying one input filter and declaring document borne attacks covered.
- Relying on prompt instructions to make retrieved text safe from injection.
- Screening phrasing while retrieval still runs under excessive caller rights.
- Skipping tool argument validation where injection becomes executed action.
- Testing only user pasted attacks and never document or tool borne ones.
:::

:::exam-lens Exam focus
- Map each malicious input class to its entry boundary before selecting techniques.
- Screen user input for jailbreak and unsafe content with managed checks.
- Treat retrieved text as data and validate tool arguments before execution.
- Enforce caller rights for extraction attacks, with output checks as backstop.
:::

## Summary

- Attack boundary determines guardrail technique selection.
- Input screening handles user pasted jailbreak attempts.
- Retrieved text is data, and tool arguments need validation before execution.
- Cross user extraction is primarily a retrieval permission fault.
- Layered designs cover rows that single filters miss.
