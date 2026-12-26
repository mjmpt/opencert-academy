---
id: aip-l-5.1b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-5.1
lang: zh-hans
title: 人工评估、提示词测试与生产变体的在线 A/B 测试
summary: 借助基于人工的评估作业、Prompt management 版本测试以及带有受控流量切换的 SageMaker AI 多变体 A/B 测试，验证生成式 AI 的变更。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-human.html
  title: Creating a model evaluation job that use human workers in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - human workers
  - Manage a work team
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - Create version
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-ab-testing.html
  title: Testing models with production variants
  checked: 2026-12-06
  expect:
  - TargetVariant parameter
  - production variants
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
一个金融咨询团队正在准备两项更新：一是 Amazon Bedrock Prompt management 中面向客户的修订版提示词模板，二是部署在 Amazon SageMaker AI 上的新微调模型。自动评估作业显示出良好的分数，但产品评审人员发现了自动化评估器未能识别的细微语气和格式回归问题。与此同时，平台可靠性工程师拒绝在验证生产延迟和准确性之前，就一次性将 100% 的实时流量切换到新的 SageMaker 模型。您需要结合人工评估、可重复的提示词测试以及受控的多变体 A/B 测试，安全地验证这两项更新。
:::

## 核心知识

### 基于人工的模型评估作业

自动化指标和 LLM 评判者可以加快筛选速度，但它们并不总能捕捉领域细微差别、品牌语调或细致的合规期望。Amazon Bedrock 支持使用人工评估者的模型评估作业，您可以让公司内部员工或行业领域专家审阅输出结果，并给出评分和偏好。

在 Amazon Bedrock 中设置基于人工的评估作业，涉及三个运营环节：

- **工作团队管理。** 在分配任务之前，您需要在 Amazon Bedrock 内创建并管理一个由人工评估者组成的工作团队。
- **自定义提示词数据集。** 人工评估作业使用针对评审人员必须判断的提示词与场景量身定制的自定义提示词数据集。
- **作业生命周期操作。** 作业创建后，您可以列出正在运行或已完成的人工评估作业，在必要时提前停止作业，删除过时的作业，并在 Amazon Bedrock 控制台或 Amazon S3 中查看已完成的结果。

### 在 Amazon Bedrock Prompt management 中测试提示词

在将提示词编辑推向生产环境之前，Amazon Bedrock Prompt management 允许您通过控制台或 API 测试可变的 `Prompt draft`（草稿）和不可变的 `Versions`（版本）。在控制台的 Prompt builder 中，您可以在 `Configurations` 窗格中选择模型，在 `Test variables` 中输入变量值，然后在 `Test window` 窗格中选择 `Run`。请注意，测试变量的值是临时的，保存提示词时不会一并保存。当草稿的表现符合预期时，选择 `Create version`，即可生成用于生产环境的不可变快照。

您还可以通过三种运行时集成路径测试托管的提示词：

