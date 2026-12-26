---
id: aip-l-3.3
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-3.3
lang: zh-hans
title: 治理与审计：模型调用日志、CloudTrail、合规、标记与模型卡
summary: 如何借助 Amazon Bedrock 模型调用日志、CloudTrail 管理事件和数据事件、AWS Artifact 合规报告、资源标记以及 Amazon SageMaker Model Cards，在 AWS 上为生成式 AI 构建可审计的治理层。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-invocation-logging.html
  title: Monitor model invocation using CloudWatch Logs and Amazon S3
  checked: 2026-12-06
  expect:
  - model invocation logging
  - CloudWatch Logs destinations
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - management events
  - stream-completion event
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/compliance-validation.html
  title: Compliance validation for Amazon Bedrock
  checked: 2026-12-06
  expect:
  - AWS Artifact
  - regulated workloads
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/tagging.html
  title: Tagging Amazon Bedrock resources
  checked: 2026-12-06
  expect:
  - cost allocation tags
  - TagResource request
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-12-06
  expect:
  - Model Registry
  - risk rating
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
某企业医疗分析部门在上线生成式 AI 门户之前，内部审计团队与 FinOps 团队提出了四项治理要求。第一，合规部门需要留存 `bedrock-runtime` 上每一条提示词、模型输出、调用方身份和令牌数的完整记录，以供审计和 Athena 查询。第二，安全运营团队需要一份 API 级别的审计线索，用于跟踪控制平面变更、知识库和护栏的数据平面调用，并在不重复计算令牌计费事件的前提下，准确统计流式调用次数。第三，外部审计人员要求提供 Amazon Bedrock 的第三方 SOC 和 ISO 合规报告。第四，FinOps 要求为各个智能体和项目设置成本分配标记，而模型风险管理部门则要求为自定义模型提供标准化文档，记录预期用途、风险评级和评估结果。
:::

## 核心知识

### 模型调用日志（CloudWatch Logs 与 Amazon S3）

**模型调用日志**默认处于禁用状态。通过 `PutModelInvocationLoggingConfiguration` 启用后（可使用 `GetModelInvocationLoggingConfiguration` 查看，并使用 `DeleteModelInvocationLoggingConfiguration` 删除），它会为 `Converse`、`ConverseStream`、`InvokeModel` 和 `InvokeModelWithResponseStream` 捕获完整的请求正文、响应正文、令牌数以及元数据。只有 `bedrock-runtime` 端点上的调用会被记录（包括 `bedrock-runtime` 上兼容 OpenAI 的 Responses 与 Chat Completions API）；`bedrock-mantle` 上的调用不会被模型调用日志捕获。

目的地存在若干关键的架构约束：

- **相同账户与区域**：CloudWatch Logs 日志组或 Amazon S3 存储桶必须与日志记录配置位于同一个 AWS 账户和 AWS 区域。
- **权限与加密**：S3 存储桶必须禁用存储桶 ACL，并授予 `bedrock.amazonaws.com` 带有 `aws:SourceAccount` 和 `aws:SourceArn` 条件的 `s3:PutObject` 权限（若使用 SSE-KMS，还需对 KMS 密钥授予 `kms:GenerateDataKey`）。CloudWatch Logs 则需要一个由 `bedrock.amazonaws.com` 信任的 IAM 角色，并具备 `logs:CreateLogStream` 和 `logs:PutLogEvents` 权限。
- **模态选择与 100 KB 负载拆分**：您可以选择要记录的模态（`Text`、`Image`、`Embedding`、`Video`）。CloudWatch Logs 和 S3 都会在每条 `ModelInvocationLog` 条目中以内联 JSON 形式保存最多 100 KB 的正文；二进制负载（例如图像）以及超过 100 KB 的 JSON 正文，则会作为独立对象上传至 S3 的 `data` 前缀下。因此，大型数据或二进制图像输出必须使用 S3 作为目的地。

每条日志条目都遵循 `ModelInvocationLog` JSON 架构，包含 `timestamp`、`accountId`、`region`、`requestId`、`operation`、`modelId`、`identity.arn`（自动填充的 IAM 或 STS 调用方 ARN）、`input.inputBodyJson`、`input.inputTokenCount`、`output.outputBodyJson`、`output.outputTokenCount`，以及可选的调用方自定义 `requestMetadata` 键值对。您可以在 CloudWatch Logs Insights 中直接查询日志（按 `identity.arn` 分组），也可以使用 Amazon Athena 或 AWS Glue ETL 查询经过 gzip 压缩的 S3 JSON 批次。

