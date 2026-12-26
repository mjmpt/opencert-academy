---
id: aip-l-2.2
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: zh-hans
title: 基础模型部署选项与 Bedrock 服务层级
summary: 在 Amazon Bedrock 端点、按需推理、预置吞吐量、自定义模型部署、服务层级与 SageMaker AI 实时端点之间做出选择。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/endpoints.html
  title: Inference endpoints supported by Amazon Bedrock
  checked: 2026-12-06
  expect:
  - underlying Mantle inference engine
  - Cross-region inference
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prov-throughput.html
  title: Increase model invocation capacity with Provisioned Throughput in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Model Units
  - commitment term
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/deploy-custom-model-on-demand.html
  title: Deploy a custom model for on-demand inference
  checked: 2026-12-06
  expect:
  - CreateCustomModelDeployment API operation
  - custom model deployment
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/realtime-endpoints.html
  title: Real-time inference
  checked: 2026-12-06
  expect:
  - interactive, low latency requirements
  - enhanced metrics for inference endpoints
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/service-tiers-inference.html
  title: Service tiers for optimizing performance and cost
  checked: 2026-12-06
  expect:
  - Reserved, Priority, Standard, and Flex
  - Priority tier requests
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
一个企业工程团队在同一季度启动三个生成式 AI 工作负载：一个面向客户、有严格延迟目标的支持助手；一个基于微调 Amazon Nova Pro 模型、白天流量呈突发性的内部工单路由系统；以及一个需要自定义 GPU 分区和容器级监控的专有开放权重模型。若将所有工作负载都放在标准按需调用上，早高峰期间会出现限流；而为间歇性工作负载购买固定容量，又会浪费预算。架构师必须为每个工作负载选择合适的 Bedrock 端点、容量模式、服务层级或 SageMaker AI 托管选项。
:::

## 核心知识

### 在 bedrock-runtime 与 bedrock-mantle 端点之间做出选择

Amazon Bedrock 提供两个推理端点：`bedrock-runtime.{region}.amazonaws.com` 和 `bedrock-mantle.{region}.api.aws`。两者都运行在**底层 Mantle 推理引擎**上，并且对同一模型收取相同的按令牌价格，因此您应根据所需的 API 和运营功能进行选择，而不是根据成本。您甚至可以在同一个应用程序中针对不同用例调用这两个端点。

在您需要以下功能时，请使用 **`bedrock-runtime`**（大多数新工作负载的推荐默认选项）：

- Bedrock 原生的 `InvokeModel`、`Converse` 和 `ConverseStream` API，以及兼容 OpenAI 的 Chat Completions 和 Responses API（通过 `/openai/v1` 路径），还有 Anthropic Messages API。
- 仅在此端点上可用的 Amazon Bedrock 功能，例如 Guardrails、智能提示词路由，以及**跨区域推理**（地理和全球配置文件）。
- 固定的每账户 RPM 和 TPM 配额，并可通过 IAM 主体进行用量归因、通过每请求元数据打标签，以及使用应用程序推理配置文件。

对于兼容 OpenAI 的 Responses API，请注意 `bedrock-runtime` 的三个关键限制：调用严格同步（`background=true` 会返回 400 错误）；除支持的模型所提供的网络搜索外，服务端工具和预配置工具均不可用；将应用程序推理配置文件作为目标时会返回 400 错误（系统定义的地理和全球跨区域配置文件仍可正常使用）。

在您需要服务端工具或预配置工具、异步长时间运行的 Responses 请求（`background=true`）、用于隔离工作负载并在应用程序层面归因成本的 Projects 和 Workspaces，或仅在 `bedrock-mantle` 上可用的模型时，请使用 **`bedrock-mantle`**（通过 `bedrock-mantle:CreateInference` 授权）。`bedrock-mantle` 不采用固定的每账户配额，而是使用高级调度和工作排队来获得更高的初始吞吐量上限，不过请求在进行中的工作负载完成之前可能会短暂排队。两个端点都支持 AWS SigV4 和 Bedrock API 密钥；从 VPC 内部通过 PrivateLink 接口端点调用其中任一端点，可以避免 NAT 网关和互联网网关的数据出站费用。

### 按需推理与自定义模型部署

