---
id: aip-l-3.4b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.4
lang: zh-hans
title: 透明性与可解释性：模型卡、水印、引用与人工评估
summary: 使用 SageMaker Model Cards 记录模型局限性，在生成的文本与语音中嵌入水印，展示知识库引用，并组织人工评估作业。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Intended uses of a model
  - Risk rating for model card
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/watermarking.html
  title: Watermarking in Amazon Bedrock
  checked: 2026-12-12
  expect:
  - statistical pattern
  - add the x-openai-watermark header with the value true
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-how-retrieval.html
  title: Retrieving information from data sources using Amazon Bedrock Knowledge Bases
  checked: 2026-12-06
  expect:
  - The RetrieveAndGenerate operation
  - deduplicated source chunks
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human-based model evaluation job
  - custom prompt dataset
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
某企业医疗科技集团正在为临床摘要助手和医疗政策检索门户做上线前的治理审批准备。内部审计人员要求提供一份正式的工件，记录每个模型的预期用途、禁止用途、风险评级、评估指标和注意事项。产品合规部门还询问，生成的文本和合成语音能否携带不可察觉的水印，政策知识库的回答如何证明每项论断由哪些文档片段支持，以及如何在上线前将领域专家组织成一次正式的评估作业。您需要将 SageMaker Model Cards、Amazon Bedrock 水印、知识库检索引用以及人工评估作业结合起来，形成一套连贯的透明性方案。
:::

## 核心知识

### 使用 Amazon SageMaker Model Cards 记录治理信息

Amazon SageMaker Model Cards 提供一份结构化的记录，用于在模型整个生命周期中保存关键的模型细节，以支持治理、审计和负责任 AI 报告。Model Cards 与 SageMaker Model Registry 直接集成，因此团队在注册模型版本时可以附加审计元数据。除审批状态更新之外，对模型卡的每次编辑都会创建一个新的模型卡版本，从而维护不可变的变更历史，并且可以将任何模型卡导出为 PDF，分发给利益相关方。

通过 SageMaker Python SDK 或 API 创建模型卡时，内容需遵循模型卡 JSON 架构（`SageMakerModelCardSchema`），包含六个顶层部分：

- **`model_overview`。** 记录 `model_description`、`model_creator`、`model_artifact` 的 S3 位置、`algorithm_type`、`problem_type` 和 `model_owner`。
- **`intended_uses`。** 记录 `purpose_of_model`、`intended_uses`（适用与不适用的使用场景以及开发假设）、`factors_affecting_model_efficiency`、`risk_rating`（`High`、`Medium`、`Low` 或 `Unknown`），以及 `explanations_for_risk_rating`。
- **`business_details`。** 记录 `business_problem`、`business_stakeholders` 和 `line_of_business`。
- **`training_details`。** 存储 `objective_function`（`Maximize` 或 `Minimize`）、`training_observations`，以及 `training_job_details`（ARN、数据集 S3 路径、容器镜像 URI、指标和超参数）。
- **`evaluation_details`。** 包含评估观察结果、`evaluation_job_arn`、数据集 URI，以及 `metric_groups`（`number`/`string`/`boolean` 简单指标，以及 `linear_graph`、`bar_chart` 和 `matrix` 指标）。您可以将 SageMaker Clarify 或 SageMaker AI Model Monitor 生成的 JSON 评估报告上传至 S3，并提供该 S3 URI，以自动解析指标。
- **`additional_information`。** 包括 `ethical_considerations`、`caveats_and_recommendations`，以及任意的 `custom_details`。

### 通过 Amazon Bedrock 水印实现来源可溯

Amazon Bedrock 中的水印是嵌入 AI 生成内容中的一种不可察觉、可供机器读取的信号：对于文本模型，它是词元选择中的统计模式；对于语音模型，它是音频中嵌入的信号。由模型提供商提供或协助提供的检测工具可以检查内容中是否存在该信号，但不同提供商的行为差异很大：

- **Amazon Nova Sonic 语音模型。** Amazon Nova 2 Sonic 和 Amazon Nova 2.5 Sonic 默认会在所有生成的语音中嵌入一个听不见的水印，且无法禁用。其响应中返回的文本转录内容不带水印。若要检查音频文件中是否存在该水印，请联系您的 AWS 客户团队。
- **Anthropic Claude 文本模型。** 受支持的 Claude 模型（包括 Fable 5 至 5.2、Mythos 5 至 5.2、Haiku 4.5 和 5.5、Opus 4.5 至 5.5，以及 Sonnet 4.5 至 5.5）默认嵌入文本水印，且无法禁用，无需更改请求，也不会改变 API 响应格式。但是，在 Claude 4.5 和 4.6 模型上，若将 `temperature`、`top_p` 或 `top_k` 设置为非默认值，输出将无法可靠地携带水印。符合条件的组织可向 Anthropic 申请检测权限。
- **OpenAI GPT 文本模型。** 受支持的 GPT-5.6 和 GPT-6 模型默认关闭水印。若要启用，请在 `bedrock-runtime` 或 `bedrock-mantle` 端点上的 Responses API 请求中加入 HTTP 标头 `x-openai-watermark: true`。`bedrock-runtime` 上的 Converse 和 InvokeModel 也支持此标头。OpenAI 水印功能在 AWS GovCloud（US）区域不可用；对于不支持该功能的模型（例如 GPT-6 Astra 和 GPT-6.1 Sol），在 Ultrafast `service_tier` 上会返回 HTTP 400。`false` 或不发送标头会使水印保持关闭。发送 `True`、`1` 等值或重复标头会在生成前返回 HTTP 400。

