---
id: aip-l-1.1
exam: aip-c01
exam_version: "exam guide AIP-C01 (no version number or date shown on the guide pages read)"
objective_ids: [aip-1.1]
lang: en
title: "Designing generative AI architectures on AWS with Amazon Bedrock"
summary: "Translating business requirements into AWS generative AI architectures using Amazon Bedrock foundation models, integration patterns, deployment options, and Well-Architected principles."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "Overview"
    checked: 2026-12-06
    expect: ["Amazon Bedrock is a fully managed service", "bedrock-runtime endpoint"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/key-definitions.html
    title: "Key terminology"
    checked: 2026-12-06
    expect: ["Retrieval augmented generation", "Provisioned Throughput"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
    title: "Generative AI Lens: AWS Well-Architected Framework"
    checked: 2026-12-06
    expect: ["Operational excellence", "shared responsibilities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A wealth management firm wants an internal assistant that summarizes client portfolios, answers policy questions from compliance manuals, and triggers portfolio rebalancing workflows. The architecture team initially proposed hosting open-weight models on virtual machines and writing custom inference servers. During a design review, you need to map these business requirements to a managed AWS architecture, decide where direct foundation model calls are enough versus where retrieval or orchestration is required, and align the design with AWS Well-Architected guidance.
:::

## What you need to know

### From business requirements to Amazon Bedrock

Amazon Bedrock is a fully managed service that provides enterprise-grade access to over 100 foundation models from leading AI companies, including Amazon, Anthropic, DeepSeek, Moonshot AI, MiniMax, OpenAI, and xAI. Instead of provisioning GPU clusters and maintaining model serving software, your application calls the `bedrock-runtime` endpoint for inference.

Understanding core terminology helps map requirements to components:

- **Foundation model (FM) and base model.** An FM has a large number of parameters trained on massive, diverse datasets to generate text or images or convert inputs into embeddings. A base model is packaged by a provider and ready to use immediately.
- **Prompt, token, and inference.** A prompt guides model inference, the process of generating a response from an input. Models split text into tokens, which can be words, word parts such as `-ed`, punctuation, or common phrases.
- **Model parameters vs inference parameters.** Model parameters are the internal weights controlled by providers or updated during model customization. Inference parameters are adjusted per request to control response variation, length, or stop sequences.

### Integration patterns: direct inference, RAG, and agents

Not every requirement needs the same architectural complexity. Choosing the simplest pattern that satisfies the business need avoids unnecessary latency and operational overhead.

- **Direct FM inference.** Works best when the prompt contains all required context, such as summarizing a pasted client call note or classifying support tickets. On the `bedrock-runtime` endpoint, Amazon Bedrock exposes the `Converse` API, `InvokeModel` (`Invoke` API), Anthropic `Messages` API, and OpenAI `Responses` and `Chat Completions` APIs. `Converse` gives you a unified request schema across providers, while `InvokeModel` exposes provider-specific payload fields.
- **Retrieval augmented generation (RAG).** A base model has no access to private compliance manuals. RAG queries a data source, retrieves relevant passages, and augments the prompt with that context before generating a response. Embeddings convert text or images into numerical vectors so you can compare semantic similarity between a user question and stored passages. You can even average text and image embeddings when a use case requires cross-modal similarity.
- **Orchestration and agents.** When a user request requires multi-step reasoning, calling enterprise APIs, or accessing multiple data sources, a single prompt is insufficient. Orchestration coordinates between foundation models and enterprise data and applications. An agent executes orchestration cyclically by interpreting inputs, invoking actions, and producing outputs to fulfill customer or employee requests.

| Pattern | Best fit | Primary mechanism | When to avoid |
|---|---|---|---|
| Direct FM inference | Summarization, classification, drafting | Prompt sent to `bedrock-runtime` API | Private knowledge changes frequently |
| RAG | Grounded Q&A over company documents | Retrieve context, augment prompt | Task requires multi-step external actions |
| Agent orchestration | Multi-step workflows and tool execution | Cyclical FM reasoning with enterprise APIs | Simple single-turn text generation |
| Model customization | Narrow domain style, format, or accuracy | Training data adjusts model parameters | Prompting or RAG already meets targets |

### Managed Bedrock, SageMaker AI, and capacity choices

Architectural scoping also decides where models run and how capacity is reserved. The AWS Well-Architected Generative AI Lens covers generative AI workloads built with Amazon Bedrock, Amazon Q, and customer-managed models hosted on Amazon SageMaker AI.

Choose Amazon Bedrock when you want serverless access to managed base models, built-in customization workflows, and managed evaluation without operating hosting infrastructure. Choose customer-managed models on Amazon SageMaker AI when you need full control over the training container, serving stack, or proprietary model architectures outside managed services. For traditional machine learning workloads on SageMaker AI, the separate Machine Learning Lens applies.

For capacity and throughput on Amazon Bedrock, standard API calls share managed service capacity, whereas Provisioned Throughput lets you purchase dedicated throughput for a base model or a custom model. Purchasing Provisioned Throughput creates a provisioned model resource that increases the amount or rate of tokens processed during inference. When custom models are created via fine-tuning with labeled training data and hyperparameters, Provisioned Throughput or dedicated custom deployments handle predictable production traffic. Model evaluation lets you compare candidate models systematically before committing to Provisioned Throughput.

### Designing with the Generative AI Lens

The AWS Well-Architected Generative AI Lens extends the Well-Architected Framework across six pillars tailored to foundation model workloads:

- **Operational excellence.** Achieve consistent model output quality, monitor operational health, maintain traceability, automate lifecycle management, and decide when model customization is justified.
- **Security.** Protect generative AI endpoints, mitigate risks of harmful outputs and excessive agency, monitor and audit events, secure prompts, and remediate model poisoning risks.
- **Reliability.** Handle throughput requirements, keep component communication reliable, add observability, handle failures gracefully, version artifacts, distribute inference, and verify distributed tasks complete.
- **Performance efficiency.** Capture and improve model performance, maintain acceptable latency and quality levels, optimize compute resources, and improve retrieval performance.
- **Cost optimization.** Select cost-optimized models, balance inference cost and performance, engineer concise prompts, and optimize vector stores and agent workflows.
- **Sustainability.** Minimize compute used for training, customization, hosting, data processing, and storage by using model efficiency techniques and serverless architectures.

The lens structures work across six lifecycle stages: scoping, model selection, customization, development, deployment, and continuous improvement. It also highlights shared responsibilities for responsible AI across model producers, providers, and consumers. Even when a provider ships a safe base model, you as the consumer remain responsible for prompt security, data access controls, and limiting excessive agency in your orchestration layer.

## How it works in practice

For the wealth management assistant, a clean architecture splits the three business requirements into distinct paths rather than routing everything through an agent:

1. Portfolio call note summarization uses direct inference via the `Converse` API on `bedrock-runtime`.
2. Compliance manual Q&A uses a RAG pipeline with embeddings and prompt augmentation so answers stay grounded in current policies.
3. Rebalancing execution uses an agent that cyclically interprets requests and invokes approved enterprise portfolio APIs under strict IAM and Security pillar controls to prevent excessive agency.

For new applications, AWS recommends the `bedrock-runtime` endpoint. Here is a Python `boto3` implementation for the direct summarization path using the `converse` operation:

```python
import boto3

client = boto3.client("bedrock-runtime", region_name="us-east-1")

response = client.converse(
    modelId="anthropic.claude-opus-4-7",
    messages=[
        {
            "role": "user",
            "content": [
                {
                    "text": "Summarize the key client risk preferences from these meeting notes."
                }
            ],
        }
    ],
)

print(response["output"]["message"]["content"][0]["text"])
```

Using `converse` instead of `invoke_model` keeps the message structure uniform if you later swap providers, while leaving room to layer RAG context into the `content` block or move to an agent when multi-step actions are needed.

:::predict A portfolio summary can use supplied account data, while policy answers require current manuals. Which paths should use retrieval and which can use direct inference?
Use direct inference to summarize the account data included in the request. Use RAG for policy questions so retrieved manual passages ground the answer. Keep any rebalancing action behind an authorized workflow, since generating text does not itself establish approval to change holdings.
:::

The portfolio assistant has three distinct jobs. Policy answers need current compliance text, portfolio summaries need supplied account data, and rebalancing changes affect customer holdings. A direct model request can summarize data included in its prompt, but it does not supply missing manuals or safely decide when to change a portfolio. Put a Knowledge Base retrieval step in the policy path, and keep the rebalancing workflow behind an explicitly authorized application action with validation and an auditable approval boundary. An agent is useful only where the request truly needs multi-step coordination.

During architecture review, write down the input, source of truth, output, and consequence for each job. Then measure response quality and latency with representative, approved examples. If retrieved passages are absent or stale, the answer path should expose that limitation instead of presenting a confident policy claim. If a model evaluation shows the simpler pattern meets the target, avoid adding orchestration. Reserve a model only after measured traffic justifies the capacity commitment. This ties the selected Bedrock pattern to business need, operational ownership, reliability, and cost.

:::warning Common pitfalls
- **Using an agent for single-turn tasks.** Cyclical orchestration adds latency and token cost when a direct `converse` call or RAG query solves the problem.
- **Training a custom model before trying RAG.** Fine-tuning adjusts model parameters for task behavior, not fast-changing facts. Use RAG when policies or catalogs change often.
- **Ignoring excessive agency in agents.** Giving an agent unrestricted write access to enterprise APIs violates the Security pillar. Scope actions and validate inputs.
- **Self-hosting base models unnecessarily.** Running custom GPU servers for commodity FM inference increases Operational excellence and Sustainability overhead compared to Amazon Bedrock.
- **Purchasing Provisioned Throughput during early prototyping.** Lock in Provisioned Throughput only after model evaluation and traffic sizing confirm your chosen model and token rate.
:::

:::exam-lens Exam focus
- Distinguish base models, RAG (query, augment prompt, generate), orchestration, agents, and model customization (fine-tuning with labeled data and hyperparameters).
- Know that `bedrock-runtime` is recommended for new applications and supports `Converse`, `InvokeModel`, Anthropic `Messages`, and OpenAI `Responses` and `Chat Completions` APIs.
- Map Generative AI Lens pillars to design goals: Security (excessive agency, harmful outputs, prompt security), Reliability (graceful failure, artifact versioning, distributed inference), and Sustainability (serverless architectures, model efficiency).
- Recognize the shared responsibility model across model producers, providers, and consumers when scoping responsible AI controls.
:::

## Summary

- Amazon Bedrock provides managed access to 100+ FMs over the `bedrock-runtime` endpoint, eliminating GPU infrastructure management.
- Match the integration pattern to the task: direct inference for self-contained prompts, RAG for private or dynamic knowledge, and agents for cyclical enterprise orchestration.
- Reserve model customization for adapting model behavior with training data, and use Provisioned Throughput when you need dedicated token processing capacity.
- Use the AWS Well-Architected Generative AI Lens across scoping, model selection, customization, development, deployment, and continuous improvement, remembering that consumers own prompt, access, and agency controls.
