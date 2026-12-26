---
id: aip-l-1.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: zh-hans
title: 选择基础模型、生命周期规划、评估与提示词路由
summary: 借助生命周期状态、评估作业和智能提示词路由比较并选择 Amazon Bedrock 基础模型，以优化质量与成本。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-lifecycle.html
  title: Model lifecycle
  checked: 2026-12-06
  expect:
  - GetFoundationModel
  - 15 days of inactivity
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-routing.html
  title: Understanding intelligent prompt routing in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - response quality difference
  - CreatePromptRouter
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - judge model
  - built-in dataset
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/models-supported.html
  title: Supported foundation models in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - models at a glance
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
一家软件即服务（SaaS）团队运行着一条文档分诊流水线，目前所有提示词都发送至 `us-east-1` 中的单一旗舰基础模型。上个季度，一个旧版模型进入弃用阶段，而产品团队收到的准备时间很短；与此同时，随着简单分类流量增长，月度推理账单翻了一番。首席架构师需要建立正式的选型流程：跟踪区域与功能可用性，自动化生命周期检查，严格评估候选模型，并在不牺牲回答质量的前提下，将较简单的提示词路由至成本更低的模型。
:::

## 核心知识

### 检查模型支持、功能与区域可用性

在选择基础模型之前，请核实三项基本约束：支持的区域、支持的模态，以及功能兼容性（例如流式传输、定制或提示词路由）。在 Amazon Bedrock 文档中，模型 ID、支持的区域、模态、推理参数以及功能支持的详细信息都汇总在“模型概览”（models at a glance）参考页中。

以编程方式查看时，您可以使用 `ListFoundationModels` 和 `GetFoundationModel` API 检查可用模型及其元数据。在将模型 ID 写入生产配置之前，请始终查阅模型卡，了解特定于提供商的能力和生命周期承诺。

### 模型生命周期状态与迁移规划

凡于 2026 年 9 月 7 日或之后在 Amazon Bedrock 上推出的每个基础模型，都遵循三状态生命周期。该生命周期会在控制台中显示，并通过 `GetFoundationModel` 和 `ListFoundationModels` 返回的 `modelLifecycle` 字段公开：

- **Active（活跃）。** 提供商正在积极支持该版本。所有新工作负载都应使用 Active 模型。
- **Legacy（旧版）。** 该模型已计划退役。模型卡会注明“最早 EOL 日期”，以及 Legacy 通知期，通常为 6 个月（大多数模型）或 45 天。进入 Legacy 后，新客户无法采用该模型；现有客户若连续 15 天未使用，可能会失去访问权限；并且您无法在该模型上创建新的预置吞吐量端点或新的微调作业。如果您在模型进入 Legacy 之前对其进行了定制，仍可继续使用现有的按需或预置吞吐量端点，并可为按需推理创建新的自定义模型部署。
- **End-of-Life（EOL，停止服务）。** 该模型将从所有 AWS 区域中移除，除非您与提供商另有私下约定，否则请求都会失败。迁移不会自动进行。

Bedrock 的生命周期日期专属于 AWS，可能与 Anthropic 或 Cohere 等提供商直接公布的日期不同；只有 Amazon Bedrock 模型卡上的日期才适用于 Bedrock 的使用。另请注意，GPT-6.1 Sol 遵循 OpenAI 自身的弃用通知期和生命周期条款，没有单独的 Bedrock 最短可用性日期。

### 使用 Amazon Bedrock 评估比较模型

选择候选模型时，需要基于您的任务进行实证测试，而非凭猜测。Amazon Bedrock 提供四种评估模式，涵盖基础模型、Marketplace 模型、定制 FM、导入的 FM、提示词路由器以及带预置吞吐量的模型：