架构师必须向合规团队清楚说明水印的严格局限。水印不是可见的标签或用户通知。检测结果具有概率性（对于短文本尤其不可靠，既可能出现漏检，也可能出现误报），而编辑、改写、翻译、压缩或裁剪可能削弱甚至去除该信号。没有检测到水印并不能证明内容由人类撰写，检测到水印也不能证明是谁生成了内容、内容是否被人编辑过，或其中的事实是否准确。

### Amazon Bedrock 知识库中的来源归因与引用

对于检索增强生成（RAG）工作负载，可解释性取决于向用户展示每个回答背后的确切证据。Amazon Bedrock 知识库提供四种检索 API 操作，分别适用于不同的透明性和编排需求：

- **`Retrieve`。** 查询知识库，并以数组形式返回最相关的源片段或图像，使检索与生成解耦，让您的应用在调用基础模型之前，能够检查、过滤或渲染源段落。
- **`RetrieveAndGenerate`。** 将 `GenerateQuery`（连接结构化数据存储时）、`Retrieve` 和 `InvokeModel` 合并为一次托管的 RAG 调用，生成带有指向具体源片段引用的自然语言回答。当数据源包含视觉元素时，模型会融合这些图像中的信息，并同时为图像提供来源归因。
- **`GenerateQuery`。** 将用户的自然语言问题转换为与所连接结构化数据存储兼容的结构化查询。
- **`AgenticRetrieveStream`。** 使用基础模型将复杂查询分解为子查询，迭代检索知识库中的相关段落，评估其是否充分，并返回去重后的源片段以及用于可观测性的跟踪事件。

`Retrieve` 和 `RetrieveAndGenerate` 都支持将结果通过重排序模型处理，以便在引用或生成之前提高所返回证据的相关性排序。

### Amazon Bedrock 中的人工评估作业

在医疗或法律分诊等敏感领域，自动化指标和 LLM 评判者无法替代领域专家的审查。Amazon Bedrock 支持基于人工的模型评估作业，由指定的人工工作团队依据您控制的提示词对模型输出进行评分。搭建这一工作流程包括：准备专为人工评估定制的提示词数据集，创建并管理人工评估者的工作团队，以及管理评估作业的生命周期（创建、列出、停止和删除操作）。将人工评估结果与 SageMaker Model Cards 结合，可在投入生产之前形成一份端到端的记录，将测试提示词、评审人员的发现和已记录的注意事项关联起来。

## 实践运作方式

当应用需要可验证的治理工件，同时在 `bedrock-runtime` 或 `bedrock-mantle` 上可选择启用 OpenAI 文本水印时，您需要维护一份带版本的模型卡 JSON 载荷（用于 SageMaker Model Registry），并使用准确的 `x-openai-watermark` 标头配置 OpenAI 客户端。以下 Python 脚本构建了一个符合 `SageMakerModelCardSchema` 的有效模型卡字典，并展示了两个端点所文档化的 Responses API 客户端设置：

```python
import json
from openai import OpenAI

# For bedrock-mantle, use /openai/v1 and model ID openai.gpt-5.6-sol.
MODEL_ID = "us.openai.gpt-5.6-sol"  # bedrock-runtime

model_card_content = {
    "model_overview": {
        "model_description": "Clinical policy assistant for internal care teams.",
        "model_creator": "Healthcare Platform AI",
        "algorithm_type": "Retrieval Augmented Foundation Model",
        "model_owner": "Clinical Risk Governance",
    },
    "intended_uses": {
        "purpose_of_model": "Summarize internal clinical policy documents with citations.",
        "intended_uses": "Internal policy lookup by credentialed clinicians.",
        "factors_affecting_model_efficiency": "Performance drops on unindexed local protocols.",
        "risk_rating": "Medium",
        "explanations_for_risk_rating": "Human clinician verifies all citations before care decisions.",
    },
    "additional_information": {
        "ethical_considerations": "Do not use for autonomous diagnosis or billing appeals.",
        "caveats_and_recommendations": "Display Knowledge Base citations alongside every answer.",
    },
}

print("Serialized Model Card JSON:")
print(json.dumps(model_card_content, indent=2))

# Requires OPENAI_BASE_URL (bedrock-runtime or bedrock-mantle endpoint) and OPENAI_API_KEY in environment
client = OpenAI(default_headers={"x-openai-watermark": "true"})
response = client.responses.create(
    model=MODEL_ID,
    input="Write a brief patient handout explaining appointment check-in steps.",
)
print(response.output_text)
```

