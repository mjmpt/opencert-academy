---
id: dbx-l-3.13
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-3.13]
lang: en
title: "Enabling multi-agent systems to retrieve data through Genie and conversational APIs"
summary: "Genie specialists own governed data questions inside a multi-agent system. Conversational interfaces are tool contracts between supervisor and specialist. Resolved context travels with every delegated question. Delegation must preserve caller rights over governed tables. Descriptions and combination rules decide routing and disagreement handling."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/genie/
    title: "Genie (Databricks docs)"
    checked: 2026-12-10
    expect: ["Genie"]
  - url: https://docs.databricks.com/aws/en/agents/agent-bricks/multi-agent-supervisor
    title: "Supervisor Agent for multi-agent systems (Databricks docs)"
    checked: 2026-12-10
    expect: ["Supervisor Agent", "MCP servers"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A supervisor agent must answer questions that need both document evidence and structured business data. Document specialists handle manuals, while a Genie based specialist answers questions over governed tables in natural language. Users complain the supervisor either guesses table facts from documents or ignores the data specialist entirely. The engineer must wire the data specialist through its conversational interface with clear delegation and permissions.
:::

## What you need to know

### Genie specialists answer data questions conversationally

Genie provides a natural language interface over governed data, so a user or a supervisor agent can ask a business question and receive an answer grounded in tables the workspace permits. In a multi-agent design that specialist owns structured data questions, just as a document specialist owns manuals. The supervisor delegates by description, as taught in domain one, and the Genie specialist returns an answer the supervisor can cite or pass through. Exam stems describe this wiring when a combined answer needs numbers from tables plus wording from documents. The assessed skill is delegation design, not writing SQL by hand inside the supervisor prompt.

### Conversational APIs are tool contracts for the supervisor

Whether the specialist is reached through a Genie conversation interface, an agent endpoint, or a serving endpoint with a responses style API, the supervisor sees a tool contract: a question goes in, a grounded answer with its basis comes back. Input must carry the resolved context from domain 3.4, such as product, region, and period, or the specialist will answer a vaguer question than the user asked. Output must preserve the values and any provenance the specialist provides, so the final answer does not paraphrase numbers into errors. Stems mentioning guessed figures beside correct document text point at a missing structured data delegation, however fluent the supervisor sounds.

### Permissions travel with delegation

A supervisor that can ask a data specialist questions on behalf of users must not widen what those users may see. Genie and table access are governed in Unity Catalog, and delegation design must respect caller rights through the specialist path. Passing a privileged identity into every specialist call defeats table level governance and leaks restricted aggregates. The design states whose permissions each delegation runs under and tests with a restricted user. Exam scenarios about a user receiving figures for a region they cannot access are testing this delegation permission path, not prompt wording. Route permissions correctly and the combined answer stays both useful and lawful.

### Descriptions decide routing between document and data specialists

The supervisor routes by specialist descriptions, so the Genie specialist description must own structured questions in recognisable business language, while the document specialist refuses table fact questions explicitly. Combination instructions must state how to handle disagreement between a document claim and a table value, favouring the governed data source for figures. Test routing with questions from each domain and with mixed questions that need both. Misrouting symptoms then become description fixes, as in the Agent Bricks split lesson. The exam expects this three part wiring: specialist ownership by description, context carrying contracts, and permission correct delegation under one coordinator.

## How it works in practice

The example registers two specialists with ownership descriptions and shows the supervisor passing resolved context to the data specialist. Endpoint names are configuration placeholders for the workspace services in use.

```python
SPECIALISTS = {
    'documents': 'Owns manual and policy wording questions. Returns cited passages.',
    'business_data': 'Owns figures and facts from governed tables via Genie. '
                      'Returns values with the basis used.',
}

def ask_data(question, context):
    payload = {'question': question, 'context': context}
    return payload  # sent to the Genie specialist conversational interface
```

The descriptions do the routing work before any model is called. A figures question matches the business_data ownership, a wording question matches documents, and a mixed question triggers both delegations under the combination instructions. The payload shows context travelling with the question, so the specialist answers the resolved business question rather than a pronoun filled fragment. Permissions are applied inside the specialist path, preserving Unity Catalog governance over the tables. In the exam, when a supervisor guesses numbers while accurate passages sit beside it, the missing piece is almost always this data specialist wiring with ownership, context, and rights stated explicitly.

Mixed questions deserve their own test class in multi-agent evaluation. A question needing a figure from tables plus a clause from manuals fails if either delegation drops context or if combination rules mishandle disagreement. Build such questions deliberately, with resolved context fields attached, and assert values, citations, and precedence behaviour separately. Routing accuracy on single domain questions can hide complete failure on mixed ones, which are the questions executives actually ask. Exam stems frequently combine both needs in one sentence. Candidates who test mixed delegations explicitly, with permission checks per specialist, answer those stems with designs that work beyond the demo.

### Comparison

| Wiring element | Supervisor behaviour | Failure when absent |
| --- | --- | --- |
| Specialist ownership descriptions | Routes figures to the data specialist | Supervisor guesses numbers from documents |
| Context carrying payload | Resolved fields travel with the question | Specialist answers a vaguer question than asked |
| Permission correct delegation | Caller rights govern table access | Restricted figures leak through the supervisor |
| Combination instructions | Governed data wins figure disagreements | Contradictory document and table claims merged blindly |

Document evidence and governed table facts are different specialist jobs under one coordinator.

A regional manager asks for last quarter’s revenue and the policy that defines a return. Send the revenue question to the governed data service with the intended region and period. Retrieve the policy from the document source. Before presenting the answer, check that the policy applies to the reported period and identify each source separately.

:::predict A supervisor combines manual evidence with a Genie answer, but the table specialist receives only “what about last month?” and a privileged identity returns a restricted regional figure. What two delegation controls are missing?
Pass resolved product, region, and period context with the question, and enforce the caller’s Unity Catalog rights through the Genie specialist path. Preserve the specialist’s values and provenance for combination. Do not rely on supervisor prompt wording to replace access controls.
:::

```oca-lab
{
  "id": "dbx-genai-3-13-genie-delegation",
  "type": "branch",
  "title": "Delegate governed data questions safely",
  "start": "context",
  "nodes": {
    "context": {
      "prompt": "A user asks for last month's premium-region total. The supervisor resolves period and product but sends only “what about last month?” to the Genie specialist. What should the tool contract carry?",
      "choices": [
        {
          "label": "Pass the resolved period, product, and region with the question and preserve the returned value and provenance.",
          "verdict": "best",
          "outcome": "The specialist answers the intended business question",
          "explain": "Resolved context prevents a vague query. Preserving values and basis lets the supervisor combine data results without changing the figure.",
          "next": "permissions"
        },
        {
          "label": "Send only the fragment and ask the supervisor to infer the missing filters from manual text.",
          "verdict": "avoid",
          "outcome": "The data specialist receives an underspecified request",
          "explain": "Document wording does not reliably supply table filters such as period or region. Carry structured context explicitly."
        }
      ]
    },
    "permissions": {
      "prompt": "The specialist returns a regional figure using an identity with broader Unity Catalog access than the caller. What should the team change?",
      "choices": [
        {
          "label": "Keep the privileged identity and rely on the supervisor prompt not to mention restricted values.",
          "verdict": "avoid",
          "outcome": "Access control is replaced by a language instruction",
          "explain": "Prompt wording does not enforce Unity Catalog authorization. Restrict access within the specialist path."
        },
        {
          "label": "Make the specialist path respect caller rights and test it with a restricted user.",
          "verdict": "best",
          "outcome": "Delegation preserves the user's data boundary",
          "explain": "A privileged specialist identity can expose restricted aggregates. Delegation design must state and test the permission path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Letting the supervisor invent table figures instead of delegating to the Genie specialist.
- Routing on vague descriptions so data questions land on the document specialist.
- Sending bare questions without resolved context to the data specialist.
- Delegating under a privileged identity that widens the callers table access.
- Merging document and table disagreements with no stated precedence rule.
:::

:::exam-lens Exam focus
- Delegate structured data questions to a Genie specialist through its conversational interface.
- Carry resolved context in the specialist payload and preserve returned values.
- Apply caller permissions through delegation to governed tables.
- Write ownership descriptions and combination rules for mixed questions.
:::

## Summary

- Genie specialists own governed data questions inside a multi-agent system.
- Conversational interfaces are tool contracts between supervisor and specialist.
- Resolved context travels with every delegated question.
- Delegation must preserve caller rights over governed tables.
- Descriptions and combination rules decide routing and disagreement handling.
