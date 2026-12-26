---
id: aif-l-2.1b
exam: aif-c01
exam_version: "exam guide revision 1.2 (2026-10-29)"
objective_ids: [aif-2.1]
lang: en
title: "Agentic AI concepts: tools, MCP, memory, multi-agent patterns and orchestration"
summary: "What makes a system agentic, how agents use tools and the Model Context Protocol, how memory works, and the common multi-agent and workflow patterns on AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
    title: "AIF-C01 exam guide, Domain 2 (AWS)"
    checked: 2026-11-24
    expect: ["model context protocol", "multi-agent"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
    title: "What is Amazon Bedrock AgentCore?"
    checked: 2026-11-24
    expect: ["agentcore"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
    title: "Add memory to your Amazon Bedrock AgentCore agent"
    checked: 2026-11-24
    expect: ["short-term memory", "long-term memory"]
  - url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
    title: "Amazon Bedrock AgentCore Gateway"
    checked: 2026-11-24
    expect: ["gateway", "model context protocol"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
    title: "Strands Agents (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["strands agents", "model-driven"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
    title: "Multi-agent collaboration (Amazon Bedrock Agents)"
    checked: 2026-11-24
    expect: ["supervisor agent", "collaborator agent"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A travel company's customer service chatbot answers questions well, but every change to a booking still needs a human agent. The product owner wants an assistant that can look up a booking, check seat availability, rebook a flight, apply the fare difference and email the new itinerary, all inside one conversation. The security lead is nervous: "If it can rebook flights, what stops it from rebooking the wrong one, or every one?" The architecture team is asked to explain how agentic AI works, which parts it needs, and how AWS services fit, before any build starts.
:::

## What you need to know

### What makes a system agentic

A chatbot answers. An **agent** acts. An agentic system uses a foundation model as its reasoning engine in a loop:

1. Read the goal and the current context.
2. **Plan** the next step.
3. **Call a tool** (an API, a database query, a code function).
4. **Observe** the result.
5. Decide whether the goal is met or what to do next.

The model chooses which tool to call and with which parameters. The surrounding code runs the tool and feeds the result back. This loop is sometimes called the agent loop. Strands Agents, an open-source SDK that AWS released, describes its approach as model-driven: the model does the reasoning, the framework runs the loop.

### Tool usage

A **tool** is any function the agent can call, described by a name, a description and an input schema. Examples for the travel assistant: `get_booking(booking_id)`, `search_flights(origin, destination, date)`, `change_booking(booking_id, flight_id)`, `send_email(to, body)`. Clear tool descriptions matter: the model decides which tool to use from them. Read-only tools are low risk. Tools that change data or spend money need controls.

### Model Context Protocol (MCP)

The **Model Context Protocol (MCP)** is an open protocol that standardizes how agents connect to external tools and data sources. An **MCP server** exposes tools and resources; an **MCP client** inside the agent application discovers and calls them. Without a standard, every agent framework needs custom glue for every system. With MCP, a tool written once can be used by any MCP-compatible agent. **Amazon Bedrock AgentCore Gateway** can turn existing APIs and AWS Lambda functions into MCP-compatible tools and connect to existing MCP servers.

### Memory management

FMs are stateless: each call starts fresh. Agents need memory.

| Memory type | Scope | Example |
|---|---|---|
| Short-term memory | Turn by turn within one session | The customer said "the 14:00 flight" three messages ago |
| Long-term memory | Persists across sessions | The customer prefers aisle seats and travels with a child |

**AgentCore Memory** provides both: short-term memory for multi-turn conversations and long-term memory that extracts and keeps key facts and preferences across sessions. Memory must be handled with care: it can hold personal data, so it needs access control and retention rules.

### Multi-agent systems

Complex tasks are often split across several specialized agents instead of one agent with dozens of tools.

| Pattern | How it works | Fits when |
|---|---|---|
| Supervisor (hierarchical) | A supervisor agent breaks the task down and routes parts to collaborator agents | Clear sub-domains, such as bookings, payments and loyalty |
| Sequential workflow / graph | Agents run in a defined order or graph, each passing output to the next | Repeatable processes with known steps |
| Swarm / peer collaboration | Agents share context and hand off to each other as needed | Open-ended problems needing different expertise |

Amazon Bedrock Agents documented the supervisor and collaborator agent model. Strands Agents lists built-in multi-agent patterns such as swarm, graph and workflow.

### Multi-agent communication

Agents communicate by passing messages: a task description, intermediate results, and shared state. In the supervisor pattern, communication goes through the supervisor. In a swarm, agents can hand off directly. Standards such as MCP (agent to tool) and agent-to-agent protocols help different agents and frameworks work together. Each extra hop adds latency and tokens, so keep agent teams as small as the task allows.

### Workflow orchestration

**Orchestration** decides the order of steps, handles errors and retries, and enforces checkpoints such as human approval. Some steps are best left to the model's reasoning; others should be fixed in code. A payment step, for example, should always follow a confirmation step, regardless of what the model plans.

### Where AWS services fit

- **Amazon Bedrock AgentCore**: a platform to deploy and operate agents securely at scale with any framework and model. Its services include Runtime (serverless hosting with session isolation), Memory, Gateway (tools and MCP), Identity, Policy, Observability and Evaluations.
- **Strands Agents**: an open-source SDK to write agents in code, with MCP support and AWS integrations.
- **Amazon Bedrock Agents**: the earlier managed agent feature, now called Agents Classic. AWS no longer accepts new sign-ups and points new builds to AgentCore and Strands Agents. Existing users can continue.

## How it works in practice

The architecture team sketches the rebooking assistant.

```text
Rebooking assistant: design sketch (ARCH-907)

Framework     Strands Agents (Python), deployed on AgentCore Runtime
Model         FM from Amazon Bedrock
Agents        supervisor          -> routes the request
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
Tools         Existing booking REST API + payment Lambda -> exposed as MCP tools via AgentCore Gateway
Memory        Short-term: current conversation
              Long-term: seat preference, frequent routes (opt-in, 12-month retention)
Controls      change_booking and charge_card require explicit customer confirmation
              Policy: agent may change only bookings owned by the signed-in customer
              Max one rebooking per conversation; amount limit per charge
Observability Trace every tool call (who, what, parameters, result)
```

### A sample run

```text
Customer: Can you move my Friday flight to Saturday morning?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD Fri 18:05
booking_agent: search_flights(LHR, MAD, Sat) -> 07:40, 10:15
Agent: I found 07:40 and 10:15 on Saturday. The fare difference for 10:15 is 35.00. Shall I change it?
Customer: Yes, 10:15.
supervisor -> payment_agent: quote_fare_difference -> 35.00, charge_card (confirmed) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(new itinerary) -> OK
```

### Answering the security lead

The agent can only call the tools it is given. Those tools are scoped to the signed-in customer's bookings, changes need confirmation, and a policy outside the model blocks anything else. Every call is traced. The model reasons, but deterministic controls decide what it is allowed to do.

:::predict The rebooking assistant found two Saturday flights and a fare difference, but the customer has not selected a flight or approved a charge. What should the agent do next?
It should present the options and amount, then wait for explicit confirmation before invoking any change or payment tool. Tool access should remain limited to the signed-in customer's booking, with policy and tracing enforced outside the model. A fluent plan is not customer authorization.
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "Control a booking change",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "The customer asks to move Friday's flight. The booking lookup returns two Saturday seats and different fare amounts. What should the assistant do before changing the booking?",
      "choices": [
        {
          "label": "Select the earliest flight and submit the booking change now.",
          "verdict": "avoid",
          "outcome": "The assistant changes a booking without customer approval.",
          "explain": "The model must not treat a general request as approval for a specific flight and fare."
        },
        {
          "label": "Show both available flights and their fare differences, then ask the customer to choose.",
          "verdict": "best",
          "outcome": "The customer receives the facts needed for an informed choice.",
          "explain": "A read-only search can inform the next step without changing the booking.",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "The customer selects the 10:15 flight but has not approved the stated fare difference. What should happen before the payment and booking tools run?",
      "choices": [
        {
          "label": "Treat the flight selection as permission to charge the fare difference.",
          "verdict": "avoid",
          "outcome": "A charge could be made without explicit approval of its amount.",
          "explain": "Choosing a flight does not confirm the separate payment step."
        },
        {
          "label": "State the exact fare difference and wait for explicit confirmation before any change or charge.",
          "verdict": "best",
          "outcome": "The authorized amount and booking change can be checked before execution.",
          "explain": "Confirmation gates the side-effecting tools while policy still limits the booking and charge."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Giving an agent broad tools "just in case".** Each tool is attack surface. Give the minimum set, scoped to the user.
- **Relying on the prompt alone for safety.** Instructions can be ignored or manipulated. Enforce limits in code and policy outside the model.
- **Treating MCP as a model.** MCP is a protocol for connecting agents to tools and data, not an AI model.
- **Storing everything in long-term memory.** Keep only what helps the user, with consent and retention limits.
- **Building a large multi-agent team for a simple task.** Every hand-off adds tokens, latency and failure points.
:::

:::exam-lens Exam focus
- Explain the agent loop: plan, call tools, observe, repeat.
- Describe MCP and its role in connecting agents to external systems.
- Compare short-term and long-term memory for agents.
- Recognize multi-agent patterns (supervisor, workflow, swarm) and when to use them.
- Identify AgentCore, Strands Agents and their roles in building agents on AWS.
:::

## Summary

- Agents use an FM to plan and call tools in a loop to reach a goal.
- MCP standardizes how agents discover and call tools and data sources.
- Short-term memory holds the current session; long-term memory keeps facts across sessions.
- Multi-agent systems split work among specialists under a supervisor, a workflow or a swarm.
- Bedrock AgentCore runs agents with memory, gateway, identity, policy and observability; Strands Agents is the open-source SDK.