对于检索门户本身，应调用 `RetrieveAndGenerate`，使每个生成的段落都能链接回具体的 S3 文档片段或图像；当多步骤查询需要显示每个子查询及其检索片段的跟踪事件时，则使用 `AgenticRetrieveStream`。

### 对比 AWS 中的透明性与来源机制

| 机制 | 产生的工件或信号 | 范围与端点 | 主要局限 |
|---|---|---|---|
| SageMaker Model Cards | 带版本的 JSON 记录及 PDF 导出 | SageMaker AI 与 Model Registry | 除审批更新外的编辑会创建新版本 |
| Bedrock 文本与语音水印 | 不可察觉的词元模式或音频信号 | OpenAI Responses API 支持 `bedrock-runtime` 和 `bedrock-mantle`（因提供商而异） | 具有概率性；编辑或短文本会削弱 |
| Knowledge Bases `RetrieveAndGenerate` | 带片段与图像引用的有据回答 | Amazon Bedrock 知识库 | 取决于片段质量与检索相关性 |
| Knowledge Bases `AgenticRetrieveStream` | 去重后的片段与子查询跟踪事件 | Amazon Bedrock 知识库 | 返回的是检索证据与跟踪信息，而非最终回答 |
| Bedrock 人工评估作业 | 领域专家的评估结果 | Amazon Bedrock 模型评估 | 需要自定义提示词数据集和受管理的工作团队 |

:::predict 审核记录显示，一个生成样本带有水印信号，而一个经过编辑的样本没有信号，且两者经过了不同的转换。缺少信号能证明编辑后的样本是由人撰写的吗？
不能。水印检测具有概率性，转换过程也可能移除信号。应将结果记录为有限证据，保留样本历史，并遵循获准的来源追踪和审核流程，不要把信号缺失当作作者身份的证明。
:::

:::warning 常见误区
- **将水印视为可见披露或作者身份证明。** 水印是不可察觉的概率性信号，而非可见通知；编辑、改写或短回答都可能将其抹去，而没有检测到水印也绝不能证明内容由人类创作。
- **标头值无效。** 只发送一个 `x-openai-watermark` 标头。用 `true` 启用水印，用 `false` 关闭。两个 Responses API 端点遇到重复标头或 `True`、`1` 等值时都会返回 HTTP 400。
- **在水印很重要时更改 Claude 4.5 或 4.6 模型的默认采样参数。** 在这些模型上，非默认的 `temperature`、`top_p` 或 `top_k` 值会妨碍水印的可靠嵌入。
- **期望自动获得内置引用时却选择 `Retrieve`。** `Retrieve` 返回的是供自定义流程使用的原始源片段，而 `RetrieveAndGenerate` 会生成附带片段和图像来源归因的回答。
- **编写非正式的 wiki 文档，而非带版本的模型卡。** Wiki 会与已部署的工件产生偏差；SageMaker Model Cards 则将 `intended_uses`、`risk_rating`、Clarify 或 Model Monitor 的 JSON 报告以及注意事项直接绑定到 Model Registry 中不可变的版本上。
:::

:::exam-lens 考试重点
- 掌握 SageMaker Model Card JSON 架构的六个部分、四个 `risk_rating` 枚举值（`High`、`Medium`、`Low`、`Unknown`）、PDF 导出，以及从 S3 自动解析 Clarify 或 Model Monitor 的 JSON 报告。
- 对比各提供商的水印行为：Nova Sonic 语音（默认开启，仅针对音频而非文本转录）、Anthropic Claude 文本（默认开启，在 4.5/4.6 上受非默认采样参数影响），以及 OpenAI GPT 文本（默认关闭，在任一端点的 Responses API 上通过 `x-openai-watermark: true` 选择启用）。
- 区分知识库检索操作：`Retrieve`（原始片段）、`RetrieveAndGenerate`（带片段和图像引用的完整 RAG）、`GenerateQuery`（生成结构化存储查询）以及 `AgenticRetrieveStream`（迭代分解子查询并输出跟踪事件）。
- 认识 Bedrock 中基于人工的模型评估作业，它是将受管理的工作团队与自定义提示词数据集引入模型质量评估的机制。
:::

## 总结

- SageMaker Model Cards 通过不可变版本控制和 Model Registry 集成，标准化治理文档（`intended_uses`、`risk_rating`、训练与评估详情以及注意事项）。
- Amazon Bedrock 水印会在 Nova Sonic 语音、默认开启的 Claude 文本，以及主动选择启用的 OpenAI 文本中嵌入不可察觉的信号，但受制于概率性检测和编辑带来的限制。
- 知识库的 `RetrieveAndGenerate` 为回答附加片段与图像引用，而 `AgenticRetrieveStream` 为分解后的多步检索输出跟踪事件。
- 当领域专家必须评判模型行为时，Amazon Bedrock 的基于人工的模型评估作业会将自定义提示词数据集与受管理的工作团队结合起来。
