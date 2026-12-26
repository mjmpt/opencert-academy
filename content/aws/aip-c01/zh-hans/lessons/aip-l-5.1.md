---
id: aip-l-5.1
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: zh-hans
title: 评估模型与 RAG：自动作业、LLM 作为评判者与知识库评估
summary: 在 Amazon Bedrock 中设计系统化的评估流水线，涵盖程序化模型评估、LLM 作为评判者的评分、RAG 评估以及 S3 评估报告。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - semantic robustness
  - Programmatic model evaluation jobs
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-automatic.html
  title: Creating an automatic model evaluation job in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - automatic model evaluation job
  - prompt datasets
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-judge.html
  title: Evaluate model performance using another LLM as a judge
  checked: 2026-12-06
  expect:
  - generator model
  - evaluator model
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate the performance of RAG sources using Amazon Bedrock evaluations
  checked: 2026-12-06
  expect:
  - Retrieve only
  - Retrieve and generate
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-evaluation-report.html
  title: Review model evaluation job reports and metrics in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model evaluation home page
  - Amazon S3 bucket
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
一个合规工程团队计划同时升级驱动内部政策助手的基础模型和检索后端。利益相关方对临时的抽查不满意，因为人工演示无法说明错误回答究竟是源于检索到的段落不相关，还是模型的综合能力较弱。此外，团队希望将一个 Amazon Bedrock 基础模型与一个定制模型，以及一个运行在 Bedrock 之外的外部模型进行比较，并将可供审计的报告存档，以便治理审查。您需要选择合适的 Amazon Bedrock 评估工作流，客观地对这些模型和 RAG 流水线进行基准测试。
:::

## 核心知识

### 程序化模型评估作业

Amazon Bedrock 评估提供结构化的工作流，用于评估模型，以及在 Amazon Bedrock 内外运行的检索增强生成（RAG）数据源。程序化（自动）模型评估作业可以快速针对某项任务计算分数，使您无需人工标注即可对候选模型进行基准测试。您可以基于内置数据集运行自动评估，也可以提供针对您所在领域定制的提示词数据集，并测量语义稳健性等计算所得的属性。

Amazon Bedrock 的评估作业支持六类模型：

- Amazon Bedrock 上托管的**基础模型**。
- **Amazon Bedrock Marketplace 模型**。
- **定制基础模型**（例如经过微调的模型）。
- **导入的基础模型**。
- 用于智能路由配置的**提示词路由器**。
- **带有预配吞吐量的模型**。

由于自动作业会针对固定的提示词数据集计算可重复的分数，因此它们适用于早期候选模型筛选、提示词或模型更新后的回归检查，以及在成本与质量之间进行的多模型并排比较。

### LLM 作为评判者的评估

当僵化的字符串指标无法判断开放式回答的质量时，使用评判模型的模型评估作业会将**生成模型**与**评估模型**（第二个 LLM）配对。您在数据集中提供提示词，生成模型产生回答，评估模型则为每一组提示词-回答对打分，并为分数撰写自然语言解释。

有两种架构选项，使 LLM 作为评判者能够灵活适用于混合环境：

- **无需重新运行推理即可评估外部模型。** 您不必选择 Amazon Bedrock 生成模型，而是可以在提示词数据集中提供非 Amazon Bedrock 模型的推理响应数据。当提供了响应数据时，Amazon Bedrock 会跳过模型调用步骤，直接将您的回答发送给评估模型。
- **通过 CLI 和 API 支持 OpenAI Responses API。** 在 `bedrock-mantle` 端点上通过 OpenAI Responses API 调用的生成模型，可以通过 AWS CLI 和 Amazon Bedrock API 用于评估作业，但 Amazon Bedrock 控制台不支持选择这些模型。

