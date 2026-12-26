---
id: aip-l-1.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.1
lang: zh-hans
title: 在 Amazon Bedrock 上设计 AWS 生成式 AI 架构
summary: 使用 Amazon Bedrock 基础模型、集成模式、部署选项和 Well-Architected 原则，将业务需求转化为 AWS 生成式 AI 架构。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Overview
  checked: 2026-12-06
  expect:
  - Amazon Bedrock is a fully managed service
  - bedrock-runtime endpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/key-definitions.html
  title: Key terminology
  checked: 2026-12-06
  expect:
  - Retrieval augmented generation
  - Provisioned Throughput
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: 'Generative AI Lens: AWS Well-Architected Framework'
  checked: 2026-12-06
  expect:
  - Operational excellence
  - shared responsibilities
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家财富管理公司希望搭建一个内部助手，用于汇总客户投资组合、回答合规手册中的政策问题，并触发投资组合再平衡工作流。架构团队最初提议在虚拟机上托管开放权重模型，并编写定制推理服务器。在一次设计评审中，您需要将这些业务需求映射到托管式 AWS 架构，判断何时直接调用基础模型即可、何时需要检索或编排，并使设计与 AWS Well-Architected 指南保持一致。
:::

## 核心知识

### 从业务需求到 Amazon Bedrock

Amazon Bedrock 是一项全托管服务，提供企业级访问能力，可调用来自 Amazon、Anthropic、DeepSeek、Moonshot AI、MiniMax、OpenAI 和 xAI 等领先 AI 公司的 100 多个基础模型。您无需配置 GPU 集群或维护模型服务软件，应用只需调用 `bedrock-runtime` 端点即可完成推理。

理解核心术语有助于将需求映射到具体组件：

- **基础模型（FM）与基座模型。** FM 拥有大量参数，在海量且多样的数据集上训练，可用于生成文本或图像，或将输入转换为嵌入。基座模型由提供商打包，可立即使用。
- **提示词、词元与推理。** 提示词用于引导模型推理，即根据输入生成回答的过程。模型会将文本切分为词元，词元可以是单词、单词片段（例如 `-ed`）、标点符号或常见短语。
- **模型参数与推理参数。** 模型参数是由提供商控制或在模型定制期间更新的内部权重。推理参数则可按请求调整，用于控制回答的多样性、长度或停止序列。

### 集成模式：直接推理、RAG 与代理

并非每项需求都需要同等复杂的架构。选择能够满足业务需求的最简单模式，可以避免不必要的延迟和运维开销。

- **直接 FM 推理。** 当提示词已包含所需的全部上下文时效果最佳，例如汇总粘贴的客户通话记录，或对支持工单进行分类。在 `bedrock-runtime` 端点上，Amazon Bedrock 提供 `Converse` API、`InvokeModel`（`Invoke` API）、Anthropic 的 `Messages` API，以及 OpenAI 的 `Responses` 和 `Chat Completions` API。`Converse` 为各提供商提供统一的请求结构，而 `InvokeModel` 则暴露特定于提供商的载荷字段。
- **检索增强生成（RAG）。** 基座模型无法访问私有合规手册。RAG 会查询数据源、检索相关段落，并在生成回答之前用这些上下文增强提示词。嵌入可以将文本或图像转换为数值向量，从而比较用户问题与已存储段落之间的语义相似度。当用例需要跨模态相似度时，甚至可以对文本嵌入和图像嵌入取平均值。
- **编排与代理。** 当用户请求需要多步推理、调用企业 API 或访问多个数据源时，单条提示词是不够的。编排负责协调基础模型与企业数据和应用。代理通过循环地解释输入、调用操作并生成输出来执行编排，以满足客户或员工的请求。