- **直接的运行时 API 调用。** 在 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse` 或 `ConverseStream` 的 `modelId` 参数中传入提示词的 ARN（包括版本），并在 `promptVariables`（`{"variable_name": {"text": "value"}}`）中提供变量值。由于 `messages` 和 `system` 存在于提示词模板内部，因此在直接调用提示词时应省略它们。
- **在 `Converse` 和 `ConverseStream` 中使用 Prompt management 的限制。** 在传入托管提示词 ARN 时，您不能同时传入 `additionalModelRequestFields`、`inferenceConfig`、`system` 或 `toolConfig`。您包含的任何 `messages` 都会附加在提示词中已定义的消息之后。如果您传入 `guardrailConfig`，护栏会评估整个提示词，除非您在 `ContentBlock` 中使用 `guardContent` 块，将护栏评估严格限定在这些块之内。
- **流程与智能体。** 在流程中，通过 `CreateFlow` 或 `UpdateFlow` 加入引用 `promptArn` 的 `PromptNode`，并使用 `InvokeFlow` 进行测试。对于智能体，可以在控制台测试窗口中导入提示词及其版本，或在 `InvokeAgent` 的 `inputText` 中传入提示词文本。

### 借助 SageMaker AI 生产变体进行在线 A/B 测试

离线测试无法衡量真实的生产流量模式、真实负载下的延迟，以及用户行为。在 Amazon SageMaker AI 上托管模型时，多变体端点允许您在单个端点之后部署多个 `production_variant` 配置，每个配置都引用其自身的模型工件、容器镜像、实例类型和初始实例数量。

SageMaker AI 在验证阶段支持两种路由请求的方式：

- **按权重分配流量。** 在端点配置（`create_endpoint_config` 或 `endpoint_from_production_variants`）中为每个变体分配 `initial_weight`。若将 `Variant1` 和 `Variant2` 都设为 `initial_weight=1`，则传入请求会按 50/50 的比例分配（各占 `1/2`）。
- **直接指定变体。** 在 `InvokeEndpoint` 调用中指定 `TargetVariant`，可强制将该请求发送至特定变体，覆盖随机的流量分配。这使 QA 测试套件或内部金丝雀客户端能够先测试 `Variant2`，然后再向普通用户开放。

每条推理响应都会标明为其提供服务的变体，SageMaker AI 还会按变体输出 `Latency` 和 `Invocations` 等 CloudWatch 指标。在比较 `Variant1` 与 `Variant2` 的业务指标和 ML 指标（例如准确率、精确率、召回率、F1 分数以及 ROC/AUC）之后，您可以使用 `UpdateEndpointWeightsAndCapacities` 逐步切换流量（例如从 50/50 调整为 25/75，最终为 0/100），而无需重新创建或中断端点。当 `Variant2` 干净利落地处理 100% 的流量之后，您即可安全地更新端点并删除 `Variant1`。

### 跨版本的回归测试与质量门禁

生产环境中的生成式 AI 流水线，在发布前应将不可变的工件与可重复的检查结合起来。通过使用 `Create version` 冻结提示词编辑，针对 `Converse` 使用固定的 `promptVariables` 运行自动化测试套件，将细微的边缘情况交由基于人工的评估工作团队处理，并通过 `TargetVariant` 冒烟测试以及加权的 `UpdateEndpointWeightsAndCapacities` 切换，对 SageMaker 的实时发布进行把关，团队便能在每次发布中执行一致的质量门禁。

| 验证机制 | 目标工件 | 流量或数据集 | 关键控制参数或操作 |
|---|---|---|---|
| Prompt management 控制台测试 | `Prompt draft` 或 `Versions` | 临时的 `Test variables` | `Run` 通过后执行 `Create version` |
| Prompt management `Converse` 测试 | 托管提示词 ARN（`prompt/ID:VERSION`） | 自动化的 `promptVariables` 套件 | 将 `modelId` 设为提示词 ARN，并提供 `promptVariables` |
| 基于人工的模型评估 | 领域任务上的模型输出 | 包含工作团队的自定义提示词数据集 | 管理工作团队，创建/列出/停止/删除作业 |
| SageMaker `TargetVariant` 路由 | 实时端点上的特定模型变体 | 隔离测试或金丝雀请求 | `InvokeEndpoint` 中的 `TargetVariant` |
| SageMaker 加权 A/B 发布 | 多个 `production_variant` 候选 | 实时生产流量百分比 | `UpdateEndpointWeightsAndCapacities` |

## 实践运作方式

发布工作流首先使用 `bedrock-runtime` 验证版本化的提示词，然后直接通过 `TargetVariant` 验证新的 SageMaker 模型变体，最后再借助 `update_endpoint_weights_and_capacities` 切换实时生产流量的权重：

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")
sm_runtime = boto3.client("sagemaker-runtime", region_name="us-east-1")
sm = boto3.client("sagemaker", region_name="us-east-1")

prompt_resp = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:VERSION",
    promptVariables={
        "customer_tier": {"text": "enterprise"},
        "topic": {"text": "portfolio rebalance"},
    },
)
print("Prompt test output:", prompt_resp["output"]["message"]["content"][0]["text"])

endpoint_name = "advisory-model-ab-endpoint"
variant_resp = sm_runtime.invoke_endpoint(
    EndpointName=endpoint_name,
    ContentType="text/csv",
    Body="0.42,1.18,3.05",
    TargetVariant="Variant2",
)
print("Targeted variant:", variant_resp["InvokedProductionVariant"])

sm.update_endpoint_weights_and_capacities(
    EndpointName=endpoint_name,
    DesiredWeightsAndCapacities=[
        {"VariantName": "Variant1", "DesiredWeight": 25},
        {"VariantName": "Variant2", "DesiredWeight": 75},
    ],
)
```

在执行权重更新之前，团队会在 CloudWatch 中检查每个变体的 `Invocations` 和 `Latency`，并与其准确率和 F1 指标一并查看。当 `Variant2` 在 75% 的流量下表现优于 `Variant1` 时，他们会再次调用 `update_endpoint_weights_and_capacities`，将权重设为 `0` 和 `1`，把 100% 的请求路由到 `Variant2`，然后再移除 `Variant1`。