标准按需推理按输入和输出令牌计费，不预留计算资源。此前，微调或导入的自定义模型必须先购买预置吞吐量才能调用。现在，Amazon Bedrock 还支持对按需推理使用**自定义模型部署**，前提是自定义模型是在 2025 年 7 月 16 日或之后定制的，或者是导入的、由 SageMaker AI 训练的自定义 Amazon Nova 模型。

目前已记载的区域和基础模型支持如下，范围较为具体：

- **美国东部（弗吉尼亚北部）：** Amazon Nova Lite、Amazon Nova 2 Lite、Amazon Nova Micro 和 Amazon Nova Pro。
- **美国西部（俄勒冈）：** Meta Llama 3.3 70B Instruct。

您可以使用 **`CreateCustomModelDeployment` API 操作**（或 CLI 命令 `aws bedrock create-custom-model-deployment`）部署自定义模型，需传入唯一的部署名称、自定义模型 ARN、可选的描述和标签，以及用于幂等性的 `clientRequestToken`。状态变为 `Active` 后，将返回的 `customModelDeploymentArn` 作为推理调用中的 `modelId` 参数传入。删除部署（`DeleteCustomModelDeployment`）是不可逆的，会停止该端点的按需推理，但不会删除底层的自定义模型。

### 使用 Model Units 的预置吞吐量

当工作负载需要以固定小时费率获得有保障的吞吐量，或者使用不符合按需部署资格的自定义模型时，您需要购买**预置吞吐量**。其定价取决于三个因素：

1. **所选模型。** 自定义模型的小时定价与其定制所基于的基础模型相同。
2. **Model Units（MU）的数量。** 每个 MU 为该模型提供固定容量，即每分钟处理的输入令牌数和每分钟生成的输出令牌数。
3. **承诺期限。** 您可以选择不承诺（可随时删除）、1 个月或 6 个月。期限越长，小时折扣越深，但在承诺期结束前不能删除预置吞吐量。在您删除预置吞吐量之前，计费将持续进行。

### Bedrock 服务层级：Reserved、Priority、Standard 与 Flex

对于 Amazon Bedrock 上的基础模型推理，四个服务层级可在成本、延迟和可用性之间进行优化。您可以通过可选的 `"service_tier"` 参数为每个请求选择层级（`"reserved"`、`"priority"`、`"default"` 或 `"flex"`）：

- **Reserved 层级（`"reserved"`）。** 面向关键任务应用，目标可用性为 99.5%，使用按月计费、以每 1K TPM 计价的 1 个月或 3 个月承诺。您需要分别分配输入 TPM（最低 100,000）和输出 TPM（最低 10,000），超出的流量会自动溢出到 Standard 层级。Reserved 容量与您的按需配额是分开的。使用提示词缓存时，TPM 规模必须在 CloudWatch 中将 `InputTokenCount` 与 `CacheWriteInputTokens` 相加。申请该层级需要与您的 AWS 客户团队合作，在客户经理协助下删除前，计费将持续进行。
- **Priority 层级（`"priority"`）。** 以高于 Standard 的价格提供最快的响应速度，且无需事先预留。**Priority 层级请求**优先于 Standard 和 Flex 请求处理，非常适合面向客户、但不需要 24/7 容量预留的工作流。
- **Standard 层级（`"default"`，或省略该参数）。** 默认层级，为日常生成、分析和文档处理提供稳定的性能。
- **Flex 层级（`"flex"`）。** 为可以容忍较长处理时间的工作负载提供折扣价格，例如模型评估、摘要和代理式后台任务。

Priority、Standard 和 Flex 共享您的按需模型配额。您可以在 API 响应、AWS CloudTrail 事件以及 CloudWatch 指标中，通过 `ModelId`、`ServiceTier` 和 `ResolvedServiceTier` 审计某个请求由哪个层级处理。其中该字段记录实际处理该请求的层级，例如从 Reserved 溢出到 Standard 的情况。

### 用于自定义托管的 SageMaker AI 实时端点

当您需要超出 Bedrock 托管范围的完整基础设施和容器控制时，**Amazon SageMaker AI 实时端点**可服务于具有**交互式、低延迟需求**的工作负载。您可以将模型部署到完全托管的托管实例上，这些实例支持自动扩缩、多实例池、GPU 分区、适配器推理组件、借助 SageMaker Clarify 的在线可解释性、兼容 OpenAI 的 API，以及按实例和容器划分的**推理端点增强指标**。

## 实践运作方式