### CloudTrail 管理事件、数据事件与流式补全事件

模型调用日志记录的是提示词和补全内容的正文，而 **AWS CloudTrail** 记录的是谁在何时、从哪个 IP 地址调用了哪个 Bedrock API（`userIdentity`、`sourceIPAddress`、`tlsDetails`）。CloudTrail 默认会为近期的事件历史记录启用；创建多区域跟踪器后，持续日志会投递至 Amazon S3，**Amazon GuardDuty** 会自动分析这些日志，以发现可疑活动，例如移除护栏或篡改训练数据存储桶。

在考试中，务必准确区分**管理事件**与**数据事件**：

- **管理事件（默认记录）**：控制平面操作（`CreateAgent`、`StopModelCustomizationJob`）以及核心推理 API（`InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、`ListAsyncInvokes`）。
- **数据事件（默认不记录，且会产生额外费用）**：高流量的数据平面调用需要使用**高级事件选择器**（`eventCategory` 等于 `Data`），并针对特定的 `resources.type` 值进行配置：`AWS::Bedrock::AgentAlias`（`InvokeAgent`）、`AWS::Bedrock::InlineAgent`（`InvokeInlineAgent`）、`AWS::Bedrock::KnowledgeBase`（`Retrieve`、`RetrieveAndGenerate`）、`AWS::Bedrock::FlowAlias`（`InvokeFlow`）、`AWS::Bedrock::Prompt`（`RenderPrompt`）、`AWS::Bedrock::Guardrail`（`ApplyGuardrail`，包括模型调用期间的评估），以及 `AWS::Bedrock::Model` / `AWS:Bedrock::AsyncInvoke`（`InvokeModelWithBidirectionalStream`、`GetAsyncInvoke`、`StartAsyncInvoke`）。

有两个 CloudTrail 细节可以避免审计错误。第一，当多个护栏对同一次调用进行评估时，`ApplyGuardrail` 数据事件中的 `assessments` 数组没有单个评估的标识符，且顺序不可预测，因此绝不能将数组索引映射到 `resources` 列表。当仅应用了强制执行的护栏、且请求中没有护栏时，`guardrailIdentifier` 和 `guardrailVersion` 会带有标记 `ENFORCED`。此时应改用护栏跟踪信息进行归因。第二，每一次流式调用（`InvokeModelWithResponseStream` 或 `ConverseStream`）都会额外产生一条**流式补全事件**，其 `eventType` 等于 `AwsServiceEvent`，并在 `serviceEventDetails.AdditionalEventData` 下携带 `inputTokens`、`outputTokens` 和 `inferenceRegion`（通过 `serviceEventDetails.parentRequestId` 与 API 调用关联）。由于 `AwsServiceEvent` 不属于已授权的 API 调用，因此在统计调用次数或核实 IAM/SCP 是否阻止了某次请求时，务必将 CloudTrail 查询过滤为 `eventType = "AwsApiCall"`。

### 合规验证与 AWS Artifact

受监管的工作负载需要正式的第三方审计文档。请注意，AWS 新的注册体验并非为受监管的工作负载设计；运行受监管工作负载的组织应注册 AWS（高级）或启用高级功能。若要核实 Amazon Bedrock 是否符合特定标准（例如 SOC、ISO 或 HIPAA），请查阅 **AWS Services in Scope by Compliance Program**，并直接从 **AWS Artifact** 下载第三方审计报告。您的整体合规状况仍取决于数据敏感性、公司目标以及适用的法律。

### 资源标记，用于成本与访问治理

标记为 Bedrock 资源分配键值元数据，用于资源组织、AWS Billing and Cost Management 中的**成本分配标记**，以及基于标记的 IAM 访问控制。不同端点的标记机制有所不同：

- **`bedrock-runtime`、`bedrock-agent` 以及 Bedrock Data Automation 控制平面**：可在创建时提供 `tags`，或使用对应的服务客户端（`bedrock`、`bedrock-agent` 或 Data Automation），针对资源 ARN 调用 `TagResource`、`UntagResource` 和 `ListTagsForResource`。
- **`bedrock-mantle` 端点**：不提供单独的 `TagResource` 端点。取而代之的是，在创建项目、自定义模型或预留时传入 `tags`，并通过 `add_tags` 和 `remove_tag_keys` 内联更新。IAM 仍会结合 `aws:RequestTag`、`aws:TagKeys` 和 `aws:ResourceTag` 条件，评估 `bedrock-mantle:TagResource`、`bedrock-mantle:UntagResource` 和 `bedrock-mantle:ListTagsForResource`。

### 用于模型文档的 SageMaker Model Cards

对于自定义或经过微调的模型，**Amazon SageMaker Model Cards**（与 **SageMaker Model Registry** 集成）可在模型整个生命周期中提供结构化的治理记录。模型卡使用经过验证的 JSON 架构，涵盖 `model_overview`、`intended_uses`（用途、预期与非预期场景、`factors_affecting_model_efficiency`，以及取值为 `Unknown`、`Low`、`Medium` 或 `High` 的 `risk_rating`）、`business_details`、`training_details`、`evaluation_details`（能够解析来自 SageMaker Clarify 或 SageMaker AI Model Monitor 的 S3 JSON 报告），以及 `additional_information`（伦理考量和注意事项）。除审批状态变更之外的任何编辑都会创建一个新的不可变模型卡版本，并且可以将模型卡导出为 PDF 供审计人员使用。

### 治理与审计控制对比

| 治理工具 | 捕获的内容 | 默认是否启用 | 主要受众与用途 |
|---|---|---|---|
| 模型调用日志 | 完整的提示词、响应、令牌、`identity.arn`、`requestMetadata` | 否（需按区域显式配置） | 合规存档、提示词调试、令牌成本分摊 |
| CloudTrail 管理事件 | 控制平面 API 以及 `InvokeModel` 和 `Converse` 调用 | 是（事件历史保留 90 天；S3 跟踪器可长期保留） | 安全取证、GuardDuty 威胁检测 |
| CloudTrail 数据事件 | `InvokeAgent`、`Retrieve`、`InvokeFlow`、`ApplyGuardrail`、异步状态 | 否（需要高级事件选择器） | 细粒度的 RAG、智能体和护栏审计线索 |
| 资源标记 | 资源及 `bedrock-mantle` 项目上的键值元数据 | 可选 | 成本分配报告与基于 ABAC 的 IAM 策略 |
| SageMaker Model Cards | 预期用途、非预期用途、`risk_rating`、训练及 Clarify 指标 | 可选（与 Model Registry 集成） | 模型风险委员会、外部审计 PDF 导出 |

## 实践运作方式

首先，在 AWS CLI 中为 CloudTrail 跟踪器配置高级事件选择器，以记录知识库（`Retrieve`、`RetrieveAndGenerate`）和护栏（`ApplyGuardrail`）的数据事件：

```bash
aws cloudtrail put-event-selectors \
  --trail-name bedrock-governance-trail \
  --advanced-event-selectors '[
    {
      "Name": "Log all data events on a knowledge base in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::KnowledgeBase"] }
      ]
    },
    {
      "Name": "Log all data events on a guardrail in Amazon Bedrock.",
      "FieldSelectors": [
        { "Field": "eventCategory", "Equals": ["Data"] },
        { "Field": "resources.type", "Equals": ["AWS::Bedrock::Guardrail"] }
      ]
    }
  ]'
