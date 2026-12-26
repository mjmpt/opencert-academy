---
id: dbx-l-4.13
exam: dbx-genai
exam_version: "Exam published and guide updated 2026-03-18"
objective_ids: [gai-4.13]
lang: en
title: "Integrating managed, external, and custom MCP servers by application needs"
summary: "MCP integrations are hosting class decisions per capability. Managed servers cover platform native tools with governed access. External servers need connection, credential, and allow list discipline. Custom servers earn their cost only for genuinely internal capabilities. Every integration states identity, tool scope, and failure behaviour."
origin: ai-draft
sources:
  - url: https://docs.databricks.com/aws/en/agents/mcp-tools
    title: "MCP servers for agents (Databricks docs)"
    checked: 2026-12-10
    expect: ["Model Context Protocol", "MCP"]
  - url: https://docs.databricks.com/aws/en/agents/
    title: "Develop agents on Databricks (Databricks docs)"
    checked: 2026-12-10
    expect: ["Agent Bricks", "MLflow Tracing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An agent needs three capabilities: governed Unity Catalog functions, a hosted GitHub service, and a bespoke internal ticketing API that only the team can expose. The team debates building three servers from scratch. The engineer must match each need to a managed, external, or custom MCP arrangement and state the hosting and auth duty each choice creates.
:::

## What you need to know

### MCP standardises how agents reach tools

Model Context Protocol lets an agent discover and call tools through a common server interface, whether those tools query data, search documents, or invoke services. For the application designer the protocol matters less than the hosting and ownership choices behind each server. Managed servers are operated by Databricks for common capabilities. External servers are operated by third parties and connected through governed paths. Custom servers are built and hosted by the team, for example as Databricks Apps exposing internal APIs as tools. Matching need to hosting class is the assessed decision in this objective, and stems name the classes by their ownership clues.

### Managed servers minimise hosting and credential work

Databricks provided MCP servers for capabilities such as Genie Agents, AI Search, Unity Catalog functions, and SQL data access let the agent use governed platform tools without the team hosting anything. Authentication rides platform identity mechanisms, and the tools inherit workspace governance. Choosing managed paths for platform native needs avoids reinventing governed access poorly. Exam stems describing a team planning to host a server for a capability the workspace already provides managed point at this waste. The disciplined answer consumes the managed offering and spends effort on tool selection and descriptions instead.

### External servers bring third party capability with connection duties

External MCP servers, whether provider hosted or registered through Unity Catalog MCP services and connections, extend the agent to outside systems. The team owns connection configuration, credential handling through governed connections, tool allow lists, and monitoring of a dependency it does not operate. Trust decisions belong in the design: which external tools may be called, with what data, under whose identity. Stems mentioning a hosted third party service are describing this class and expect connection and least privilege reasoning. Handing an external server unrestricted caller data because invocation is easy fails the governance test the exam plants inside otherwise convenient designs.

### Custom servers expose internal systems as governed tools

Bespoke internal APIs become MCP tools by hosting a custom server, commonly a Databricks App that wraps the internal service, registers tools with clear descriptions and argument schemas, and enforces authentication per caller. The team owns availability, argument validation, and audit logging for those tools. Custom hosting is justified when the capability is genuinely internal, as the ticketing API in the scenario is. It is unjustified for commodity capabilities available managed or external. State per capability: hosting class, identity path, allowed tools, and failure behaviour when the server is down. That table is the integration design this objective assesses.

## How it works in practice

The example classifies the three scenario capabilities by hosting class. The classification row drives hosting, auth, and ownership duties for each integration.

```python
INTEGRATIONS = [
    {'capability': 'catalog functions', 'class': 'managed'},
    {'capability': 'hosted source service', 'class': 'external'},
    {'capability': 'internal ticketing api', 'class': 'custom app server'},
]
```

Work the classification before discussing code. Catalog functions are platform native, so managed MCP paths provide governed access with the least new hosting. The hosted source service is operated by its provider, so the team registers connections, scopes credentials, and allows only the tools the agent needs. The ticketing API exists nowhere else, so a custom server hosted as an app earns its maintenance cost, with argument validation and per caller auth owned by the team. Each class fails differently when neglected: managed paths drift with platform changes, external paths with provider changes, custom paths with team maintenance gaps. Naming class, identity, tool scope, and failure behaviour per integration is the complete answer pattern for this objective.

Tool descriptions for MCP servers need the same ownership discipline as supervisor subagents. Each exposed tool should state its purpose, acceptable arguments, side effects, and refusal conditions in language the calling agent can route on. Vague tool descriptions cause the same misrouting symptoms as vague subagent descriptions, one layer down. Review tool descriptions whenever the underlying API changes, and test routing with representative agent requests per tool. Exam scenarios describing agents calling the wrong internal tool often trace to description quality rather than model capability. Managed and external tools inherit provider descriptions, so the teams review duty shifts to selecting and scoping rather than rewriting them.

### Comparison

| Hosting class | Operated by | Team owns |
| --- | --- | --- |
| Managed | Databricks, for platform capabilities | Tool selection, descriptions, and call policy |
| External | Third party provider, connected through governed paths | Connections, credentials, tool allow lists, monitoring |
| Custom | The team, commonly a Databricks App | Hosting, argument validation, auth, and audit logs |

Hosting class follows capability ownership. Commodity platform needs should not become custom servers.

A team wants its assistant to consult a governed catalog and a partner scheduling service. Start by writing down the operations actually needed. Reading catalog descriptions and submitting a scheduling change have different consequences. Check whether a supported managed integration already provides the approved catalog lookup. For the partner service, establish who runs the server, which identity reaches it and how failures are reported. Consider custom code only for a documented capability gap with a named maintenance owner. Test the read operation and a refused change separately. The service owner should be able to trace which tool handled each request and confirm that a rejected change left the schedule intact.

:::predict An agent needs Unity Catalog functions, hosted GitHub, and a bespoke internal ticket API. Must the team build all three MCP servers?
No. Use the managed option for supported Unity Catalog functions, an external server for hosted GitHub, and a custom server for the internal API. Verify permissions, ownership, and tool contracts for each.
:::

```oca-lab
{
  "id": "dbx-genai-4-13-mcp-selection",
  "type": "branch",
  "title": "Match MCP server ownership to the capability",
  "start": "catalog",
  "nodes": {
    "catalog": {
      "prompt": "The agent needs governed Unity Catalog functions. The team proposes writing a custom MCP server even though a managed option supports the required capability. What should the platform team evaluate?",
      "choices": [
        {
          "label": "Use the managed MCP option for the supported catalog capability and verify its access contract.",
          "verdict": "best",
          "outcome": "The supported managed integration avoids unnecessary server ownership",
          "explain": "The capability is already available through a managed option. The team should verify permissions and contract rather than recreate it without need.",
          "next": "ticket"
        },
        {
          "label": "Build every server from scratch so all integrations use identical code.",
          "verdict": "avoid",
          "outcome": "The team assumes avoidable implementation and maintenance work",
          "explain": "A single implementation style is not a requirement. Select server type from capability, ownership, and application need."
        }
      ]
    },
    "ticket": {
      "prompt": "The same agent needs a hosted GitHub service and a bespoke internal ticketing API that only the team can expose. Which server choices fit?",
      "choices": [
        {
          "label": "Use the managed Unity Catalog server for both services without checking tool support.",
          "verdict": "avoid",
          "outcome": "The chosen server may not expose either required capability",
          "explain": "Managed server support is capability-specific. Verify the contract and use external or custom servers where the application requires them."
        },
        {
          "label": "Connect the hosted external service through its external MCP server and build a custom server for the internal API.",
          "verdict": "best",
          "outcome": "Each capability has a server with the appropriate owner",
          "explain": "The hosted integration and bespoke internal API have different ownership. Matching server type to capability avoids rebuilding the hosted service and preserves control of the private API."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Building custom servers for capabilities the platform already provides managed.
- Connecting external servers with unrestricted data exposure and no tool allow list.
- Embedding external credentials in agent code instead of governed connections.
- Exposing internal APIs as tools without argument validation or per caller auth.
- Ignoring failure behaviour when a server class is unavailable during agent runs.
:::

:::exam-lens Exam focus
- Classify each needed capability as managed, external, or custom by ownership.
- Consume managed platform tools without unnecessary custom hosting.
- Govern external connections with scoped credentials and tool allow lists.
- Own hosting, validation, auth, and audit logging for custom MCP servers.
:::

## Summary

- MCP integrations are hosting class decisions per capability.
- Managed servers cover platform native tools with governed access.
- External servers need connection, credential, and allow list discipline.
- Custom servers earn their cost only for genuinely internal capabilities.
- Every integration states identity, tool scope, and failure behaviour.
