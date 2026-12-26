---
id: gail-l-2.1
exam: gcp-gail
exam_version: "English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)"
objective_ids: [gail-2.1]
lang: en
title: "Google Cloud strengths for generative AI: governance, openness, infrastructure and low-code access"
summary: "How Gemini Enterprise Agent Platform, Model Garden, Cloud TPU, AI Hypercomputer and low-code tools support enterprise AI adoption."
origin: ai-draft
sources:
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
    title: "Overview of Model Garden"
    checked: 2026-12-06
    expect: ["Model security scanning", "Control access to specific models"]
  - url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU"
    checked: 2026-12-06
    expect: ["Tensor Processing Units", "high-bandwidth memory"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
    title: "Gemini Enterprise Agent Platform"
    checked: 2026-12-06
    expect: ["Low-code canvas", "Agent Gateway", "Partner models"]
  - url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/responsible-ai
    title: "Responsible AI"
    checked: 2026-12-06
    expect: ["built-in content filtering", "safety attribute scoring"]
  - url: https://docs.cloud.google.com/docs/ai-ml
    title: "AI and ML"
    checked: 2026-12-06
    expect: ["AI Hypercomputer", "Colab Enterprise"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
During a quarterly cloud steering committee meeting, a global insurer wants to move its generative AI work out of isolated experiments and into a shared company standard. Three groups have competing demands. The information security lead worries that product teams are downloading unvetted open weights from public repositories and bypassing review. The finance and infrastructure director wants predictable scaling for large training and serving jobs without locking the company into one model vendor. Meanwhile, operations analysts ask why every small workflow request has to wait months for a Python engineering sprint. As the cloud strategy lead, you need to explain how Google Cloud addresses enterprise readiness, model openness, specialized AI infrastructure, and broader team access on a single platform.
:::

## What you need to know

### Enterprise readiness: security, governance and responsible AI

Enterprise adoption stalls when teams cannot prove that models and agents follow company rules. **Gemini Enterprise Agent Platform** (shortened to **Agent Platform**) is built to build, scale, govern, and optimize enterprise-grade agents grounded in company data. Governance is built into the platform rather than bolted on afterward:

- **Access and traffic control.** **Identity & IAM** manages access control and permissions for agents through Google Cloud IAM, while **Agent Gateway** acts as a centralized gateway for routing, securing, and monitoring agent traffic. Organizations can also share agents safely across projects or the organization, and **Agent Registry** stores and governs Model Context Protocol (MCP) servers, tools, and AI agents.
- **Policy and content safeguards.** Semantic governance lets administrators configure policies for safe and compliant agent behavior, and content security monitors and filters inputs and outputs. **Model Garden** adds a **Model Garden organization policy** at the organization, folder, or project level so administrators can allow vetted models and deny all others.
- **Model security scanning.** Google tests and benchmarks the serving and tuning containers it provides and applies active vulnerability scanning to container artifacts. Third-party models from featured partners undergo model checkpoint scans to confirm authenticity. Models from HuggingFace Hub are scanned by HuggingFace and its third-party scanner for malware, pickle files, Keras Lambda layers, and secrets; unsafe models are blocked from deployment in Model Garden, while suspicious models or those capable of remote code execution are flagged for review before deployment.
- **Built-in responsible AI tooling.** Agent Platform generative AI APIs are built with Google's AI Principles in mind. Vertex AI Studio provides built-in content filtering, and generative AI APIs include safety attribute scoring so teams can test safety filters and set confidence thresholds that fit their risk tolerance. Google Cloud also runs abuse monitoring and requires customers to follow its Acceptable Use Policy (AUP) and Generative AI Prohibited Use Policy.

### An open approach with Model Garden

Enterprises rarely want a single model for every task. High-reasoning customer agents, fast document summaries, video generation, and private on-budget classifiers all have different requirements. Google Cloud supports an open approach through **Model Garden**, an AI and ML model library that groups Google, partner, and open models in a single location with a consistent deployment pattern and built-in integration for model tuning, evaluation, and serving.

Model Garden organizes assets into three categories:

- **Foundation models.** Pretrained multitask large models that teams can tune or customize using **Agent Studio**, the Agent Platform API, or the Agent Platform SDK.
- **Fine-tunable models.** Models that data science teams can fine-tune using a custom notebook or pipeline.
- **Task-specific solutions.** Prebuilt models that are mostly ready to use and can often be customized with company data.

Through Agent Platform, organizations can choose among Google models (**Gemini** including **Gemini 3.1 Pro** and **Gemini 3 Flash**, **Veo** including **Veo 3.1** for video, and **Lyria** including **Lyria 3** for music and audio), curated **Partner models** offered as managed APIs (including **Claude**, **Grok**, and **Mistral**), and **Open models** with flexible serving options (including **Llama**, **DeepSeek**, **Mistral**, and **Qwen**). Serving options span Hex-LLM containers on Cloud TPUs, vLLM on Cloud GPUs, and HuggingFace Deep Learning Containers for PyTorch inference, allowing teams to switch models or serving hardware without rebuilding their platform workflow.

### AI-optimized infrastructure: Cloud TPU and AI Hypercomputer

Model quality and serving latency depend on underlying hardware. Google Cloud offers **AI Hypercomputer**, a supercomputer architecture that uses systems-level codesign to improve efficiency and productivity across AI training, tuning, and serving. At the silicon layer, Google builds **Tensor Processing Units (TPUs)**, which are custom-developed application-specific integrated circuits (ASICs) designed to accelerate machine learning workloads.

TPUs are built for large matrix operations and include on-chip **high-bandwidth memory (HBM)** so teams can run larger models and larger batch sizes. TPUs can also be connected into groups called slices to scale workloads with little to no code changes. Code running on TPUs is compiled by the accelerated linear algebra (**XLA**) compiler into machine code for the 128x128 systolic array matrix unit (MXU). You can consume Cloud TPUs through Compute Engine, Google Kubernetes Engine, or directly inside Gemini Enterprise Agent Platform for training and online prediction.

Choosing between CPUs, GPUs, and TPUs depends on workload shape:

| Hardware | Best-fit workloads | Avoid when |
|---|---|---|
| CPUs | Quick prototyping needing maximum flexibility, simple or small models, small batches, I/O-bound workloads, custom C++ TensorFlow ops | Large matrix-heavy training or high-throughput serving |
| GPUs | Medium-to-large models with larger batches, models with custom PyTorch or JAX ops that partly run on CPUs, missing TPU TensorFlow ops | Multi-week massive matrix training where TPU slices scale better |
| TPUs | Models dominated by matrix math, multi-week or multi-month training, large models with large batches, ultra-large embeddings for ranking and recommendation | Frequent branching, element-wise math, high-precision arithmetic, dynamic tensor shapes, or custom ops in the main training loop |

### Low-code and no-code tools across teams

Google Cloud reduces reliance on scarce ML specialists by giving analysts, application teams, and business units approachable tools alongside developer SDKs:

- **No-code and prebuilt options.** **Gemini Enterprise** delivers intranet search, an AI assistant, and an agentic platform out of the box. **Agent Search** provides Google-quality search over company data, while **Agent Garden** offers a library of prebuilt agents and **Task-specific solutions** in Model Garden work with minimal setup.
- **Low-code creation.** **Agent Studio** provides a low-code canvas for designing complex multi-agent reasoning loops, refining prompts, and testing models visually.
- **Pretrained APIs and managed notebooks.** Teams can call ready-made services such as **Document AI**, **Cloud Translation**, **Speech-to-Text**, **Text-to-Speech**, **Cloud Vision**, and **Cloud Natural Language API**, or collaborate inside managed **Colab Enterprise** and **Agent Platform Workbench** notebooks with Google Cloud security and compliance built in.

## How it works in practice

To answer the steering committee, the cloud strategy lead maps each team's requirement to a specific Google Cloud capability and defines a four-step adoption policy for the next quarter:

```text
INSURER AI PLATFORM STANDARD (QUARTERLY ROLLOUT)

1. Governance & Access
   * Enforce Model Garden organization policy: allow vetted Gemini and Llama models only.
   * Route all agent traffic through Agent Gateway with IAM access controls.
   * Enable built-in safety filters and test safety attribute thresholds before launch.

2. Model & Hardware Selection
   * Use Model Garden to compare Gemini 3.1 Pro, partner models, and open weights.
   * Run large matrix-heavy model training on Cloud TPU slices via Agent Platform.
   * Use GPUs for workloads with custom PyTorch ops outside TPU coverage.

3. Team Enablement
   * Business analysts: Gemini Enterprise and Agent Search for internal policy lookup.
   * Product builders: Agent Studio low-code canvas and prebuilt Agent Garden patterns.
   * ML engineers: Colab Enterprise, Agent Platform Pipelines, and ADK.
```

By pairing a Model Garden organization policy with Agent Gateway and hardware-matched compute, the security team keeps strict control over model provenance while product and operations teams ship workflows in days rather than waiting for custom infrastructure code.

:::predict The insurer can switch models in its prototype. The second provider has yet to document where claim records will be processed. Is portability enough to approve the move?
Keep claim records out of the trial until the processing location and access controls meet the insurer's requirements. Use synthetic records to test portability while the governance review proceeds.
:::

```oca-lab
{
  "id": "gail-2.1-review",
  "type": "branch",
  "title": "Assess a provider change",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The alternative passes functional tests on synthetic claims. What evidence is still needed?",
      "choices": [
        {
          "label": "Review processing locations and access responsibilities.",
          "verdict": "best",
          "outcome": "The reviewer can compare controls with policy.",
          "explain": "Functional tests do not establish where records are handled.",
          "next": "second"
        },
        {
          "label": "Count the supported models.",
          "verdict": "avoid",
          "outcome": "The residency question remains open.",
          "explain": "Catalog size describes choice, not processing location."
        }
      ]
    },
    "second": {
      "prompt": "Policy permits one region. The proposed fallback uses another region. What must the owner demonstrate?",
      "choices": [
        {
          "label": "Record only the normal endpoint.",
          "verdict": "avoid",
          "outcome": "The fallback remains unverified.",
          "explain": "A primary location does not describe recovery behavior."
        },
        {
          "label": "Test that failover stays within the approved boundary or safely stops.",
          "verdict": "best",
          "outcome": "The test covers the failure path.",
          "explain": "The boundary applies during an outage too."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming open approach means zero controls.** Offering Google, partner, and open models does not force an organization to allow every unvetted checkpoint. Use Model Garden organization policies and checkpoint scan indicators to restrict deployments to approved models.
- **Putting every workload on Cloud TPUs.** TPUs excel at dense matrix operations and fixed tensor shapes, but workloads with frequent branching, dynamic shapes, or custom training-loop operations perform poorly on TPUs and fit GPUs or CPUs better.
- **Relying on built-in safety filters without testing.** Default filters and safety attribute scoring help reduce harmful outputs, yet teams still need use-case safety testing, human supervision on high-impact decisions, and output sanitization if rendering Markdown or HTML in a browser.
- **Forcing every business team to write custom code.** Requiring Python pipelines for routine document extraction or internal Q&A creates a bottleneck. Prebuilt APIs like Document AI, Agent Search, and Agent Studio's low-code canvas let non-specialist teams move faster.
- **Ignoring security scanning warnings on third-party models.** While Model Garden blocks unsafe HuggingFace models, models marked suspicious or capable of remote code execution can still be deployed and require a thorough security review first.
:::

:::exam-lens Exam focus
- Know how **Gemini Enterprise Agent Platform** supports enterprise readiness through **IAM**, **Agent Gateway**, semantic governance, content security, **Model Garden organization policies**, container and checkpoint security scanning, and **Responsible AI** safety filters.
- Understand Google Cloud's open approach in **Model Garden**: Google models (**Gemini**, **Veo**, **Lyria**), curated **Partner models** (**Claude**, **Grok**, **Mistral**), and **Open models** (**Llama**, **DeepSeek**, **Mistral**, **Qwen**), deployed through a consistent pattern.
- Know the role of **AI Hypercomputer** and **Cloud TPU** (custom ASICs with HBM, XLA compiler, 128x128 MXU, and slices), and when a workload fits CPUs, GPUs, or TPUs.
- Connect low-code and no-code tools (**Agent Studio**, **Agent Search**, **Agent Garden**, **Gemini Enterprise**, pretrained AI APIs) to broader organizational AI access.
:::

## Summary

- Google Cloud combines enterprise governance, an open model ecosystem, custom AI infrastructure, and low-code tooling in one unified stack.
- **Agent Platform** provides **Identity & IAM**, **Agent Gateway**, semantic governance, content security, and responsible AI controls to keep deployments compliant.
- **Model Garden** centralizes Google, partner, and open models with vulnerability and checkpoint scanning plus organization policies to govern which models teams can deploy.
- **AI Hypercomputer** and **Cloud TPU** accelerate large matrix-dominated training and serving, complementing CPUs and GPUs for diverse workload requirements.
- **Agent Studio**, **Agent Garden**, **Agent Search**, **Gemini Enterprise**, and pretrained AI APIs bring generative AI to product, operations, and analyst teams without requiring deep ML engineering for every task.
