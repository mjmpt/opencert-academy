---
id: aip-l-2.1b
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.1]
lang: en
title: "Tool use, multi-agent collaboration, and Amazon Bedrock AgentCore"
summary: "Designing agentic workflows on AWS with Converse API tool calling, supervisor and collaborator agents, cross-session memory, and Amazon Bedrock AgentCore."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use.html
    title: "Use a tool to complete an Amazon Bedrock model response"
    checked: 2026-12-06
    expect: ["Client-side tool use", "Server-side tool use"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/tool-use-client-side.html
    title: "Client-side tool use"
    checked: 2026-12-06
    expect: ["accept a toolConfig field", "corresponding toolResult block"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
    title: "Use multi-agent collaboration with Amazon Bedrock Agents"
    checked: 2026-12-06
    expect: ["hierarchical collaboration model", "collaborator agent"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-memory.html
    title: "Retain conversational context across multiple sessions using memory"
    checked: 2026-12-06
    expect: ["unique memory identifier", "Memory summarization"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
    title: "What is Amazon Bedrock AgentCore?"
    checked: 2026-12-06
    expect: ["AgentCore Runtime", "isolated microVM"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
    title: "Amazon Bedrock AgentCore Gateway: A secure AI gateway for agents, tools, and models"
    checked: 2026-12-06
    expect: ["Semantic Tool Selection", "Secure Credential Exchange"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A platform team is building an internal assistant that checks IT service tickets, queries human resources policies, and triggers approval workflows. Their first prototype stuffed dozens of API schemas into a single system prompt and passed user credentials straight into application code. Employees complained when the assistant forgot context from yesterday's conversation, picked the wrong tool from a crowded list, or timed out while waiting on sequential backend calls. Before shipping to production, the lead architect must decide when to implement direct Converse API tool calling, when to split responsibilities across supervisor and collaborator agents with persistent memory, and when to adopt Amazon Bedrock AgentCore with Model Context Protocol (MCP) tools through AgentCore Gateway.
:::

## What you need to know

### Tool use modes and the Converse API loop

In Amazon Bedrock, a foundation model never calls an external system on its own. When you send a user message, you include definitions for tools that could help answer the request. The model decides whether a tool is needed and returns a structured request rather than executing the action itself. Amazon Bedrock supports three tool use modes depending on the API and model family:

- **Client-side tool use.** Available with the Responses, Chat Completions, Converse, and InvokeModel APIs. Your application code executes the tool locally or calls an external API, database, or AWS Lambda function, then returns the result to the model for the final answer.
- **Server-side tool use.** Currently available on the Responses API (and documented on the `bedrock-mantle` endpoint for server-side and pre-configured tools). You register an AWS Lambda function or AgentCore Gateway, and Amazon Bedrock invokes the tool on the model's behalf without custom orchestration loops in your application.
- **Anthropic Claude tool use.** Uses Anthropic-defined tool types (`computer_*`, `bash_*`, `text_editor_*`, and `memory_*`) in the Anthropic Messages API format on `bedrock-runtime` or `bedrock-mantle` for computer use, code execution, file editing, persistent memory, or fine-grained tool streaming.

Note that structured outputs can be combined with tool use when you need validated JSON results.

With the `Converse` API, you pass tool schemas inside `toolConfig` using a list of `toolSpec` definitions, each containing `name`, `description`, and `inputSchema` (with a `json` schema object). An optional `toolChoice` field controls whether the model must select a tool: `auto` (default, supported by all tool-capable models), `any` (forces at least one tool call), or `tool` (forces a specific named tool). Not every model supports `any` or `tool`, and sending an unsupported `toolChoice` setting fails with a `ValidationException` rather than falling back to `auto`.

Streaming support and tool use support are also independent. While most tool-capable models accept `toolConfig` on `ConverseStream`, several models accept tools only on the non-streaming `Converse` operation and reject streaming requests containing `toolConfig`. Documented examples include Llama 3.1 (8B, 70B), Llama 3.3 70B, Llama 4 Scout and Maverick 17B Instruct, Mistral Large 1 and 2, Pixtral Large, and Writer Palmyra X4 and X5.

When the model requests a tool, `stopReason` equals `tool_use` and `output.message.content` contains one or more `toolUse` blocks with `name`, `toolUseId`, and `input`. Your application runs the tool and sends a `user` role message containing a `toolResult` block with the matching `toolUseId`, `content` (as `json` or `text`), and an optional `"status": "error"` field if execution failed. Check how `toolUseId` is generated for compliance: Amazon Bedrock generates `tooluse_` followed by 22 characters (randomly for `toolConfig` tools and deterministically for server-side and MCP tools), whereas some model providers pass through their own identifier without the `tooluse_` prefix, which may contain text derived from your request such as the tool name.

### Multi-agent collaboration in Amazon Bedrock Agents

First note service availability from the AWS documentation: new sign-ups are closed for Amazon Bedrock Agents (now named Amazon Bedrock Agents Classic), though existing users can continue running it. For new code-defined agents built with frameworks such as the Strands Agents SDK, AWS recommends Amazon Bedrock AgentCore.

When maintaining or designing with Amazon Bedrock Agents multi-agent collaboration, you organize specialized agents into a **hierarchical collaboration model**. You designate one agent as the **supervisor agent** and associate one or more **collaborator agents** with it. Before enabling multi-agent collaboration and attaching collaborators, you must first save the supervisor agent.

Each agent on the team retains full Amazon Bedrock Agents features, including its own tools, action groups, knowledge bases, and guardrails (covered individually in lesson `aip-l-2.1`). When invoked synchronously, the supervisor reads natural-language instructions describing each team member's role, plans across the team, dispatches sub-tasks to collaborator agents in parallel when appropriate, and routes follow-up requests to the right specialist. Clear, non-overlapping responsibility boundaries in the natural-language instructions are critical so the supervisor does not send a request to the wrong collaborator.

### Cross-session agent memory

By default, an Amazon Bedrock Agent retains conversational context only within a single `sessionId`. Enabling memory lets the agent retain context across multiple sessions and recall past actions and behaviors for a configurable retention window of 1 to 365 days.

A session binds to a **unique memory identifier** (`memoryId`) when either of two events occurs: you invoke the agent with the active `sessionId` and `endSession` set to `true`, or the configured `idleSessionTimeout` expires. In multi-user applications, pass a consistent `memoryId` for each user so the agent stores and loads that user's prior session summaries on subsequent interactions.

After a session closes, **memory summarization** runs asynchronously by invoking a foundation model with guidelines to condense the conversation. You can override the default prompt template or supply a custom parser, and enable log delivery to inspect any asynchronous summarization failures caused by custom templates or parsers. You can view stored session summaries or clear all sessions from memory at any time.

### Amazon Bedrock AgentCore runtime and modular services

**Amazon Bedrock AgentCore** is a fully managed, serverless agentic platform with consumption-based pricing and no upfront commitments or minimum fees. Unlike managed console agents tied to one orchestration pattern, AgentCore works with any open-source framework (including Strands Agents, LangGraph, CrewAI, LlamaIndex, Google ADK, and OpenAI Agents SDK) and any foundation model inside or outside Amazon Bedrock (including Amazon Nova, Anthropic Claude, Meta Llama, Mistral, OpenAI, and Google Gemini).

AgentCore provides modular services you can adopt independently or together:

- **AgentCore Runtime.** A serverless runtime built specifically for dynamic agents and tools, offering fast cold starts for real-time interactions, extended execution for asynchronous agents, true session isolation, built-in identity, and support for MCP and Agent-to-Agent (A2A) protocols.
- **AgentCore Harness.** A managed agent loop invoked in a single API call with an inline model, system prompt, and tools. Each session runs in an **isolated microVM** with filesystem and shell access, or in a custom container image.
- **AgentCore Memory.** Supports both short-term multi-turn context and long-term cross-session memory that can be shared across agents and frameworks such as LangGraph, LangChain, Strands, and LlamaIndex.
- **AgentCore Identity.** Integrates with existing identity providers such as Amazon Cognito, Okta, Microsoft Azure Entra ID, and Auth0 without forcing user migration.
- **AgentCore Code Interpreter and Browser.** Provide an isolated Python, JavaScript, or TypeScript execution sandbox and a managed cloud browser for frameworks like Playwright and BrowserUse.
- **AgentCore Policy, Registry, Evaluations, Optimization, and Observability.** Policy intercepts Gateway tool calls using natural language or the Cedar-compatible Dogwood language; Registry catalogs approved agents, skills, and MCP servers with hybrid search; Evaluations scores traces and spans; Optimization recommends prompt and tool-description improvements validated with Gateway A/B traffic splitting; and Observability emits OpenTelemetry data to CloudWatch (covered in lesson `aip-l-4.3b`).

### Amazon Bedrock AgentCore Gateway and MCP tools

**Amazon Bedrock AgentCore Gateway** acts as a single, secure AI gateway for agentic traffic, connecting agents to tools, other agents (including A2A HTTP passthrough targets), and multiple LLM providers behind one unified endpoint. It converts OpenAPI specifications, Smithy models, and AWS Lambda functions into Model Context Protocol (MCP) tools, connects to existing MCP servers, and supplies 1-click integrations for tools such as Salesforce, Slack, Jira, Asana, and Zendesk.

Two Gateway capabilities matter directly for enterprise scale and security. First, **Semantic Tool Selection** lets agents search across thousands of registered tools using task context, injecting only relevant tool definitions into the prompt to lower token count and latency. Second, **Security Guard** and **Secure Credential Exchange** handle both inbound OAuth authorization (verifying the agent or caller) and outbound authentication (token refresh and credential injection for downstream third-party APIs) so sensitive credentials never sit inside model prompts.

## How it works in practice

For direct application control with a Bedrock model, the following Python `boto3` example implements the client-side Converse API tool loop. It defines a tool in `toolConfig`, handles `stopReason == "tool_use"`, returns structured JSON or an error status in the `toolResult` block with the matching `toolUseId`, and handles unsupported `toolChoice` errors cleanly.

```python
import json
import boto3
from botocore.exceptions import ClientError

MODEL_ID = "MODEL_ID"


def lookup_ticket(ticket_id: str) -> dict:
    tickets = {
        "INC-1042": {"status": "Open", "owner": "NetworkOps"},
        "INC-1088": {"status": "Resolved", "owner": "IAMTeam"},
    }
    if ticket_id not in tickets:
        raise KeyError(f"Ticket {ticket_id} not found")
    return tickets[ticket_id]


def run_tool_conversation(user_prompt: str) -> str:
    client = boto3.client("bedrock-runtime", region_name="us-east-1")
    tool_config = {
        "tools": [
            {
                "toolSpec": {
                    "name": "lookup_ticket",
                    "description": "Look up IT incident status by ticket ID.",
                    "inputSchema": {
                        "json": {
                            "type": "object",
                            "properties": {
                                "ticket_id": {
                                    "type": "string",
                                    "description": "Ticket identifier such as INC-1042",
                                }
                            },
                            "required": ["ticket_id"],
                        }
                    },
                }
            }
        ],
        "toolChoice": {"auto": {}},
    }

    messages = [{"role": "user", "content": [{"text": user_prompt}]}]
    response = client.converse(
        modelId=MODEL_ID,
        messages=messages,
        toolConfig=tool_config,
    )
    output_message = response["output"]["message"]
    messages.append(output_message)

    if response["stopReason"] == "tool_use":
        tool_results = []
        for block in output_message["content"]:
            if "toolUse" in block:
                tool = block["toolUse"]
                try:
                    data = lookup_ticket(tool["input"]["ticket_id"])
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"json": data}],
                    }
                except KeyError as err:
                    result_payload = {
                        "toolUseId": tool["toolUseId"],
                        "content": [{"text": str(err)}],
                        "status": "error",
                    }
                tool_results.append({"toolResult": result_payload})

        messages.append({"role": "user", "content": tool_results})
        final_response = client.converse(
            modelId=MODEL_ID,
            messages=messages,
            toolConfig=tool_config,
        )
        return json.dumps(final_response["output"]["message"]["content"])

    return json.dumps(output_message["content"])


if __name__ == "__main__":
    try:
        print(run_tool_conversation("What is the status of ticket INC-1042?"))
    except ClientError as exc:
        print(f"Bedrock API error: {exc.response['Error']['Message']}")
```

For the scenario's enterprise assistant, the team maps each requirement to the right layer:

1. **Standardize tool interfaces.** Expose legacy REST APIs and Lambda functions as MCP tools through AgentCore Gateway instead of stuffing raw OpenAPI documents into every prompt, and enable Semantic Tool Selection so only relevant tools load per task.
2. **Isolate credentials and enforce policy.** Use AgentCore Identity with Cognito or Okta for inbound auth, Secure Credential Exchange for downstream ERP tokens, and Dogwood policy rules on the Gateway to block unauthorized actions before execution.
3. **Host custom agent logic.** Deploy open-source Strands Agents or LangGraph workflows on AgentCore Runtime for isolated sessions and long-running tasks, or use AgentCore Harness when a single-call isolated microVM loop fits best.
4. **Maintain user continuity.** Bind cross-session memory by `memoryId` so returning employees do not repeat earlier preferences or troubleshooting history.

### Agent and tool patterns compared

| Approach | Who runs tools | Best workload fit | Key operational trade-off |
|---|---|---|---|
| Converse client-side tool use | Your application code | Simple app loops with full local control | Requires you to host execution and retry loops |
| Responses API server-side tool use | Amazon Bedrock | Centralized Lambda or Gateway calls without orchestration code | Supported on Responses API and `bedrock-mantle` |
| Agents Classic multi-agent | Bedrock action groups and Lambda | Existing Agents Classic users splitting domain roles | Closed to new sign-ups; depends on clear instructions |
| AgentCore Runtime and Gateway | Managed runtime and MCP targets | Open-source frameworks, thousands of tools, enterprise auth | Modular platform with more architectural components |

:::predict Ticket INC-2041 needs a policy lookup, while a second request asks for a service change that requires approval. The assistant has one broad tool list and its memory is shared by session ID. Which design change addresses both failures?
Use separate, clearly described collaborator roles for policy and change review, and bind memory to a stable per-user memoryId. The supervisor can route each request to the relevant specialist, while the stable identifier lets a returning employee retrieve their own cross-session summaries. Keep the actual service change behind an approval workflow and return tool results with their matching toolUseId.
:::

:::warning Common pitfalls
- **Assuming `toolChoice` falls back to `auto`.** Models that reject `any` or `tool` raise a `ValidationException` instead of downgrading to `auto`.
- **Sending `toolConfig` to `ConverseStream` on non-streaming-tool models.** Several models support tools only on `Converse` and fail on `ConverseStream` with an unsupported-streaming error.
- **Overlapping collaborator descriptions in multi-agent setups.** Ambiguous instructions cause the supervisor agent to misroute requests or trigger redundant collaborator calls.
- **Forgetting `memoryId` in multi-user agents.** Without a consistent per-user `memoryId`, memory contexts fail to load across sessions, or one user's session summaries bleed into another context.
- **Assuming `toolUseId` is always Bedrock-generated.** Some model providers pass through raw IDs without the `tooluse_` prefix that can contain tool names or request text, creating compliance risks if unredacted.
- **Putting third-party API secrets in prompts or agent code.** Use AgentCore Gateway Secure Credential Exchange and AgentCore Identity instead of passing tokens through model context.
:::

:::exam-lens Exam focus
- Know the three tool use modes (client-side, server-side via Responses API, and Anthropic Claude tools) and the exact Converse `toolConfig`, `toolUse`, `toolResult`, and `toolUseId` flow.
- Know how hierarchical multi-agent collaboration routes tasks from a saved supervisor agent to specialist collaborator agents, and that Amazon Bedrock Agents Classic is closed to new sign-ups.
- Understand agent memory triggers (`endSession` set to `true` or `idleSessionTimeout`), `memoryId` per user, 1 to 365 day retention, and asynchronous memory summarization.
- Know the modular services of Amazon Bedrock AgentCore, especially Runtime (serverless, isolated sessions, MCP/A2A), Harness (isolated microVM), Identity, Policy (Dogwood/Cedar), and Gateway (turning OpenAPI, Smithy, and Lambda into MCP tools with Semantic Tool Selection and Secure Credential Exchange).
:::

## Summary

- Models never execute tools directly; Bedrock returns a tool request (`stopReason` of `tool_use`), and either your app or Bedrock (in server-side Responses mode) executes it.
- In `Converse`, match every `toolResult` to its `toolUseId`, handle `ValidationException` for unsupported `toolChoice` values, and avoid `ConverseStream` with `toolConfig` on unsupported models.
- Multi-agent collaboration pairs a saved supervisor agent with domain collaborator agents, while cross-session memory stores asynchronous summaries up to 365 days by `memoryId`.
- Amazon Bedrock AgentCore runs framework-agnostic agents in serverless isolated sessions (`Runtime` and `Harness`) with OpenTelemetry observability and Cedar-compatible `Policy`.
- AgentCore Gateway exposes Lambda functions, OpenAPI/Smithy APIs, and SaaS integrations as MCP tools with Semantic Tool Selection and inbound/outbound OAuth credential handling.