您可以选择 Amazon Bedrock 的内置指标（每个指标都由专门的评估提示词支撑），也可以定义符合您业务规则的自定义指标。支持的评估模型包括：Amazon Nova（例如 `amazon.nova-pro-v1:0`、`amazon.nova-micro-v1:0`、`amazon.nova-premier-v1:0`、`amazon.nova-2-lite-v1:0`）；Anthropic Claude（包括 Claude 3.5、3.7、Haiku、Sonnet 4/4.5/4.6 以及 Opus 4.5/4.6/4.7/4.8）；Meta Llama（`meta.llama3-1-70b-instruct-v1:0`、`meta.llama3-3-70b-instruct-v1:0`）；Mistral Large（`mistral.mistral-large-2402-v1:0`、`mistral.mistral-large-2407-v1:0`）；以及 OpenAI GPT（`openai.gpt-5.4`、`openai.gpt-5.5`），同时也支持跨区域推理配置文件。请注意，内置评估模型列表与自定义评估模型列表略有不同（例如，`mistral.mistral-large-2407-v1:0` 和 `meta.llama3-3-70b-instruct-v1:0` 出现在自定义指标的评估模型列表中）。在控制台中，指标摘要卡片会显示一个分数直方图，并附带数据集中前五个提示词的解释；完整报告则保存在 S3 中。

### RAG 评估：仅检索与检索并生成

如果只在最终答案上评估整个 RAG 助手，就无法看出故障是发生在向量检索阶段还是文本生成阶段。Amazon Bedrock RAG 评估使用 LLM 为 Amazon Bedrock 知识库以及外部 RAG 数据源计算指标（同样可以通过提供您自己的推理响应数据来实现）。您的评估数据集应提供用户查询及其对应的真实标注（ground truth），即预期检索到的文本和预期的回答，使评估模型能够依据已知答案衡量一致性。

Bedrock 支持两种不同的 RAG 评估模式：

- **仅检索。** 仅根据预期检索文本，评估您的 Amazon Bedrock 知识库或外部 RAG 数据源返回的段落。当您在调整分块、嵌入、k-NN 参数或重排序时，适合采用此模式，无需为生成 FM 的行为付费，也不会将其与检索效果混为一谈。
- **检索并生成。** 同时评估检索到的段落以及响应生成模型（或您外部 RAG 的响应数据）生成的摘要。在发布前可采用此模式，以验证端到端的有据性、实用性以及模型与检索之间的协同效果。

### 查看评估报告与指标

评估作业完成后，其在模型评估主页的“模型评估”表格中状态变为 `Ready`，此时您可以直接在 Amazon Bedrock 控制台中查看分数和解释，也可以从创建作业时指定的 Amazon S3 存储桶下载完整的输出工件。将完整的评估报告保存在 S3 中，可以支持自动化的质量门禁、跨模型版本的历史比较，以及面向利益相关方的质量、延迟和令牌效率报告。

| 评估模式 | 评估对象 | 所需的关键输入 | 最适用的情况 |
|---|---|---|---|
| 程序化自动评估 | 内置或自定义数据集上的单个模型 | 内置或自定义提示词数据集 | 快速的基线筛选与语义稳健性检查 |
| LLM 作为评判者（内置指标） | 由评判 LLM 评分的生成回答 | 提示词数据集（可选加上外部回答） | 依据标准准则为开放式回答评分 |
| LLM 作为评判者（自定义指标） | 依据领域评分标准的生成回答 | 提示词数据集与自定义指标定义 | 执行专门的业务或合规评分标准 |
| RAG 评估（仅检索） | 知识库或外部检索器的分块 | 查询以及真实标注的预期检索文本 | 将检索质量与 FM 生成隔离开来 |
| RAG 评估（检索并生成） | 检索到的分块加上生成的摘要 | 查询、真实标注文本以及预期回答 | 验证完整的端到端 RAG 准确性 |

## 实践运作方式

在启动 Bedrock RAG 与 LLM 作为评判者的评估套件之前，合规团队会编写一个 Python 脚本，用于验证他们的真实标注数据集，并使用受支持的模型标识符准备候选的生成-评估配对，然后再将数据集上传至 Amazon S3：