| 模式 | 最适用场景 | 主要机制 | 应避免的情况 |
|---|---|---|---|
| 直接 FM 推理 | 摘要、分类、起草 | 发送至 `bedrock-runtime` API 的提示词 | 私有知识频繁变化 |
| RAG | 基于公司文档的有依据问答 | 检索上下文，增强提示词 | 任务需要多步外部操作 |
| 代理编排 | 多步工作流与工具执行 | 结合企业 API 的循环式 FM 推理 | 简单的单轮文本生成 |
| 模型定制 | 特定领域的风格、格式或准确性 | 训练数据调整模型参数 | 提示词或 RAG 已满足目标 |

### 托管式 Bedrock、SageMaker AI 与容量选择

架构范围的界定同样决定了模型运行在何处，以及如何预留容量。AWS Well-Architected 生成式 AI 透镜涵盖使用 Amazon Bedrock、Amazon Q 以及托管在 Amazon SageMaker AI 上的客户自管模型构建的生成式 AI 工作负载。

当您希望无服务器访问托管式基座模型、使用内置定制工作流，并在无需运维托管基础设施的情况下进行托管评估时，请选择 Amazon Bedrock。当您需要完全控制训练容器、服务栈或托管服务之外的专有模型架构时，请选择在 Amazon SageMaker AI 上的客户自管模型。对于 SageMaker AI 上的传统机器学习工作负载，则适用单独的机器学习透镜（Machine Learning Lens）。

在 Amazon Bedrock 上，标准 API 调用共享托管服务容量，而 Provisioned Throughput（预置吞吐量）允许您为基座模型或自定义模型购买专用吞吐量。购买 Provisioned Throughput 会创建一个预置模型资源，从而提高推理期间处理的词元数量或速率。当自定义模型通过使用有标签训练数据和超参数进行微调而创建时，Provisioned Throughput 或专用自定义部署可承载可预测的生产流量。在承诺购买 Provisioned Throughput 之前，模型评估可帮助您系统地比较候选模型。

### 使用生成式 AI 透镜进行设计

AWS Well-Architected 生成式 AI 透镜将 Well-Architected 框架扩展到六大支柱，专门针对基础模型工作负载进行了调整：

- **卓越运营。** 实现稳定的模型输出质量，监控运行健康状况，保持可追溯性，自动化生命周期管理，并判断何时有必要进行模型定制。
- **安全性。** 保护生成式 AI 端点，降低有害输出和过度代理权的风险，监控并审计事件，保护提示词，并修复模型投毒风险。
- **可靠性。** 满足吞吐量需求，确保组件间通信可靠，增加可观测性，妥善处理故障，对工件进行版本管理，分发推理，并验证分布式任务已完成。
- **性能效率。** 捕获并提升模型性能，维持可接受的延迟和质量水平，优化计算资源，并改进检索性能。
- **成本优化。** 选择具有成本效益的模型，平衡推理成本与性能，编写简洁的提示词，并优化向量存储和代理工作流。
- **可持续性。** 通过模型效率技术和无服务器架构，尽量减少训练、定制、托管、数据处理和存储所消耗的计算资源。

该透镜将工作划分为六个生命周期阶段：范围界定、模型选择、定制、开发、部署和持续改进。它还强调了模型生产方、提供方和使用方之间在负责任 AI 方面的共同责任。即使提供商发布了安全的基座模型，作为使用方，您仍需对提示词安全、数据访问控制以及在编排层中限制过度代理权负责。

## 实践运作方式

对于财富管理助手而言，一种清晰的架构会将三项业务需求拆分为不同路径，而不是把所有请求都交给代理处理：

1. 投资组合通话记录摘要通过 `bedrock-runtime` 上的 `Converse` API 进行直接推理。
2. 合规手册问答采用 RAG 流水线，借助嵌入和提示词增强，使回答始终基于最新政策。
3. 再平衡执行使用代理，该代理循环地解释请求，并在严格的 IAM 和安全性支柱控制下调用已批准的企业投资组合 API，以防止过度代理权。

对于新应用，AWS 推荐使用 `bedrock-runtime` 端点。以下是针对直接摘要路径、使用 `converse` 操作的 Python `boto3` 实现：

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

