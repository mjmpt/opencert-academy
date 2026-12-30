---
id: mla2-l-3.2c
exam: mla-c02
exam_version: "MLA-C02 exam guide (in use beginning 2026-09-29; ME1-C02 beta live)"
objective_ids: [mlac02-3.2]
lang: en
title: "Deploying agentic AI workflows, state management, and multi-agent collaboration"
summary: "Design AWS agentic AI workflows using Amazon Bedrock AgentCore, Strands Agents SDK, and Bedrock Agents, configure action groups and state memory, and orchestrate multi-agent collaboration."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
    title: "Automate tasks in your application using AI agents (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["automate tasks in your application using ai agents"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
    title: "Use multi-agent collaboration with Amazon Bedrock Agents (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["multi-agent collaboration"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-memory.html
    title: "Retain conversational context across multiple sessions using memory (Amazon Bedrock)"
    checked: 2026-12-30
    expect: ["retain conversational context across multiple sessions using memory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Multi-step customer refund agent losing session context and stalling on tools
A travel booking platform deployed a customer support assistant to verify reservation status, calculate refund eligibility against policy PDFs, and issue refunds through an internal billing API. During testing, a single monolithic agent prompt with 18 OpenAPI tool definitions frequently picked wrong API parameters, lost user booking context after session timeouts, and hung waiting for manual finance approvals on high-value refunds.
:::

## Agentic workflow architectures on AWS

An AI **agent** goes beyond single-turn text generation by executing a reasoning loop (often ReAct style: thought, action, observation) that decides which knowledge bases to query and which external APIs or tools to invoke until a goal completes. On AWS, MLA-C02 covers both managed agent orchestration and modern code-defined agent runtimes:

1. **Amazon Bedrock AgentCore and Strands Agents SDK**: For new production agentic systems, AWS provides **Amazon Bedrock AgentCore** (runtime, gateway, memory, identity, and observability) paired with code-defined agents built in frameworks such as the **Strands Agents SDK**, LangGraph, or CrewAI. AgentCore Runtime hosts long-running or stateful agent loops in isolated microVMs without forcing developers into rigid prompt templates, while AgentCore Gateway turns REST APIs, Lambda functions, and MCP (Model Context Protocol) servers into standardized agent tools.
2. **Amazon Bedrock Agents (Agents Classic)**: Note that AWS has placed Amazon Bedrock Agents Classic into maintenance mode for existing users while directing new builds toward AgentCore and Strands Agents SDK. However, understanding Bedrock Agents concepts (**action groups**, **knowledge base associations**, **orchestration prompts**, **return of control**, and **multi-agent collaboration**) remains central for operating existing deployments and understanding AWS agent patterns.

| Component | Role in agentic architecture | Implementation mechanism |
|---|---|---|
| **Tool / Action Group** | Lets the FM execute external APIs or code | OpenAPI 3.0 schema + AWS Lambda, or AgentCore Gateway / MCP tool |
| **Knowledge Base** | Grounds agent reasoning in private enterprise data | Attached Bedrock Knowledge Base queried during orchestration |
| **Session & Memory** | Persists short-term turns and cross-session preferences | `sessionAttributes` + `promptSessionAttributes`, Bedrock Memory, or AgentCore Memory |
| **Return of Control (ROC)** | Pauses execution so client app approves or runs local action | Agent returns tool parameters to caller instead of invoking Lambda directly |
| **Multi-agent supervisor** | Breaks complex goals across domain specialist sub-agents | Supervisor agent delegates to collaborator agents via routing or full planning |

:::exam-lens Understand Return of Control for human-in-the-loop approvals
When an agent must obtain explicit user confirmation before executing an irreversible mutation (such as issuing a refund above a threshold or deleting a cloud resource), configure **Return of Control** on the action group (or an approval interrupt in your agent graph). Instead of executing the backend Lambda immediately, the agent returns the proposed `invocationInputs` to the client application, waits for confirmation, and resumes only when the client sends `returnControlInvocationResults` back with the same `sessionId`.
:::

## Managing agent state and memory across turns and sessions

Agentic systems fail quickly when state management mixes ephemeral per-turn facts with durable user preferences or multi-step workflow checkpoints:

- **Short-term session state (`sessionId`, `sessionAttributes`, `promptSessionAttributes`)**: Maintains turn history and structured variables within a single active conversation. `sessionAttributes` pass securely to action group Lambda functions without exposing sensitive identifiers (like an internal `customer_tier` or `auth_token`) directly in the FM prompt, whereas `promptSessionAttributes` inject context into the model's prompt template.
- **Long-term memory across sessions**: When a user returns days later with a new `sessionId`, **Agent Memory** (configured with a `memoryId` and `sessionSummary` storage, or **AgentCore Memory** episodic/semantic stores) summarizes completed sessions and retrieves relevant facts automatically so the user does not repeat booking IDs or preferences.
- **External durable workflow state**: For multi-hour business processes (waiting 48 hours for manager sign-off or asynchronous batch jobs), persist workflow state in **Amazon DynamoDB** or **AWS Step Functions** outside the LLM context window, rehydrating only the required summary state when the workflow resumes.

:::warning Avoid stuffing entire API payloads into conversation history
If an action group Lambda queries a booking service that returns 40 KB of raw JSON trace logs, returning that entire blob to the agent fills the FM context window, increases token cost, and degrades tool selection accuracy. Filter and summarize tool responses inside the Lambda or gateway adapter before returning observations to the agent.
:::

## Designing multi-agent collaboration and protocols

Packing 18 unrelated APIs and policy rulebooks into one agent prompt bloats system instructions and causes tool-confusion errors. **Multi-agent collaboration** splits responsibilities across a **supervisor agent** and focused **collaborator agents** (each holding only 2 to 5 domain tools and its own specialized knowledge base):

- **Supervisor mode**: The supervisor creates a multi-step plan, delegates sub-tasks to specialist collaborators (for example, a *Policy Checker* agent and a *Refund Execution* agent), synthesizes their intermediate outputs, and replies to the user.
- **Supervisor with routing**: For simpler requests that map cleanly to a single specialist, the supervisor routes the request directly to the appropriate collaborator to cut latency and intermediate orchestration tokens, falling back to full supervisory planning only when cross-domain coordination is needed.

When building multi-agent ecosystems across heterogeneous frameworks, standardized **agent communication protocols** keep integrations modular:

- **Model Context Protocol (MCP)**: Standardizes how an agent discovers and calls external tools, APIs, and data sources over structured tool schemas (supported natively through Amazon Bedrock AgentCore Gateway). Because MCP decouples tool contracts from model prompts, platform teams can add or update internal ticket, CRM, and billing APIs once behind a gateway and expose them safely across multiple agents without rewriting per-agent orchestration code.
- **Agent-to-Agent (A2A) collaboration**: Enables independent agents built on different runtimes to advertise capabilities via agent cards and exchange task requests cleanly over authenticated HTTP/JSON interfaces.

When designing multi-agent topologies, prevent cascading latency and circular delegations. Define clear ownership boundaries so no two collaborator agents advertise overlapping responsibilities, set explicit recursion or turn ceilings on supervisor planning loops, and cache static Knowledge Base lookups or reference policies across turns rather than querying identical documents repeatedly within one workflow.

```oca-lab
{
  "id": "mla2-l-3-2c-agent-architecture",
  "type": "branch",
  "title": "Fix a failing travel refund agent workflow",
  "prompt": "Diagnose tool confusion, session amnesia, and unsafe refund execution in the travel booking assistant.",
  "trademark": "Browser simulation based on AWS documentation. Amazon Web Services, Amazon Bedrock, and AWS are trademarks of Amazon Web Services, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "tool_confusion",
  "nodes": {
    "tool_confusion": {
      "prompt": "Problem 1: One agent holds 18 OpenAPI actions across flights, hotels, loyalty points, and billing, and regularly sends invalid fields. What architectural fix reduces tool selection errors?",
      "choices": [
        {
          "label": "Split into domain specialist collaborator agents behind a supervisor agent (or modular Strands sub-agents)",
          "next": "state_loss",
          "verdict": "best",
          "outcome": "Focused tool scopes per specialist",
          "explain": "Giving each collaborator agent 3 to 5 domain-specific tools and concise descriptions sharply reduces schema confusion and prompt bloat."
        },
        {
          "label": "Raise the foundation model max_tokens parameter to 8192",
          "verdict": "avoid",
          "outcome": "Does not fix tool confusion",
          "explain": "Output length caps do not resolve overloaded system prompts or overlapping tool schemas."
        }
      ]
    },
    "state_loss": {
      "prompt": "Problem 2: Returning travelers lose their seating preference and refund case status after a session expires, and billing Lambda needs a verified account_id that the user should not spoof in chat.",
      "choices": [
        {
          "label": "Enable cross-session memory for preferences and pass verified account_id via server-side sessionAttributes",
          "next": "approval_gate",
          "verdict": "best",
          "outcome": "Clean separation of durable memory and trusted attributes",
          "explain": "Long-term memory retains preferences across sessions, while sessionAttributes deliver trusted server-side parameters to Lambda tools without trusting prompt text."
        },
        {
          "label": "Ask the user to paste their internal account_id into the prompt every turn",
          "verdict": "avoid",
          "outcome": "Poor UX and prompt injection risk",
          "explain": "Relying on user prompt text for identity parameters risks authorization bypass."
        }
      ]
    },
    "approval_gate": {
      "prompt": "Problem 3: Refunds over a policy cap require finance sign-off before calling the billing transfer API. How should the agent handle that step?",
      "choices": [
        {
          "label": "Use Return of Control (or an explicit human-approval checkpoint) to pause and surface proposed refund parameters for confirmation",
          "verdict": "best",
          "outcome": "Human-in-the-loop gate enforced before mutation",
          "explain": "Return of Control halts automatic backend execution and lets the application collect verified approval before sending returnControlInvocationResults."
        },
        {
          "label": "Instruct the FM in plain English to ask nicely before calling the billing Lambda",
          "verdict": "avoid",
          "outcome": "Probabilistic guard only",
          "explain": "Prompt instructions alone can be bypassed or skipped by model reasoning; enforce approval in control flow or Return of Control."
        }
      ]
    }
  }
}
```

## Invoking an agent with session state via Boto3

The Python snippet below shows invoking an agent runtime with both a unique `sessionId` and server-supplied `sessionAttributes` inside `sessionState` so backend tools receive trusted caller metadata.

```python
import boto3

runtime = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

stream = runtime.invoke_agent(
    agentId="SUPERVISOR01",
    agentAliasId="PRODALIAS01",
    sessionId="booking-session-99421",
    enableTrace=True,
    sessionState={
        "sessionAttributes": {
            "verifiedAccountId": "acct-88341",
            "loyaltyTier": "gold",
        }
    },
    inputText="Check if booking BKG-7721 qualifies for a weather refund.",
)

for event in stream["completion"]:
    if "chunk" in event:
        print(event["chunk"]["bytes"].decode("utf-8"), end="")
```

:::predict Predict before checking: why does the example enable `enableTrace=True` during staging and troubleshooting?
`enableTrace=True` emits structured orchestration trace events in the response stream showing the agent's pre-processing output, step-by-step rationale, knowledge base queries, action group input/output payloads, and collaborator delegations. That trace reveals whether failures came from retrieval, prompt instructions, or tool schemas.
:::

Returning to the travel platform, refactoring the single 18-tool agent into a supervisor with dedicated reservation, policy, and refund collaborators, moving `account_id` into `sessionAttributes`, enabling long-term memory, and adding a Return of Control gate for high-value refunds resolves all three UAT blockers.