:::predict 新的生产候选版本提高了提示评估得分，但审核人员反映某个反复出现的支持案例答复变差。流量切换前，发布负责人应怎么做？
用相同的代表性支持案例测试当前版本和候选版本，审核人工评分和失败示例，并在弄清回归原因前暂停流量切换。总体得分不能证明具体案例仍然符合要求。
:::

```oca-lab
{
  "id": "aip-c01-eval-review-001",
  "type": "branch",
  "title": "审核评估回归问题",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "仅检索运行找到了相关支持段落，但生成答案的依据性不足。审核人员接下来应检查什么？",
      "choices": [
        {
          "label": "将生成的答案与检索到的段落进行比较，并检查生成设置。",
          "verdict": "best",
          "outcome": "审核聚焦于出现回归问题的阶段。",
          "explain": "检索结果相关，因此下一项有用检查是确认答案如何使用上下文。",
          "next": "second"
        },
        {
          "label": "在不审核答案的情况下增加检索结果数量。",
          "verdict": "avoid",
          "outcome": "依据性不足的问题仍未得到解释。",
          "explain": "现有证据已表明检索到了相关段落。"
        }
      ]
    },
    "second": {
      "prompt": "候选版本的总体得分更高，但人工审核人员发现某个反复出现的支持案例答复变差。安全的发布决策是什么？",
      "choices": [
        {
          "label": "因为总体得分提高了，所以切换流量。",
          "verdict": "avoid",
          "outcome": "特定案例的回归问题可能影响用户。",
          "explain": "总体得分无法消除已知的重复性失败。"
        },
        {
          "label": "暂停切换，并用该支持案例比较两个版本。",
          "verdict": "best",
          "outcome": "发布决策依据的是针对已报告回归问题的证据。",
          "explain": "更改流量前，先审核有代表性的案例和人工评分。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **以为控制台中的 `Test variables` 会随提示词一起保存。** Prompt management 中的测试变量值是临时的，保存时即会消失；应将回归测试的输入存放在测试套件代码中。
- **在 `Converse` 中将 `inferenceConfig` 或 `system` 与托管提示词 ARN 一起传入。** 当 `modelId` 为 Prompt management ARN 时，Amazon Bedrock 会拒绝 `additionalModelRequestFields`、`inferenceConfig`、`system` 和 `toolConfig`。
- **误解托管提示词上 `guardrailConfig` 的作用范围。** 传入 `guardrailConfig` 会将护栏应用于整个提示词，除非您使用 `guardContent` 块将其限定到特定的 `ContentBlock` 条目。
- **在 A/B 切换期间修改端点配置，而非权重。** 应使用 `UpdateEndpointWeightsAndCapacities` 在线调整流量百分比，而无需重新创建端点。
- **以为 `TargetVariant` 会遵循端点的权重分配。** 在 `InvokeEndpoint` 中传入 `TargetVariant` 会覆盖随机的流量分配，并将该次调用仅路由至指定的变体。
:::

:::exam-lens 考试重点
- 了解基于人工的模型评估作业何时能对自动化指标形成补充，并且它们需要受管理的工作团队和自定义提示词数据集。
- 记住如何通过 `Converse` 调用 Prompt management 提示词（将 `modelId` 设为提示词 ARN，并提供 `promptVariables` 映射），以及四个被禁止的请求字段（`additionalModelRequestFields`、`inferenceConfig`、`system`、`toolConfig`）。
- 理解 SageMaker AI 多变体 A/B 测试：相等的 `initial_weight` 会均匀分配流量，`TargetVariant` 会在直接调用时覆盖加权路由，而 `UpdateEndpointWeightsAndCapacities` 可在端点无停机的情况下在线切换流量（例如 50/50 → 25/75 → 0/100）。
- 知道在退役旧变体之前，如何借助 CloudWatch 中按变体划分的 `Latency` 和 `Invocations` 来确认流量分布和性能。
:::

## 总结

- Amazon Bedrock 中基于人工的模型评估作业，在需要专家人工判断时会使用受管理的工作团队和自定义提示词数据集。
- Prompt management 允许您使用临时变量测试草稿，通过 `Create version` 固化不可变版本，并通过 `Converse`、流程（`PromptNode`）或 `InvokeAgent` 调用各个版本。
- 在 `Converse` 中调用托管提示词时，需省略 `system`、`inferenceConfig`、`toolConfig` 和 `additionalModelRequestFields`，但可以附加额外的 `messages`。
- SageMaker AI 生产变体借助初始流量权重、`TargetVariant` 覆盖、CloudWatch 按变体划分的指标以及实时的 `UpdateEndpointWeightsAndCapacities` 切换，实现零停机的 A/B 测试。