使用 `converse` 而非 `invoke_model`，可以在日后更换提供商时保持消息结构统一，同时保留空间，以便在 `content` 块中叠加 RAG 上下文，或在需要多步操作时切换为代理。

:::predict 投资组合摘要可以使用提供的账户数据，而策略问题需要当前手册。哪些路径应使用检索，哪些可以直接推理？
直接推理请求中包含的账户数据并生成摘要。策略问题使用 RAG，让检索到的手册段落为回答提供依据。任何再平衡操作都应置于经授权的工作流之后，因为生成文本本身并不代表已获准更改持仓。
:::

投资组合助手有三项不同工作。策略回答需要当前合规文本，投资组合摘要需要提供的账户数据，再平衡变更会影响客户持仓。直接向模型发出请求可以总结提示中包含的数据，但无法补充缺失的手册，也无法安全地判断何时应调整投资组合。在策略处理路径中加入 Knowledge Base 检索步骤，并将再平衡工作流置于明确授权的应用操作之后，同时进行验证并设置可审计的审批边界。只有请求确实需要多步骤协调时，智能体才有用。

架构评审期间，为每项工作记下输入、真实数据来源、输出和后果。然后使用有代表性且获准使用的示例测量回答质量与延迟。如果检索结果缺失或过时，回答路径应说明这一限制，而不是自信地给出策略结论。如果模型评估表明较简单的模式已达到目标，就不要增加编排。只有在测得的流量证明容量承诺合理后，才预留模型容量。这样，所选 Bedrock 模式就能对应业务需求、运维责任、可靠性和成本。

:::warning 常见误区
- **对单轮任务使用代理。** 当一次直接的 `converse` 调用或 RAG 查询即可解决问题时，循环式编排会增加延迟和词元成本。
- **在尝试 RAG 之前训练自定义模型。** 微调调整的是模型针对任务的行为参数，而非快速变化的事实。当政策或目录经常变化时，请使用 RAG。
- **忽视代理中的过度代理权。** 授予代理对企业 API 的无限制写入权限，违背了安全性支柱。应限定操作范围并校验输入。
- **不必要地自行托管基座模型。** 为通用 FM 推理运行自定义 GPU 服务器，相比 Amazon Bedrock 会增加卓越运营和可持续性方面的开销。
- **在早期原型阶段购买 Provisioned Throughput。** 只有在模型评估和流量规模确认所选模型与词元速率后，才应锁定 Provisioned Throughput。
:::

:::exam-lens 考试重点
- 区分基座模型、RAG（查询、增强提示词、生成）、编排、代理，以及模型定制（使用有标签数据和超参数进行微调）。
- 了解对于新应用，推荐使用 `bedrock-runtime`，它支持 `Converse`、`InvokeModel`、Anthropic `Messages`，以及 OpenAI `Responses` 和 `Chat Completions` API。
- 将生成式 AI 透镜的支柱映射到设计目标：安全性（过度代理权、有害输出、提示词安全）、可靠性（优雅的故障处理、工件版本管理、分布式推理）以及可持续性（无服务器架构、模型效率）。
- 在界定负责任 AI 控制措施的范围时，认识到模型生产方、提供方和使用方之间的共同责任模型。
:::

## 总结

- Amazon Bedrock 通过 `bedrock-runtime` 端点提供对 100 多个 FM 的托管访问，无需管理 GPU 基础设施。
- 将集成模式与任务匹配：自包含提示词使用直接推理，私有或动态知识使用 RAG，循环式企业编排使用代理。
- 将模型定制保留用于借助训练数据调整模型行为；当需要专用词元处理能力时，使用 Provisioned Throughput。
- 在范围界定、模型选择、定制、开发、部署和持续改进的全过程中使用 AWS Well-Architected 生成式 AI 透镜，并牢记提示词、访问和代理控制由使用方负责。
