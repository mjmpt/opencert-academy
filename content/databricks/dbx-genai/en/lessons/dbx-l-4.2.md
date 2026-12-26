---
id: dbx-l-4.2
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.2]
lang: en
title: "Controlling access to resources from model serving endpoints"
summary: "Endpoint query permission controls who may invoke the application. Downstream resources enforce their own privileges per identity. A single powerful tunnel identity leaks restricted evidence. Credentials belong in secret handling, never in code literals. Denial tests with restricted callers prove the design."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/machine-learning/model-serving/
    title: "Model Serving (Databricks docs)"
    checked: 2026-12-10
    expect: ["Model Serving"]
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
A served RAG application retrieves manual passages, calls Unity Catalog functions, and reads prompts from a governed location. Early deployment lets every caller use the endpoint identity directly, so a user who cannot open a restricted manual still receives its passages through the chain. The engineer must control endpoint access and downstream resource access separately, with caller rights preserved end to end.
:::

## What you need to know

### Endpoint permission is the first gate

Model Serving endpoints carry permissions that decide who may query the endpoint and who may manage it. Granting query permission is the deliberate act that lets a person or a service principal invoke the application. Manage level rights belong to a small operator set, because managing an endpoint can reroute or replace what callers receive. The gateway guidance makes the same point for guardrailed endpoints: restrict creation and manage rights, and grant other users only query permission on approved endpoints. Exam stems describing anyone in the workspace calling a sensitive endpoint are describing a missing first gate, and the fix starts with endpoint query permissions.

### Downstream access needs its own identity decision

Inside the chain, retrieval reads tables and indexes, tool calls execute governed functions, and prompt loading reads governed artefacts. Each downstream resource enforces its own privileges, so the design must state whose rights the chain runs under for each call. Running everything under a powerful endpoint identity collapses those checks into one permissive tunnel and creates the leakage in the scenario. Running under caller identity, or under a narrowly scoped service principal per resource, preserves the source permissions. The assessed habit is to name the identity per downstream call and test with a restricted caller. Prompt instructions about confidentiality cannot substitute for missing privileges.

### Secrets and credentials stay out of application code

Artefacts that call external models or third party APIs need credentials. Those values belong in governed secret handling and platform integrations, referenced by the serving configuration, never as literals in notebook code or model artefacts that travel between environments. A leaked literal in a registered model is copied with every version. The design states where each credential lives, which identity may read it, and how it rotates. Stems showing a key pasted into a chain cell are testing this discipline beside endpoint permissions. Correct options reference secret storage and scoped identities instead of embedding values in code.

### Access control is tested with negative cases

Permission design is proven by denial cases: a restricted user query that must refuse restricted passages, a caller without query permission that must fail at the endpoint, and a tool call outside the callers rights that must be blocked. Positive tests alone prove only that the happy path works for the developer who holds every privilege. Keep negative cases in the evaluation set with the same permanence as quality cases. In the exam, options that grant broad manage or query rights for convenience, or that share one powerful identity everywhere, fail the negative case reasoning. Least privilege per endpoint and per resource is the expected posture.

## How it works in practice

The example lists the access decisions a serving design must state per resource. The list is a review artefact: every row needs an identity and a denial test.

```python
ACCESS_PLAN = [
    {'resource': 'serving endpoint', 'identity': 'approved callers', 'right': 'query only'},
    {'resource': 'manual index', 'identity': 'caller rights', 'right': 'read permitted passages'},
    {'resource': 'catalog functions', 'identity': 'caller rights', 'right': 'execute permitted functions'},
    {'resource': 'external api key', 'identity': 'secret store', 'right': 'referenced, never literal'},
]
```

Read the plan against the leakage scenario. The endpoint row alone would not have fixed anything, because approved callers still carried a tunnel identity into retrieval. The index and function rows preserve caller rights downstream, which is where the restricted manual leaked. The secret row prevents a different incident class entirely. In a design review, walk each row with a restricted test user and record the denial you observed. Exam questions compress this walk into one clause, such as a user seeing passages they cannot open directly. That clause means downstream identity is wrong, and the fix is per resource caller rights plus endpoint query discipline.