- **程序化自动评估。** 使用可用的内置数据集或针对任务定制的自有提示词数据集，计算语义稳健性等指标。
- **评判模型评估。** 使用第二个 LLM 作为评判模型，快速为回答打分，并为每个分数提供书面说明。
- **人工评估。** 当需要判断细微差别或领域专业判断时，将输出提交给内部员工或行业领域专家，以收集评分和偏好。
- **使用 LLM 的 RAG 评估。** 通过提供与标准答案段落和答案配对的查询，衡量知识库或外部 RAG 数据源的检索相关性与回答生成质量。

|| 评估或选型工具 | 主要用途 | 所需输入 | 最佳使用场景 |
||---|---|---|---|
|| 程序化评估 | 计算准确性和稳健性分数 | 内置数据集或自定义提示词数据集 | 对候选 FM 进行快速回归检查 |
|| LLM 作为评判的评估 | 带说明的自动化质量评分 | 提示词数据集与评判模型 | 在无人工瓶颈的情况下扩展定性评分 |
|| 人工评估 | 领域专家的评分与偏好 | 提示词与工作人员团队 | 语气、安全性和高风险领域的细微判断 |
|| RAG 评估 | 检索与生成的一致性 | 查询，加上标准答案文本和答案 | 验证知识库的端到端质量 |
|| 智能提示词路由 | 按请求动态进行质量/成本路由 | 同一系列中的恰好两个模型 | 混合了简单与复杂英文提示词的场景 |

### 面向质量与成本的智能提示词路由

当传入流量同时包含简单和复杂请求时，对所有请求都调用一个昂贵的模型会浪费预算。Amazon Bedrock 智能提示词路由提供一个无服务器的单一端点，它会预测每个请求的回答质量，并在同一模型系列中的两个基础模型之间进行路由。

您可以从开箱即用的默认提示词路由器开始（根据区域不同，它们会使用部分 Amazon Nova 和 Meta Llama 模型），也可以使用 `CreatePromptRouter`、`GetPromptRouter`、`ListPromptRouters` 和 `DeletePromptRouter` 构建配置好的提示词路由器。配置好的路由器需要来自同一系列的恰好两个模型：一个可靠的基线**备用模型（fallback model）**，以及另一个用于提升准确性或降低成本的模型。您需要定义一个名为**回答质量差异（response quality difference）**的路由标准。例如，若 Amazon Nova Lite 为备用模型，并将回答质量差异设为 10%，则只有当 Nova Pro 的预测质量超过 Nova Lite 10% 以上时，路由器才会将提示词发送至 Amazon Nova Pro。

提示词路由器既支持单区域模型 ARN，也支持跨区域推理配置文件前缀（例如 `us.` 或 `apac`）。不过，请注意文档中记录的三项限制：智能提示词路由仅针对英文提示词进行了优化；它无法根据您应用的特定性能数据调整路由决策；路由效果取决于初始训练数据，因此对于专业领域，应始终在 Playground 中测试并完成评估，然后再投入生产部署。

## 实践运作方式

SaaS 团队实施两项控制措施：在采用任何模型之前检查 `modelLifecycle`；并在 `us-east-1` 中创建一个配置好的提示词路由器，将 Amazon Nova Lite（`amazon.nova-lite-v1:0`）作为备用模型，与 Amazon Nova Pro（`amazon.nova-pro-v1:0`）配对，用于处理复杂的分诊提示词。

首先，使用 AWS CLI 检查模型生命周期状态：

```bash
aws bedrock list-foundation-models \
  --region us-east-1 \
  --query "modelSummaries[*].{id:modelId,lifecycle:modelLifecycle.status}"
```

接着，使用 `create-prompt-router` CLI 命令创建配置好的提示词路由器，设置 `responseQualityDifference` 并指定 Amazon Nova 系列中的两个模型：

```bash
aws bedrock create-prompt-router \
  --region us-east-1 \
  --prompt-router-name saas-triage-router \
  --models '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-pro-v1:0"}]' \
  --fallback-model '[{"modelArn": "arn:aws:bedrock:us-east-1::foundation-model/amazon.nova-lite-v1:0"}]' \
  --routing-criteria '{"responseQualityDifference": 0.5}'
```