对于 `us-east-1` 中微调过的 Amazon Nova Pro 工单路由模型，团队使用 `CreateCustomModelDeployment` 进行按需部署，而不是支付 24/7 的预置吞吐量费用，并根据调用方的紧急程度，在标准运行时请求上设置 `"service_tier": "priority"` 或 `"flex"`。以下 Python `boto3` 示例部署自定义模型用于按需推理，并通过 `bedrock-runtime` 进行调用：

```python
import uuid
import boto3

REGION = "us-east-1"
CUSTOM_MODEL_ARN = "arn:aws:bedrock:us-east-1:111122223333:custom-model/nova-pro-tickets"

control_client = boto3.client("bedrock", region_name=REGION)
runtime_client = boto3.client("bedrock-runtime", region_name=REGION)

deployment = control_client.create_custom_model_deployment(
    modelDeploymentName="ticket-router-prod",
    modelArn=CUSTOM_MODEL_ARN,
    description="On-demand deployment for ticket classification",
    tags=[
        {"key": "Environment", "value": "Production"},
        {"key": "Project", "value": "TicketRouter"},
    ],
    clientRequestToken=f"deployment-{uuid.uuid4()}",
)

deployment_arn = deployment["customModelDeploymentArn"]
print(f"Created deployment: {deployment_arn}")

# Once status becomes Active, pass deployment_arn as modelId
response = runtime_client.converse(
    modelId=deployment_arn,
    messages=[
        {
            "role": "user",
            "content": [{"text": "Classify ticket: VPN drops every 10 minutes."}],
        }
    ],
)
print(response["output"]["message"]["content"][0]["text"])
```

架构师按以下方式为三个工作负载进行映射：

1. **面向客户的支持聊天：** 使用 `bedrock-runtime` 以获得 Guardrails 和跨区域推理；在出现低延迟高峰时选择 Priority 层级（`"service_tier": "priority"`）；若 99.5% 的可用性目标以及稳定的高 TPM 需求足以支撑 1 个月或 3 个月的预留，则选择 Reserved 层级。
2. **微调的 Nova Pro 工单分类器：** 在 `us-east-1` 中使用 `CreateCustomModelDeployment` 进行部署，使您只需在白天流量高峰时按令牌付费，避免为闲置的小时级 Model Unit 付费。
3. **需要 GPU 调优的专有开放权重模型：** 部署在 SageMaker AI 实时端点上，配合实例自动扩缩、GPU 分区和增强的容器指标。

### 模型部署选项对比

| 选项 | 计费单位 | 最适合场景 | 关键限制或注意事项 |
|---|---|---|---|
| Bedrock 按需 + 服务层级 | 按令牌（Standard、Priority 溢价、Flex 折扣） | 流量可变且延迟 SLA 各不相同的场景 | Priority、Standard 和 Flex 共享按需配额 |
| Bedrock Reserved 层级 | 按月、每 1K TPM（1 或 3 个月） | 目标可用性为 99.5% 的关键任务应用 | 最低 100K 输入 TPM 和 10K 输出 TPM；溢出到 Standard |
| 自定义模型按需部署 | 按令牌（无计算预留） | 突发性的自定义 Nova 或 Llama 3.3 70B 工作负载 | 仅限 `us-east-1` 和 `us-west-2` 以及符合条件的模型 |
| Bedrock 预置吞吐量 | 按小时、每 Model Unit（0、1 或 6 个月） | 稳定的大流量或不符合条件的自定义模型 | 承诺期结束前无法删除；删除前持续计费 |
| SageMaker AI 实时端点 | 实例小时数 | 自定义容器、GPU 分区、Clarify、适配器 | 您需要自行管理实例选择和扩缩策略 |