```python
import json

SUPPORTED_BUILT_IN_JUDGES = {
    "amazon.nova-pro-v1:0",
    "anthropic.claude-sonnet-4-20250514-v1:0",
    "meta.llama3-1-70b-instruct-v1:0",
}

def build_rag_eval_record(query, expected_contexts, expected_answer, external_response=None):
    if not query or not expected_contexts or not expected_answer:
        raise ValueError("RAG evaluation requires query, expected contexts, and expected answer.")
    record = {
        "query": query,
        "groundTruthContexts": expected_contexts,
        "groundTruthAnswer": expected_answer,
    }
    if external_response is not None:
        record["externalModelResponse"] = external_response
    return record

def validate_judge_selection(generator_id, evaluator_id):
    if generator_id == evaluator_id:
        raise ValueError("Select two different models for generator and evaluator.")
    if evaluator_id not in SUPPORTED_BUILT_IN_JUDGES:
        raise ValueError(f"Unsupported judge model: {evaluator_id}")
    return {"generator": generator_id, "evaluator": evaluator_id}

sample = build_rag_eval_record(
    query="What is the retention window for audit logs?",
    expected_contexts=["Audit logs must be retained for seven years in immutable storage."],
    expected_answer="Audit logs are retained for seven years in immutable storage.",
)
pair = validate_judge_selection(
    generator_id="amazon.nova-2-lite-v1:0",
    evaluator_id="anthropic.claude-sonnet-4-20250514-v1:0",
)
print(json.dumps({"pair": pair, "sample": sample}, indent=2))
```

团队首先运行一次**仅检索**评估，以比较两种知识库配置，并依据 `groundTruthContexts` 确认检索的一致性。在锁定得分更高的检索器之后，他们针对 Bedrock 的生成模型候选运行**检索并生成**评估，并对外部模型预先采集的回答运行 LLM 作为评判者的作业。在控制台中，他们会查看指标摘要卡片上的直方图和前五条提示词的解释；待作业状态变为 `Ready` 后，再下载完整的 S3 报告，以选出分数与成本平衡最佳的模型。

:::predict RAG 评估的仅检索相关性得分很高，但检索并生成的运行结果缺乏依据性。审核人员应先检查哪个阶段？
对照检索到的段落审核生成的答案，并检查生成配置。检索相关性表明有用的上下文已送达，而依据性不足则指向响应对该上下文的使用方式。定位回归问题时，应将两个评估阶段分开检查。
:::

:::warning 常见误区
- **在调试错误回答时只运行端到端 RAG 评估。** 跳过仅检索作业，就无法判断错误是源于缺失的检索分块，还是生成模型产生的幻觉。
- **RAG 评估数据集中遗漏真实标注。** RAG 评估需要预期检索文本和预期回答，评估模型才能验证一致性。
- **期望控制台显示每条提示词的解释。** 指标摘要卡片仅显示数据集中前五条提示词的解释；完整结果请从 Amazon S3 获取。
- **试图在 Bedrock 控制台中选择 OpenAI Responses API 生成模型。** 通过 `bedrock-mantle` 上的 OpenAI Responses API 调用的模型，仅能通过 AWS CLI 和 Bedrock API 用于评估作业。
- **对外部模型进行不必要的重复调用。** 在评估非 Bedrock 模型时，应将其推理响应数据包含在提示词数据集中，使 Bedrock 跳过模型调用并直接进行评估。
:::

:::exam-lens 考试重点
- 区分自动模型评估（内置或自定义提示词数据集，以及语义稳健性等指标）与 LLM 作为评判者（两个模型：生成模型与评估模型，内置指标与自定义指标，控制台直方图加前五条解释与完整 S3 报告）。
- 了解如何通过提供您自己的推理响应数据来评估非 Bedrock 模型和外部 RAG 数据源，使 Bedrock 跳过模型调用。
- 知道何时选择仅检索或检索并生成的 RAG 评估，以及对真实标注的要求。
- 记住可作为生成模型使用的六类 Bedrock 模型类型，以及作业状态为 `Ready` 后完整的评估输出存放的位置。
:::

## 总结

- Amazon Bedrock 评估可对 Bedrock 模型、定制或导入的模型、提示词路由器、带预配吞吐量的模型、知识库以及外部模型或 RAG 数据源进行基准测试。
- 程序化评估作业使用内置或自定义提示词数据集计算语义稳健性等指标。
- LLM 作为评判者将生成模型（或提供的外部回答数据）与受支持的评估模型配对，在内置或自定义指标下返回分数与解释。
- RAG 评估分为**仅检索**（针对预期文本隔离分块检索）与**检索并生成**（评估完整的端到端回答）两种。
- 作业达到 `Ready` 后，摘要直方图和前五条解释会显示在控制台中，而完整报告则保存在您的 Amazon S3 存储桶中。