创建路由器之后，在 Playground 中测试示例分诊提示词，并将提示词路由器本身作为目标提交到 Bedrock 模型评估作业中。推理响应元数据会报告每个提示词由哪个模型处理，因此团队可以根据实测质量和成本调整 `responseQualityDifference`。

:::predict 两个候选模型都符合延迟目标，但其中一个在团队评审过的支持案例中评估结果更好。在路由流量之前，团队应做什么？
确认评估案例能代表工作负载和必要的响应行为，然后在相同条件下比较成本与质量。只有当受支持的模型选项及观察到的质量差异符合应用验收标准时，才配置路由，并记录经过测试的回退方案。
:::

评估集应能代表应用必须做出的决策，而不能只包含有利于某个候选模型的提示。对于每个案例，保留输入、预期行为、评分标准以及任何安全或格式要求。使用同一组案例比较候选模型。如果模型漏掉必需的回答条件，平均成本更低也不算胜出；如果模型只在小型集合中得分较高，也不能证明它能处理未覆盖的请求。在根据结果选择模型之前，让领域评审人员解决含糊的评分标准。

生命周期规划应与评估同步进行。记录应用所依赖的模型标识符和生命周期状态，并指定负责人审查通知、测试替换路径。Prompt routing 可以根据已配置的路由行为在受支持的模型间发送请求，但团队仍需测量质量差异和成本表现是否适合自身工作负载。明确回退行为。如果路由到的模型无法处理请求，应用应报告受控失败或使用经过评审的替代方案，而不是悄悄改变预期的响应契约。

:::warning 常见误区
- **假定 Amazon Bedrock 会自动迁移 EOL 模型。** 模型过了 EOL 日期后，会从所有 AWS 区域中移除，在您将工作负载更新为 Active 模型之前，API 调用都会失败。
- **依赖外部提供商的弃用日历。** 提供商的公告可能与 Amazon Bedrock 模型卡不一致；应跟踪 Bedrock 模型卡和 `modelLifecycle` 字段。
- **对处于 Legacy 状态的模型尝试新的微调或 Provisioned Throughput。** 模型一旦进入 Legacy，两者均会被阻止，而且不活跃的账户可能在 15 天后失去访问权限。
- **未经测试就将智能提示词路由用于非英文或高度专业化的流量。** 提示词路由仅针对英文提示词进行了优化，且无法根据您的应用遥测数据动态调整。
- **在提示词路由器中混用不同系列的模型。** 配置好的提示词路由器要求恰好两个模型来自同一模型系列。
:::

:::exam-lens 考试重点
- 掌握三种 `modelLifecycle` 状态（`Active`、`Legacy`、`EOL`）、6 个月和 45 天的 Legacy 期限、15 天不活跃规则，以及对于已定制的 Legacy 模型仍被允许的操作。
- 将评估模式与需求匹配：内置或自定义数据集用于程序化指标，第二个 LLM 作为评判模型用于带评分说明的评估，人工工作人员用于专家判断，标准答案数据集用于 RAG 评估。
- 理解 `CreatePromptRouter` 的机制：备用模型基线、`responseQualityDifference` 阈值、单区域与跨区域配置文件的支持情况，以及两个模型须属同一系列的规则。
- 记住，`GetFoundationModel` 和 `ListFoundationModels` 以编程方式公开生命周期状态，而“模型概览”列出了区域、模态和功能支持情况。
:::

## 总结

- 在选择模型之前，通过“模型概览”以及 `GetFoundationModel` 或 `ListFoundationModels` 核实区域可用性、模态和功能支持。
- 监控 `modelLifecycle` 字段和模型卡，在 EOL 日期之前迁移离开 Legacy 模型，并避免 15 天不活跃的截止规则。
- 使用 Amazon Bedrock 的程序化评估、LLM 作为评判的评估、人工评估和 RAG 评估，客观比较候选模型和提示词路由器。
- 使用默认或配置好的智能提示词路由器（`CreatePromptRouter`），借助备用模型和 `responseQualityDifference`，在同一模型系列内动态路由英文请求。