:::predict 夜间文档作业几分钟内就能完成，但开发端点全天保持分配状态，团队预计工作时间内偶尔会出现流量峰值。架构师应比较哪些部署方案？
根据预期利用率、所需容量、延迟目标和服务层级，比较按需计费与 Provisioned Throughput。持续分配容量在空闲时可能成本更高；如果工作负载需要可预测容量并持续保持一定速率，按需方案也可能不合适。切换生产流量前，应根据实际请求模式和所需端点行为验证决策。
:::
```oca-lab
{
  "id": "aip22-capacity-choice-v1",
  "type": "branch",
  "title": "选择推理容量方案",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "支持分类器以短时突发方式运行，期间有较长空闲时段，也没有固定吞吐量承诺。哪种初始方案符合这种模式？",
      "choices": [
        {
          "label": "在测量需求之前先购买固定容量。",
          "verdict": "avoid",
          "outcome": "团队可能要为闲置容量付费。",
          "explain": "尚未确定持续需求或吞吐量目标。"
        },
        {
          "label": "先使用按需推理并测量请求模式。",
          "verdict": "best",
          "outcome": "团队可以先取得基线数据，而无需预留闲置容量。",
          "explain": "工作负载是间歇性的，因此测得的用量可为下一步容量决策提供依据。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "测量结果现在显示用量稳定且较高，并且需要可预测容量。团队接下来应评估什么？",
      "choices": [
        {
          "label": "不比较容量方案，继续沿用原方案。",
          "verdict": "avoid",
          "outcome": "该方案可能无法满足新的可预测性要求。",
          "explain": "测得的工作负载和服务目标已经改变。"
        },
        {
          "label": "根据测得的需求比较 Provisioned Throughput 与适用的服务层级。",
          "verdict": "best",
          "outcome": "决策依据是观测到的负载和所需服务行为。",
          "explain": "应根据持续用量和延迟需求评估容量承诺与服务层级。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **因期望更低的令牌单价而选择 `bedrock-mantle`。** `bedrock-runtime` 与 `bedrock-mantle` 的按令牌价格相同；应根据 Guardrails 与服务端工具，以及 `background=true` 等功能进行选择。
- **在规划 Reserved 层级时忽略 `CacheWriteInputTokens`。** 提示词缓存写入令牌会与 `InputTokenCount` 一起计入您的 Reserved TPM 预留，若未计入，会导致意外溢出到 Standard 层级。
- **将应用程序推理配置文件 ARN 发送到 `bedrock-runtime` 上的 Responses API。** 该端点在 Responses API 调用中会以 400 错误拒绝应用程序推理配置文件。
- **在不受支持的区域中按需部署自定义模型。** 自定义模型按需部署仅限于 `us-east-1`（Nova 模型）和 `us-west-2`（Llama 3.3 70B Instruct）。
- **在测量流量之前购买有承诺期的预置吞吐量。** 1 个月或 6 个月的承诺无法提前删除，且在删除之前持续计费。
- **忽略 CloudWatch 中的 `ResolvedServiceTier`。** 仅监控 `ServiceTier` 会掩盖 Reserved 流量何时溢出到 Standard 层级。
:::

:::exam-lens 考试重点
- 区分 `bedrock-runtime`（InvokeModel、Converse、Guardrails、智能提示词路由、跨区域配置文件）与 `bedrock-mantle`（服务端工具、`background=true` 异步 Responses、Projects 和 Workspaces、工作排队）。
- 了解四个 Bedrock 服务层级（`reserved`、`priority`、`default`、`flex`）、Reserved 的最低要求（100K 输入 TPM、10K 输出 TPM、99.5% 可用性目标、Standard 溢出），以及共享配额与独立配额的区别。
- 了解自定义模型何时符合按需部署条件（`CreateCustomModelDeployment`，以 `customModelDeploymentArn` 作为 `modelId`），以及何时应选择预置吞吐量（Model Units，0/1/6 个月承诺）。
- 了解何时 SageMaker AI 实时端点优于 Bedrock 托管（GPU 分区、自定义容器、适配器推理组件、Clarify 可解释性、实例级自动扩缩）。
:::

## 总结

- `bedrock-runtime` 与 `bedrock-mantle` 共享 Mantle 引擎和令牌定价；应根据 API、Guardrails、跨区域路由或异步/服务端工具需求来选择端点。
- 服务层级允许您按请求调整成本和延迟（`priority` 追求速度，`default` 用于日常工作，`flex` 用于类似批处理、可容忍延迟的折扣场景），或者预留专用 TPM（`reserved`）。
- 对于 `us-east-1` 和 `us-west-2` 中符合条件的 Nova 和 Llama 3.3 70B 模型，自定义模型按需部署可以免除固定的小时费用。
- 预置吞吐量以小时费率保障 Model Unit 容量，并可选择 1 个月或 6 个月承诺。
- 当您需要自定义容器、GPU 分区或实例级自动扩缩控制时，SageMaker AI 实时端点仍然是合适的选择。