```

其次，使用 Python `boto3` 为现有的 Amazon Bedrock 智能体应用 FinOps 成本分配标记：

```python
import boto3

bedrock_agent = boto3.client("bedrock-agent", region_name="us-east-1")
agent_arn = "arn:aws:bedrock:us-east-1:111122223333:agent/AGENT12345"

bedrock_agent.tag_resource(
    resourceArn=agent_arn,
    tags={
        "department": "clinical-analytics",
        "environment": "production",
    },
)

current_tags = bedrock_agent.list_tags_for_resource(resourceArn=agent_arn)
print(current_tags["tags"])
```

当 `PutModelInvocationLoggingConfiguration` 将经过 gzip 压缩的日志投递至已加密的 S3 存储桶时，再结合上述配置，审计人员即可获得端到端的可见性：CloudTrail 证明谁调用了 `RetrieveAndGenerate` 和 `ApplyGuardrail`；调用日志按 `identity.arn` 保存每次调用的确切文本和令牌数；标记按部门归集支出；模型卡则记录已批准的风险评级。

:::predict 证据：财务部门无法将 Bedrock 支出归属到各部门，审计员也无法将检索响应与调用者关联起来。团队应建立哪些记录？
要求使用部门成本分配标签，并为账单报告启用这些标签。同时保留相关检索和防护机制 API 调用的 CloudTrail 记录，并控制审计用途的访问权限。标签有助于按组统计成本，而 CloudTrail 可提供调用者和操作证据。
:::

:::warning 常见误区
- **双重计算流式调用。** 若同时统计 `AwsApiCall` 与 `AwsServiceEvent` 流式补全事件，会使报告的调用量翻倍；统计调用次数和授权检查时，请始终过滤 `eventType = "AwsApiCall"`。
- **期望模型调用日志捕获 `bedrock-mantle` 或跨区域存储桶。** 模型调用日志只记录 `bedrock-runtime` 调用，并且要求 CloudWatch 日志组或 S3 存储桶与其位于完全相同的账户和区域。
- **在模型调用日志存储桶上保留 S3 ACL。** 只有禁用存储桶 ACL 后，授予 `bedrock.amazonaws.com` `s3:PutObject` 的存储桶策略才会生效。
- **以为 `InvokeAgent` 或 `Retrieve` 默认会出现在 CloudTrail 中。** 与 `InvokeModel` 和 `Converse` 不同，智能体、流、提示词、护栏和知识库的运行时操作属于数据事件，需要显式配置高级事件选择器。
- **将 CloudTrail 的 `assessments` 数组位置映射到具体护栏。** 当多个护栏同时生效时，CloudTrail 不保证评估顺序，也不包含每个评估对应的护栏 ID。
:::

:::exam-lens 考试重点
- 了解**模型调用日志**记录的内容（`bedrock-runtime` 上的 `Converse`、`ConverseStream`、`InvokeModel`、`InvokeModelWithResponseStream`）、100 KB 内联 JSON 阈值（更大的 JSON 或二进制数据会转存至 S3），以及自动生成的 `identity.arn` 与调用方提供的 `requestMetadata` 之间的区别。
- 掌握 **CloudTrail** 事件分类：`InvokeModel` 和 `Converse` 属于管理事件（默认记录），而 `InvokeAgent`、`Retrieve`、`RetrieveAndGenerate`、`InvokeFlow`、`RenderPrompt` 和 `ApplyGuardrail` 属于数据事件，需要高级事件选择器。
- 了解**流式补全 `AwsServiceEvent`** 模式（`serviceEventDetails.parentRequestId`、`AdditionalEventData` 中的令牌数，以及按 `AwsApiCall` 过滤）。
- 了解用于第三方审计报告的 **AWS Artifact**，以及 **AWS Services in Scope by Compliance Program**。
- 掌握 **SageMaker Model Cards** 的架构各部分、`risk_rating` 取值（`Unknown`、`Low`、`Medium`、`High`）、内容编辑后的不可变版本控制，以及与 Model Registry 的集成。
:::

## 总结

- 模型调用日志将完整的提示词、响应、令牌数和 `identity.arn` 保存至同一账户、同一区域的 S3 或 CloudWatch Logs 中（超过 100 KB 的负载或二进制图像会转存至 S3）。
- CloudTrail 默认将 `InvokeModel` 和 `Converse` 记录为管理事件，而智能体、知识库、流、提示词和护栏的运行时调用则需要数据事件选择器。
- 流式调用会产生一条携带令牌数的后续 `AwsServiceEvent`；调用次数和授权审计应仅统计 `AwsApiCall`。
- AWS Artifact 提供第三方合规审计报告，资源标记（`TagResource` 或 `bedrock-mantle` 内联标记）则支持成本分配与基于标记的 IAM 策略。
- SageMaker Model Cards 与 Model Registry 集成，以版本化且可导出为 PDF 的形式，记录预期用途、风险评级、训练及评估指标。
