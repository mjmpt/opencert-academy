---
id: sap-l-1.2b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.2]
lang: en
title: "Generative AI architectures with Amazon Bedrock: retrieval, tools and model choice"
summary: "Bedrock gives a unified API to third party foundation models. Retrieval supplies company facts and citations that the model alone does not have. Tool calls are proposed by the model but validated and executed by your code. Evaluation sets catch regressions in accuracy, citation and refusal behaviour. Tenant filtering must happen at retrieval time, before context reaches the model."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "Amazon Bedrock overview (AWS)"
    checked: 2026-12-10
    expect: ["bedrock"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
    title: "Amazon Bedrock Guardrails (AWS)"
    checked: 2026-12-10
    expect: ["guardrails"]
  - url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
    title: "What is Amazon OpenSearch Service (AWS)"
    checked: 2026-12-10
    expect: ["opensearch service"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda (AWS)"
    checked: 2026-12-10
    expect: ["aws lambda"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
    title: "What is Amazon API Gateway (AWS)"
    checked: 2026-12-10
    expect: ["api gateway"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A support organisation wants a chat assistant that answers from its own manuals and can check an order status by calling an internal API. Leadership asks for a design that does not train a model on company data, that cites sources, that refuses questions outside the manuals, and that can swap the underlying model without rebuilding the application. You need to place retrieval, tool calling and safety controls around a foundation model.
:::

## What you need to know

### Foundation models through a managed API

Amazon Bedrock provides access to foundation models from leading providers through a unified API, including text generation, embedding and translation models. The application sends a prompt and parameters to a chosen model and receives generated output. Model choice is an architecture decision with trade offs in quality, latency, context length, supported languages and cost per token. Because provider models change over time, the application should reference models through configuration, log which model produced each answer, and evaluate a candidate replacement on a fixed test set before promoting it. Bedrock also offers managed capabilities such as Knowledge Bases for retrieval and Agents for tool driven tasks, which reduce undifferentiated integration work.

A prompt is an interface. It contains the task instruction, the retrieved context, conversation history and output format constraints. Long context is not free: every token sent on every request adds cost and latency, so retrieval should select the passages that matter rather than stuffing whole manuals into the prompt. Streaming responses improve perceived latency for chat interfaces. Timeouts and retries need care because a model call is slower and less predictable than a database lookup, and a retry can duplicate a tool action if the tool is not idempotent. The API layer in front of the model authenticates users, enforces tenant isolation and rate limits, and records usage per customer for cost allocation.

### Retrieval augmented generation and tool calling

Retrieval augmented generation, or RAG, grounds answers in your documents. Documents are chunked, converted to embeddings, and stored in a vector capable index such as Amazon OpenSearch Service. At query time the user question is embedded, the most relevant chunks are retrieved, and those chunks are placed in the prompt with instructions to answer from them and cite sources. Freshness is an ingestion design problem: when a manual changes, its chunks must be replaced before answers go stale. Access control must also filter retrieval by tenant, because a prompt that contains another customer document is a data leak even if the model never prints it deliberately.

Agents and tool calling extend the pattern from answering to acting. The model proposes a tool call with arguments, your application validates those arguments against a schema and the caller permissions, executes the tool, and returns the result to the model. An order status lookup, a ticket summary or a refund eligibility check can be tools. Guard the boundary strictly: the model never receives credentials, tool execution runs under the application role, and mutating tools require explicit confirmation logic in code. If retrieval quality is poor, fix chunking, metadata and top k retrieval before tuning prompts, because the model cannot cite passages it never received.

### Evaluation, cost and failure behaviour

Generative systems fail softly and confidently, so evaluation is a production component. Build a test set of representative questions with expected source passages and refusal behaviour. Measure answer correctness, citation accuracy, refusal on out of scope questions and unsafe output rate before each model or prompt change. In production, sample live conversations for review, track user feedback signals, and alarm on refusal rate spikes that suggest retrieval broke after a document update. Prompt and model versions belong in every log record so a bad week can be traced to a specific change.

Cost follows tokens in and out, embedding calls for ingestion, vector store capacity and model invocation rates. Design levers include smaller retrieved context, caching of repeated questions, routing simple questions to a smaller model, and batch processing for offline summarisation. Failure behaviour needs explicit answers: if the model times out, return a graceful message and log the request; if retrieval returns nothing relevant, refuse or escalate to a human instead of improvising; if a tool call fails, report the tool failure honestly rather than inventing a status. These behaviours are what separate a demonstrable prototype from a support system a company can operate.

## How it works in practice

Build the assistant as API Gateway in front of Lambda workers that call Bedrock, with OpenSearch holding the manual chunks. The command block invokes a model through the Bedrock runtime API.

```bash
aws bedrock-runtime invoke-model \
  --cli-binary-format raw-in-base64-out \
  --model-id amazon.nova-lite-v1:0 \
  --body file://request.json \
  --region us-east-1
cat request.json
```

Step 1: ingest manuals into chunks with metadata for product, version and access group. Embed the chunks and load them into OpenSearch, and wire the ingestion job to document change events so updated manuals replace stale chunks.

Step 2: put API Gateway in front of the chat endpoint. It authenticates the user, applies throttling, and invokes a Lambda function that embeds the question, retrieves the top matching chunks filtered by the user access group, and builds the prompt with citation instructions.

Step 3: the Lambda function calls Bedrock, streams or returns the answer, and stores the question, retrieved chunk identifiers, model identifier and answer for evaluation. Tool calls pass through a validation function that checks arguments and caller permission before any internal API is invoked.

Step 4: run the evaluation set against the staging deployment. Promote a model or prompt change only when citation accuracy and refusal behaviour stay within agreed thresholds, and keep the previous configuration for instant rollback.

### Comparison

| Approach | Use when | Main risk to control |
| --- | --- | --- |
| Prompt only, no retrieval | Generic drafting or summarising supplied text | Answers invented without company facts |
| RAG over your documents | Answers must come from manuals and cite sources | Stale chunks or cross tenant retrieval |
| Agent with tools | The assistant must look up or act on systems | Unvalidated tool arguments or side effects |
| Fine tuning a model | Style or format must be deeply learned | Cost and drift, rarely needed for factual grounding |
| Human escalation path | Question is out of scope or low confidence | Silent wrong answers instead of refusal |

### Worked review: make evidence and authority visible at the assistant boundary

The support assistant has two distinct responsibilities: answer a manual question from retrieved material and look up a customer's order through an internal tool. Keep those paths explicit. Retrieve chunks with product, version, and access-group metadata, then filter by the signed-in user's allowed group before the model receives any context. The answer should cite the retrieved source identifiers so a reviewer can check whether its statement is grounded in the right manual revision. Tool invocation needs a separate allowlist and schema validation: the model may propose an order identifier, but the application checks the caller's authorization and validates the identifier before calling the internal API. Return only the minimum status fields needed for support. Define refusal behavior for a question with no applicable chunk or a low-confidence retrieval, and test that the assistant says it cannot substantiate the answer instead of improvising. Keep evaluation cases for stale manual versions, cross-group queries, malformed tool arguments, and model swaps. This makes source accuracy and access control independent acceptance criteria.

:::predict A support agent asks for an order outside their assigned customer group, while retrieval returns a relevant manual chunk and the model proposes an internal API call; what should the application allow?
It may use the manual only if that chunk is permitted for the signed-in user's access group. It must independently authorize the order lookup and validate the tool arguments before calling the API; relevant retrieval does not grant customer-record access. If either check fails, refuse or escalate and record the reason for evaluation.
:::

```oca-lab
{
  "id": "sap-c03-grounded-support-assistant",
  "type": "branch",
  "title": "Ground support answers in authorized evidence",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The assistant retrieves an order manual chunk, but its metadata marks the chunk for a different support access group. What should the retrieval layer do?",
      "choices": [
        {
          "label": "Keep the chunk because it is relevant and rely on the model to avoid repeating sensitive details.",
          "verdict": "avoid",
          "outcome": "Unauthorized content has already entered the model context, so answer phrasing cannot restore the access boundary.",
          "explain": "Apply authorization during retrieval. Prompt instructions are not a substitute for filtering chunks by the caller’s access group."
        },
        {
          "label": "Filter the chunk out for this user, then answer only from permitted material or state that evidence is unavailable.",
          "verdict": "best",
          "outcome": "The assistant does not disclose a cross-group manual excerpt and can clearly signal when it lacks authorized evidence.",
          "explain": "Retrieval must enforce access-group metadata before context reaches the model. A relevant passage is not automatically authorized for every signed-in user.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A permitted manual answer is ready, and the model proposes an order-status API call with an order ID. What check must precede the call?",
      "choices": [
        {
          "label": "Call the API because the manual retrieval succeeded and the model supplied a syntactically plausible ID.",
          "verdict": "avoid",
          "outcome": "A valid-looking identifier and authorized documentation do not establish permission to inspect a customer order.",
          "explain": "Manual retrieval and order access are separate decisions. Enforce the API’s caller authorization and input schema before making the request."
        },
        {
          "label": "Validate the tool argument and independently authorize the caller for that order before invoking the internal API.",
          "verdict": "best",
          "outcome": "The internal lookup is limited to a validated request the signed-in support user may perform.",
          "explain": "Tool calling does not transfer authorization to the model. The application validates the proposed argument and checks the caller’s rights before the lookup."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Stuffing entire manuals into every prompt, which raises cost and latency while burying the relevant passage.
- Retrieving documents without tenant filtering, which can place another customer data in the prompt context.
- Letting the model execute tools directly with application credentials and no argument validation.
- Promoting a new model on marketing claims instead of a fixed evaluation set with the previous version kept for rollback.
- Treating a timeout or empty retrieval as a reason to improvise an answer.
:::

:::exam-lens Exam focus
- Use Bedrock to call foundation models without training or hosting them.
- Ground factual answers with retrieval over chunked, access filtered documents and require citations.
- Validate every tool call in code and run tools under the application role, never model supplied credentials.
- Evaluate model and prompt changes on a fixed test set before promotion.
- Design cost through context size, caching and model routing, and log model version per answer.
:::

## Summary

- Bedrock gives a unified API to third party foundation models.
- Retrieval supplies company facts and citations that the model alone does not have.
- Tool calls are proposed by the model but validated and executed by your code.
- Evaluation sets catch regressions in accuracy, citation and refusal behaviour.
- Tenant filtering must happen at retrieval time, before context reaches the model.
