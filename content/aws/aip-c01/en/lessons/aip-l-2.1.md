---
id: aip-l-2.1
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-2.1]
lang: en
title: "Orchestrating tasks with Amazon Bedrock Agents, action groups and user input"
summary: "Understanding Amazon Bedrock Agents build-time schemas, runtime pre-processing and orchestration loops, knowledge base integration, return of control and user input elicitation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
    title: "Automate tasks in your application using AI agents"
    checked: 2026-12-06
    expect: ["Amazon Bedrock Agents Classic", "At least one action group"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-how.html
    title: "How Amazon Bedrock Agents works"
    checked: 2026-12-06
    expect: ["OpenAPI schema", "returns control"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-action-create.html
    title: "Use action groups to define actions for your agent to perform"
    checked: 2026-12-06
    expect: ["Define actions in the action group", "Handle fulfillment of the action"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-user-input.html
    title: "Configure agent to request information from user to increase accuracy of function prediction"
    checked: 2026-12-06
    expect: ["request more information", "builtin ActionGroup"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospitality company maintains an existing Amazon Bedrock Agents Classic assistant that lets guests create, look up, and cancel hotel bookings while answering policy questions from an internal operations manual. During QA testing, engineers hit two serious issues. First, when a guest asks to book a room without giving a check-in date, the foundation model invents a default date and triggers the booking API anyway. Second, the security team forbids granting the agent's Lambda execution role direct write access to a regulated payment microservice, meaning the calling web backend must run that final API call itself after reviewing parameters. You need to explain how the agent's build-time and runtime architecture works, stop parameter hallucinations with user input elicitation, and use return of control for the restricted payment action.
:::

## What you need to know

### Amazon Bedrock Agents Classic availability and core architecture

First note current service availability from the documentation: you can no longer sign up for Amazon Bedrock Agents (now **Amazon Bedrock Agents Classic**), though existing users can continue using it. For new code-defined agents, AWS directs builders to the Strands Agents SDK on Amazon Bedrock AgentCore. Knowing how Agents Classic operates remains essential for maintaining existing deployments and understanding Bedrock's managed orchestration model.

Amazon Bedrock Agents automates multi-step tasks by orchestrating interactions among foundation models (FMs), knowledge bases, company APIs, and user conversations. It splits into two API groups: **build-time API operations** to define and prepare the agent, and **runtime API operations** (`InvokeAgent`) to execute tasks.

At build time, an agent combines:

- **Foundation model.** Invoked to interpret user inputs, generate rationales, select actions, and compose responses.
- **Instructions.** Plain-language rules defining what the agent should do.
- **Action groups or knowledge bases (at least one required).** Action groups define executable tasks; associated knowledge bases supply private data for retrieval-augmented responses and orchestration context.
- **Prompt templates.** Four default base prompt templates govern pre-processing, orchestration, knowledge base response generation, and post-processing. You can customize these advanced prompt templates (even adding few-shot examples or Lambda output parsers) or disable optional steps when troubleshooting.

Once configured, you **prepare** the agent to package its instructions, schemas, knowledge bases, and security settings for testing against the `TSTALIASID` test alias. For production, you publish a version and point an **alias** to that version so applications call a stable endpoint.

### Action groups: schemas, Lambda fulfillment and return of control

An **action group** defines the operations an agent can perform, such as a `BookHotel` group containing `CreateBooking`, `GetBooking`, and `CancelBooking`. Building an action group involves two decisions: how parameters are defined, and how fulfillment is handled.

To define parameters that the agent must elicit from the user, choose one of two schema formats per action group:

- **OpenAPI schema.** Defines REST-style API operations, paths, and required parameters for the agent to invoke.
- **Function detail schema.** Defines function names and parameters directly without a full OpenAPI document, suitable when parameters will feed further orchestration or custom application handling.

To handle fulfillment once the agent identifies an action and its parameters during orchestration, choose between two execution patterns:

| Fulfillment option | Where execution runs | When to use it |
|---|---|---|
| AWS Lambda executor | Managed Lambda function receives API operation and parameters, returns API/function output | Automated backend integrations where the agent's service role may invoke Lambda directly |
| Return of control | Agent returns identified operation and parameters in the `InvokeAgent` response | Regulated calls, client-side state updates, or workflows where the calling application must authorize or run the action |

Return of control solves the hospitality company's payment restriction cleanly: the agent still extracts and validates parameters through orchestration, then hands control back to the web backend instead of invoking a Lambda function directly.

### The runtime orchestration loop and traces

Calling **`InvokeAgent`** starts the runtime sequence and preserves conversation history automatically across turns in the session store:

1. **Pre-processing.** Contextualizes, categorizes, and optionally validates the user input using the pre-processing prompt template.
2. **Orchestration loop.** Fetches augmented prompts from the prompt store and conversation history from the session store, then invokes the FM to generate a **rationale** explaining the next step. The FM predicts whether to invoke an action in an action group, query an associated knowledge base (knowledge base response generation), or reprompt the user if required parameters are missing. Invoking an action or querying a knowledge base produces an **observation**, which augments the base prompt for the next FM iteration. This loop repeats until the agent produces a final answer or needs more user input.
3. **Post-processing.** Formats the final response returned to the user. This step is turned off by default and can be enabled or customized when strict final formatting is needed.

To debug unexpected action choices, enable **trace** at runtime. The trace exposes the agent's step-by-step rationale, predicted actions, knowledge base queries, observations, full prompts sent to the FM, and raw FM/API responses.

### Preventing parameter hallucinations with User input

By default, when a user omits a parameter defined in an action group or API schema, an agent may substitute default values or allow the foundation model to hallucinate parameter values to complete the request. That leads to inaccurate function predictions and invalid API calls.

To stop the model from guessing missing fields, enable **User input** in the console, via the API, or through AWS SDKs. User input is implemented as a **builtin ActionGroup** that you add to your agent. When enabled, the agent detects missing required parameters during orchestration and asks the user to supply them before calling the action group Lambda or returning control.

## How it works in practice

To configure the `BookHotel` action group referenced in the hospitality scenario, the team defines an OpenAPI 3.0 schema describing `CreateBooking`, `GetBooking`, and `CancelBooking` with explicit parameter descriptions and `required` flags so the orchestration model knows which fields must be collected from the guest before fulfillment (either by Lambda or via return of control).

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "BookHotel API",
    "version": "1.0.0",
    "description": "Action group operations for hotel reservations."
  },
  "paths": {
    "/CreateBooking": {
      "post": {
        "summary": "CreateBooking",
        "description": "Helps users book a hotel room after collecting check-in date and guest name.",
        "operationId": "CreateBooking",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["guestName", "checkInDate", "nights"],
                "properties": {
                  "guestName": {
                    "type": "string",
                    "description": "Full name of the guest"
                  },
                  "checkInDate": {
                    "type": "string",
                    "description": "Check-in date in YYYY-MM-DD format"
                  },
                  "nights": {
                    "type": "integer",
                    "description": "Number of nights for the stay"
                  }
                }
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "Booking confirmation returned"
          }
        }
      }
    },
    "/GetBooking": {
      "get": {
        "summary": "GetBooking",
        "description": "Helps users get information about a hotel they booked.",
        "operationId": "GetBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking details returned"
          }
        }
      }
    },
    "/CancelBooking": {
      "post": {
        "summary": "CancelBooking",
        "description": "Helps users cancel a booking.",
        "operationId": "CancelBooking",
        "parameters": [
          {
            "name": "bookingId",
            "in": "query",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Booking cancellation status"
          }
        }
      }
    }
  }
}
```

Next, the team attaches the builtin User input `ActionGroup` so missing `checkInDate` or `nights` values trigger a clarifying question to the user rather than model guessing, associates the policy knowledge base for cancellation rules, prepares the agent, and validates the orchestration rationale and observations using `TSTALIASID` with trace enabled before publishing a production version and alias.

:::predict A hotel guest requests a booking but omits the check-in date; the payment API must be called by the web backend after authorization, and the agent trace shows a guessed date. What should the team change?
Mark the check-in date as required in the action schema, enable the builtin User input action group, and configure the payment action for return of control. The required field gives orchestration a clear condition to check. User input asks the guest for the missing date instead of allowing the model to invent one. Return of control supplies the identified operation and parameters to the web backend, where the application can authorize and execute the payment call under its own policy. Test the prepared agent on `TSTALIASID` with trace enabled, confirming that the missing date causes a question and that no payment operation is invoked before the backend review. Then publish the approved version and point the production alias to it.
:::

:::warning Common pitfalls
- **Leaving User input disabled on action groups with required parameters.** Without the builtin User input action group, the FM can assume defaults or hallucinate missing parameter values to complete an API call.
- **Forgetting to prepare the agent after schema or instruction edits.** Build-time changes do not take effect in runtime tests until you prepare the agent to package updated configurations.
- **Assuming post-processing runs automatically.** Post-processing is turned off by default; enable or customize its base prompt template only if you need an extra formatting pass.
- **Skipping runtime trace during troubleshooting.** Guessing why an agent picked the wrong action wastes time; enabling trace reveals the exact rationale, full FM prompts, knowledge base queries, and observations at each step.
- **Assuming new AWS accounts can onboard to Agents Classic.** Sign-ups for Amazon Bedrock Agents Classic are closed; new code-defined agents use the Strands Agents SDK on Amazon Bedrock AgentCore.
:::

:::exam-lens Exam focus
- Know the three runtime phases triggered by `InvokeAgent` (pre-processing, iterative orchestration producing rationales and observations, and optional post-processing that is off by default).
- Distinguish the two action group schema choices (OpenAPI schema vs. function detail schema) and the two fulfillment choices (Lambda function execution vs. return of control in the `InvokeAgent` response).
- Remember how the builtin User input `ActionGroup` prevents FM parameter hallucination by prompting the user when required fields are missing.
- Know the build-time workflow: configure FM, instructions, at least one action group or knowledge base, optionally customize the four base prompt templates, prepare the agent, test on `TSTALIASID` with trace, and deploy via versions and aliases.
:::

## Summary

- Amazon Bedrock Agents Classic orchestrates foundation models, action groups, knowledge bases, and conversation history across build-time configuration and `InvokeAgent` runtime execution.
- Action groups define required user parameters via OpenAPI or function detail schemas and fulfill actions through Lambda functions or return of control.
- During orchestration, the FM generates rationales, invokes actions or queries knowledge bases, and feeds observations back into the prompt loop until completion.
- Enabling the builtin User input `ActionGroup` prevents parameter hallucination by asking the user for missing inputs.
- Runtime traces expose prompts, rationales, API responses, and knowledge base results, while `TSTALIASID`, versions, and aliases separate testing from production traffic.