Permission reviews should include the break glass path explicitly. Emergency operator access to endpoints and resources is sometimes necessary during incidents, so the design states who may grant temporary rights, for how long, and how the temporary grant is logged and revoked. Unstated emergency paths become permanent broad grants made under stress and forgotten during recovery. Pair the temporary grant with expiry and an audit entry, then test that the expired grant really stops working. Exam scenarios occasionally hide excessive standing privileges behind incident urgency. The disciplined answer allows time boxed temporary grants with logging, while keeping standing rights narrow for endpoints, indexes, functions, and secret references under normal operation.

### Comparison

| Resource | Identity choice | Denial test that proves it |
| --- | --- | --- |
| Serving endpoint | Approved callers hold query only | Unauthorised caller fails at the endpoint |
| Vector index and tables | Chain acts with caller rights | Restricted user receives no restricted passages |
| Governed functions | Caller execute rights checked per call | Tool outside caller rights is blocked |
| External credentials | Secret store reference | No literal key in code or artefacts |

Endpoint permission without downstream identity discipline leaves a privileged tunnel through the chain.

A notebook can read a reference table, but the deployed endpoint receives a permission error. Identify the principal used for the failed request and the exact resource named in the error. Compare the required operation with the effective grants for that principal. Test an authorized lookup and a separate restricted resource after the approved change. A successful request under the notebook author’s identity would leave the original question unanswered.

:::predict A caller who cannot open a restricted manual receives its passage because the chain retrieves under a powerful endpoint identity. Which access boundary must change?
Grant query access only to approved endpoint callers and make downstream retrieval and function calls respect caller rights, or a narrowly scoped service identity. Test with a restricted caller and verify denied resources remain inaccessible.
:::

```oca-lab
{
  "id": "dbx-genai-4-2-resource-access",
  "type": "branch",
  "title": "Preserve endpoint and downstream access boundaries",
  "start": "endpoint",
  "nodes": {
    "endpoint": {
      "prompt": "A RAG endpoint serves restricted manual content. Any workspace user can query it, and many users have manage rights. What permission change should be made first?",
      "choices": [
        {
          "label": "Keep broad access and add a prompt instruction not to reveal restricted passages.",
          "verdict": "avoid",
          "outcome": "The endpoint still has no enforced caller boundary",
          "explain": "Prompt instructions do not replace endpoint permissions or downstream resource authorization."
        },
        {
          "label": "Restrict endpoint management to a small operator set and grant query only to approved callers.",
          "verdict": "best",
          "outcome": "Endpoint invocation and management are separately scoped",
          "explain": "Query permission allows use; manage permission can replace or reroute the application. The two rights should not be broadly shared.",
          "next": "downstream"
        }
      ]
    },
    "downstream": {
      "prompt": "After endpoint access is narrowed, a restricted user still receives a passage they cannot open directly because retrieval runs under a powerful endpoint identity. What should change?",
      "choices": [
        {
          "label": "Keep the powerful identity and hide the passage in the final response template.",
          "verdict": "avoid",
          "outcome": "Restricted data remains available inside the chain",
          "explain": "Hiding a value after retrieval does not prevent unauthorized access or prevent another stage from using it."
        },
        {
          "label": "Make retrieval and function calls respect caller rights, or use a narrowly scoped approved identity, then test a restricted caller.",
          "verdict": "best",
          "outcome": "Downstream reads preserve the intended data boundary",
          "explain": "Endpoint query access is only the first gate. The index and governed functions have independent permissions that the chain must respect."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Granting query or manage rights broadly because the workspace is internal.
- Running retrieval and tools under one powerful endpoint identity for convenience.
- Embedding API keys as literals in notebooks or registered artefacts.
- Testing only with an administrator account that holds every privilege.
- Assuming prompt instructions can enforce permissions that privileges should enforce.
:::

:::exam-lens Exam focus
- Gate endpoint invocation with query permissions and restrict manage rights.
- Preserve caller rights into indexes, tables, functions, and prompts downstream.
- Reference secrets from governed storage instead of embedding literal credentials.
- Prove access design with restricted user denial cases.
:::

## Summary

- Endpoint query permission controls who may invoke the application.
- Downstream resources enforce their own privileges per identity.
- A single powerful tunnel identity leaks restricted evidence.
- Credentials belong in secret handling, never in code literals.
- Denial tests with restricted callers prove the design.
