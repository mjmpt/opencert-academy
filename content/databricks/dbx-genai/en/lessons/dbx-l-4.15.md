---
id: dbx-l-4.15
exam: dbx-genai
exam_version: "exam guide: exam published and guide updated 2026-03-18 (PDF file name says august-2026, to confirm which is current)"
objective_ids: [gai-4.15]
lang: en
title: "Developing an appropriate interactive interface for agent scenarios"
summary: "['Interface choice follows where each audience already works.', 'Databricks Apps host governed interactive surfaces for staff.', 'Chat integrations need identity mapping into workspace rights.', 'Conversational APIs serve programmatic consumers, not human chat users.', 'Surfaces vary per audience while the governed backend stays single.']"
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/
    title: "Develop agents on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Agent Bricks", "MLflow Tracing"]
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

A support agent must reach users where they already work. Executives want answers inside team chat, field staff need a simple web page on managed devices, and developers want a programmatic interface for their own tooling. The team debates building one interface and forcing every audience through it. The engineer must match interface options such as Databricks Apps, chat integrations, and conversational APIs to each usage scenario.

## What you need to know

### Interface choice follows the user surface already in use

Agents deliver value at the surface users inhabit during the task. Team chat suits questions arising inside collaborative work, where threads and mentions are natural. A Databricks App suits a governed web interface on managed devices, with workspace authentication and deployment alongside the agent. A programmatic conversational API suits embedding the agent inside another product or developer tooling. Forcing one surface onto every audience trades adoption for internal tidiness. Exam stems name the audience habitat in a clause each, such as inside team chat or embedded in our own product. Read habitat as the interface requirement and match the option to it.

### Databricks Apps host governed interactive front ends

Databricks Apps provide a hosting path for interactive applications, including agent front ends, running with workspace governance and identity integration. The app can present chat, forms, citations, and structured results while calling the governed agent endpoint behind the scenes. Static pages and ad hoc notebook dashboards lack that deployment and identity story. Stems describing a custom web interface for staff, with sign in and governed data behind it, point at the Apps path. The design states the app entry point, the agent it calls, and the identity users authenticate with. Notebook user interfaces are development surfaces, not production front ends.

### Chat integrations inherit collaboration context and limits

Slack or Teams style integrations meet users in threaded conversations, preserving question context and allowing bot interactions where work happens. The trade offs are platform constraints on formatting, threading, and event handling, plus identity mapping between chat users and workspace permissions. Citation heavy or form heavy interactions may fit poorly in chat surfaces and better in a web app. Design must state how user identity maps through the chat integration into governed resource access, following the endpoint discipline from earlier lessons. Exam stems praising chat reach while ignoring identity mapping are hiding the assessed risk. Name the mapping and its tests.

### APIs serve builders, apps and chat serve users

A conversational API is the right interface when the consumer is another program, such as a custom product frontend or an orchestrating agent from domain three. Human audiences usually need a rendered surface with history, citations, and error handling, which Apps or chat integrations provide. Choosing an API for executive chat users forces them to build their own client, while choosing a chat bot for a developer integration embeds a human surface inside automation. Match interface class to consumer class. Stems mixing audiences are asking for a per audience interface plan under one governed agent backend, not one surface stretched across incompatible jobs.

## How it works in practice

The example records audience, habitat, and chosen interface as a planning table. The backend agent stays common, so governance and evaluation remain single sourced while surfaces vary.

```python
INTERFACES = [
    {'audience': 'executives in team chat', 'surface': 'chat integration'},
    {'audience': 'field staff on managed devices', 'surface': 'databricks app'},
    {'audience': 'internal product developers', 'surface': 'conversational api'},
]
```

Notice what does not vary in the plan. Every surface calls the same governed agent backend, so prompts, retrieval rights, guardrails, and evaluation stay centralised. What varies is rendering, identity entry, and interaction shape per habitat. A chat surface must map chat identity to workspace rights. An app surface authenticates staff directly. An API surface authenticates calling services and expects programmatic handling of citations and refusals. Exam questions probe exactly these mapping clauses. When a stem describes one forced interface for mixed audiences, the correct response splits surfaces by habitat while keeping one governed backend. That split is the assessed design move in this final deployment objective. Test components in isolation before you test the assembled application. Call the retriever with a fixed query and inspect the passages. Call the model endpoint with a fixed prompt and inspect the raw response. Then run the chain. This order turns a vague complaint about answer quality into a located fault in one layer, and it is the order the exam expects when a stem describes a correct retrieval result followed by a malformed final answer. Deployment reviews should rehearse the boring operations before the exciting launch. Test rollback of the model version, the prompt alias, and the index binding separately, and then test rolling back the coherent set together. Confirm that logs from the previous version remain queryable after rollback, because incident analysis needs both sides of the boundary. Verify that permissions still deny restricted users on the rolled back path, since emergency access grants made during launch have a habit of becoming permanent. A team that has rehearsed these motions restores service in minutes. A team rehearsing them for the first time during an executive visible incident will learn them at full price. Interface launches need per surface acceptance tests mirroring the backend gates. Chat surfaces must prove identity mapping with restricted users, app surfaces must prove sign in and citation rendering, and API surfaces must prove refusal and error contracts for programmatic callers. Backend evaluation passing says nothing about surface specific failures such as thread context loss or mobile rendering breakage. Keep surface tests in the pipeline from domain four, owned beside the backend tests. Exam scenarios sometimes shift blame to the agent for failures that live in a surface mapping. Per surface acceptance evidence separates backend behaviour from presentation faults cleanly during triage and review.

### Comparison

| Audience habitat | Interface class | Design duty owned there |
| --- | --- | --- |
| Team chat collaboration | Chat integration bot | Identity mapping and thread context handling |
| Managed device web use | Databricks App | Workspace sign in and governed front end hosting |
| Another program calling | Conversational API | Service authentication and programmatic contracts |
| Notebook exploration | Notebook interface | Development only, never the production surface |

One governed backend can serve several surfaces. Audiences should not be forced through one habitat.

## Common pitfalls

- Forcing every audience through a single interface that fits only one habitat.
- Shipping a notebook interface as the production user experience.
- Adding a chat bot with no identity mapping into governed resource access.
- Offering raw APIs to executives who need a rendered collaborative surface.
- Duplicating agent backends per interface instead of governing one backend.

## Exam focus

- Match interface class to audience habitat and consumer type.
- Host staff web surfaces as governed Databricks Apps where sign in is required.
- Design chat integrations with identity mapping and thread context rules.
- Keep one governed agent backend behind every surface.

## Summary

- Interface choice follows where each audience already works.
- Databricks Apps host governed interactive surfaces for staff.
- Chat integrations need identity mapping into workspace rights.
- Conversational APIs serve programmatic consumers, not human chat users.
- Surfaces vary per audience while the governed backend stays single.
