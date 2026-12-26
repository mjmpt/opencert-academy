---
id: aip-l-1.6b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: zh-hans
title: Prompt management、版本控制、护栏与 CloudTrail 审计
summary: 创建带变体的参数化提示词，使用 Converse 和 Flows 进行测试，通过版本部署不可变快照，并在 CloudTrail 中审计用量和护栏。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management.html
  title: Construct and store reusable prompts with Prompt management in Amazon Bedrock
  checked: 2026-12-06
  expect:
  - Prompt variant
  - Prompt builder
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-test.html
  title: Test a prompt using Prompt management
  checked: 2026-12-06
  expect:
  - promptVariables field
  - guardrailConfig field
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/logging-using-cloudtrail.html
  title: Monitor Amazon Bedrock API calls using CloudTrail
  checked: 2026-12-06
  expect:
  - advanced event selectors
  - stream-completion event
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
一个软件平台团队目前把系统指令和模型设置硬编码在六个微服务仓库中。每当产品经理要求调整语气、切换到更新的模型或收紧安全过滤时，工程师都必须修改代码、重新构建容器，并重新部署全部六个服务。与此同时，安全审计人员要求提供证明：生产环境运行的是哪个提示词版本、由哪个 IAM 主体调用，以及在流式调用期间 Amazon Bedrock Guardrails 是否进行了干预。您需要使用 Amazon Bedrock Prompt management 集中管理提示词，将草稿测试与带版本的生产发布分开，统一附加护栏，并配置 AWS CloudTrail 日志记录，使审计人员能够获得准确的调用和护栏记录。
:::

## 核心知识

### 集中管理提示词、变量与变体

Amazon Bedrock **Prompt management** 允许团队创建、编辑、存储并在各个工作流之间复用提示词，而无需将提示词文本嵌入应用代码中。在 **Prompt builder** 可视化界面（或通过 API）中编写提示词时，您需要选择模型、推理配置文件或代理，配置推理参数，并插入作为运行时占位符的**变量**。

Prompt management 的关键构件包括：

- **变量。** 嵌入提示模板中的占位符，使调用方能够在不同用例中提供不同的运行时值，而无需复制模板。
- **提示词变体。** 同一提示词的替代配置，可更改消息文本、目标模型或推理配置。您可以在测试期间并排运行各个变体，并保存表现最佳的变体。
- **集成路径。** 保存之后，您可以在模型推理期间直接调用托管提示词（`InvokeModel`、`InvokeModelWithResponseStream`、`Converse` 或 `ConverseStream`），方法是在 `modelId` 中传入其 ARN；也可以使用 `PromptNode` 将其附加到 Amazon Bedrock Flow 中。

### 测试提示词与附加护栏

在开发过程中，您可以在 Prompt builder 中迭代优化提示词：在“配置”窗格中选择模型，在“测试变量”窗格中输入临时值，然后点击“运行”。请注意，在控制台中输入的测试变量值是临时的，保存提示词时不会一并保存。

通过 Amazon Bedrock 运行时 API（`Converse`、`ConverseStream`、`InvokeModel` 或 `InvokeModelWithResponseStream`）测试或调用托管提示词时，请在 `modelId` 参数中传入提示词 ARN（包括版本），并在 `promptVariables` 中提供变量值。由于模板已经定义了系统指令和基础消息，因此在使用托管提示词调用 `Converse` 或 `ConverseStream` 时，将适用以下特定限制：

- 您不能在运行时调用中传入 `additionalModelRequestFields`、`inferenceConfig`、`system` 或 `toolConfig`，因为这些参数属于托管提示词的配置。
- 如果请求中包含 `messages` 字段，这些消息会附加在托管提示词中存储的消息之后。
- 如果您包含 `guardrailConfig` 字段，护栏会评估整个提示词；如果您改为在 `ContentBlock` 中包含 `guardContent` 块，则护栏只会评估那些被标记的块。

您还可以在 Flow 中测试提示词（使用 `CreateFlow` 或 `UpdateFlow`，并设置指定 `promptArn` 的 `PromptNode`，然后调用 `InvokeFlow`），或在测试代理时导入提示词（使用 `inputText` 调用 `InvokeAgent`）。

### 版本控制与部署生命周期

保存提示词会创建或更新一个**草稿版本**（工作草稿），作者可在其中自由修改提示词消息、变体和推理设置。当某个配置满足质量标准时，您可以创建一个**版本**，该版本会在特定时间点捕获提示词的不可变快照。

|| 构件 | 可变性 | 典型用途 | 运营收益 |
||---|---|---|---|
|| 草稿版本 | 可变的工作副本 | 编写提示词、比较变体、测试临时变量 | 安全迭代，不影响正在运行的应用 |
|| 提示词版本 | 不可变快照 | 通过带版本的 ARN 进行生产环境的 `Converse` 或 `InvokeModel` 调用 | 行为可复现，并可在快照之间快速切换 |
|| 提示词变体 | 提示词内的替代配置 | 并排比较文本、模型或参数 | 在发布版本之前进行基于数据的选择 |

创建带编号的版本后，您可以并排比较各个版本，让不同的应用环境指向特定的版本 ARN，在已知可用的配置之间快速切换，并在不影响活动草稿的情况下删除过时的版本。

### 借助 CloudTrail 审计用量与护栏

AWS CloudTrail 会捕获来自控制台和 SDK 的 Amazon Bedrock API 活动，显示每次调用的发起者（`userIdentity`，包括根用户、IAM 用户、临时角色凭证或 AWS 服务）、源 IP、时间戳、请求参数和区域。默认情况下，CloudTrail 记录**管理事件**（控制平面操作，以及 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream` 和 `ListAsyncInvokes`），并在事件历史记录中保留近期活动。创建跟踪（trail）可将持续的日志跨区域投递到 Amazon S3。

由于**数据事件**属于高容量的数据平面调用，CloudTrail 默认不会记录它们。您必须为特定的 `resources.type` 值启用**高级事件选择器**（`eventCategory` = `Data`），此时会产生额外费用：

- **`AWS::Bedrock::Prompt`** 记录 `RenderPrompt`，这是一个仅用于权限校验的操作，会在为 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse` 或 `ConverseStream` 渲染托管提示词时触发。
- **`AWS::Bedrock::FlowAlias`** 记录针对部署在 Flow 中的提示词所进行的 `InvokeFlow` 调用。
- **`AWS::Bedrock::Guardrail`** 记录 `ApplyGuardrail` 事件，包括在模型调用期间执行的护栏评估。如果组织强制执行某个护栏，而调用方未提供护栏，则 `guardrailIdentifier` 和 `guardrailVersion` 会以标记 `ENFORCED` 的形式出现。
- **`AWS::Bedrock::AgentAlias`** 和 **`AWS::Bedrock::KnowledgeBase`** 记录代理和检索的数据事件。

对于审计和仪表板而言，有两个 CloudTrail 细节十分重要：

1. **多护栏归属。** 当多个护栏评估同一次调用时，`assessments` 会为每个护栏包含一个条目，且顺序无法保证，也不包含针对每项评估的标识符；而 `action` 会报告合并后的结果，`resources` 则列出所有参与范围的护栏。如果需要确定特定护栏的评估归属，请使用护栏跟踪输出。
2. **流式完成事件。** 调用 `ConverseStream` 或 `InvokeModelWithResponseStream` 时，会生成一个 `AwsApiCall` 事件；流结束后，还会生成第二个 **`AwsServiceEvent`** 流完成事件（通过 `serviceEventDetails.parentRequestId` 关联），其中在 `serviceEventDetails.AdditionalEventData.additionalEntries` 中包含 `inputTokens`、`outputTokens` 和 `inferenceRegion`。在统计调用次数或检查 IAM/SCP 执行情况时，务必按 `eventType = "AwsApiCall"` 进行筛选，因为 `AwsServiceEvent` 不是已授权的 API 调用，否则会重复计算流式流量。

如果启用了 Amazon GuardDuty，它也会自动监控 CloudTrail 日志，并对可疑的 Bedrock 操作发出告警，例如从不熟悉的位置禁用护栏。

## 实践运作方式

在 Prompt management 中发布分诊提示词的版本 `1` 之后，该微服务通过 `bedrock-runtime` 使用 `converse` 调用它：在 `modelId` 中传入带版本的提示词 ARN，在 `promptVariables` 中传入运行时输入，并在 `guardrailConfig` 中配置安全护栏。

```python
import boto3

bedrock_runtime = boto3.client("bedrock-runtime", region_name="us-east-1")

response = bedrock_runtime.converse(
    modelId="arn:aws:bedrock:us-east-1:111122223333:prompt/PROMPT_ID:1",
    promptVariables={
        "ticket_text": {"text": "Customer requests refund for duplicate invoice 9041."}
    },
    guardrailConfig={
        "guardrailIdentifier": "abcd1234efgh",
        "guardrailVersion": "1"
    }
)

print(response)
```

为了在 CloudTrail 中审计每一次托管提示词渲染、Flow 执行和护栏评估，安全团队使用 AWS CLI（`aws cloudtrail put-event-selectors`）配置高级数据事件选择器，将 `eventCategory` 设置为 `Data`，并选择 `AWS::Bedrock::Prompt`、`AWS::Bedrock::FlowAlias` 和 `AWS::Bedrock::Guardrail` 资源类型。在 CloudTrail 查询中，他们按 `eventType = "AwsApiCall"` 进行筛选以获得准确的调用次数，并按 `serviceEventDetails.parentRequestId` 关联 `AwsServiceEvent` 记录，以核对流式调用的 `inputTokens` 和 `outputTokens`。

:::predict 事件响应团队在构建器中编辑了托管分诊提示词，但生产环境仍返回旧措辞；CloudTrail 还显示流完成记录被计作独立调用。负责人应检查什么？
确认生产环境引用的是新发布的不可变提示词版本；如果变更已获批准，再将生产配置更新为该版本的 ARN。可变草稿不会更改服务当前使用的版本。统计调用总数时，应计数 `AwsApiCall` 记录，并在核对 token 用量时，关联对应的 `AwsServiceEvent`，并通过 `serviceEventDetails.parentRequestId` 核对 token 用量。完成记录可作为有用的审计证据，但它不是另一次已授权的 API 调用。如果团队还需要提示词渲染和护栏审计详情，应确认已启用相关的高级数据事件选择器。这样可以区分部署版本选择与审计查询逻辑，避免盲目更改提示词内容。
:::

:::warning 常见误区
- **在 `Converse` 中将 `system` 或 `inferenceConfig` 与托管提示词 ARN 一起传入。** 当 `modelId` 引用托管提示词时，Amazon Bedrock 会拒绝 `additionalModelRequestFields`、`inferenceConfig`、`system` 和 `toolConfig`，因为这些设置由提示词版本本身管控。
- **将生产工作负载指向草稿版本。** 每当有人在 Prompt builder 中编辑时，草稿都会发生变化；应始终发布不可变的版本快照，并在生产环境中引用其带版本的 ARN。
- **期望控制台测试变量会被保存。** 在 Prompt builder 的“测试变量”窗格中输入的值是临时的，不会随提示词一起保存。
- **在 CloudTrail 中重复计算流式调用。** `ConverseStream` 和 `InvokeModelWithResponseStream` 会同时生成 `AwsApiCall` 和 `AwsServiceEvent`；如果两者都计数，会高估调用量，并误读策略执行情况。
- **假定 CloudTrail 中 `assessments` 的顺序与 `resources` 的顺序一致。** 当多个护栏评估同一次调用时，CloudTrail 不会标明 `assessments` 中每个条目由哪个护栏生成；应改为检查护栏跟踪详情。
:::

:::exam-lens 考试重点
- 了解 Prompt management 如何区分提示词模板、`promptVariables`、提示词变体（测试多个模型或参数）、可变草稿，以及不可变快照（版本）。
- 记住托管提示词在 `Converse` / `ConverseStream` 中的限制：不允许 `system`、`inferenceConfig`、`toolConfig` 和 `additionalModelRequestFields`；`messages` 会附加在提示词消息之后；`guardrailConfig` 适用于整个提示词，除非使用 `guardContent` 块来缩小范围。
- 了解哪些 CloudTrail 事件默认属于管理事件（`InvokeModel`、`Converse`、控制平面 API），哪些属于需要高级事件选择器的数据事件（`AWS::Bedrock::Prompt` 上的 `RenderPrompt`、`AWS::Bedrock::FlowAlias` 上的 `InvokeFlow`、`AWS::Bedrock::Guardrail` 上的 `ApplyGuardrail`）。
- 记住 `AwsServiceEvent` 流完成事件的工作方式（`serviceEventDetails.parentRequestId`、`AdditionalEventData` 的大小写、`inputTokens`、`outputTokens`、`inferenceRegion`），以及为何查询中必须按 `eventType = "AwsApiCall"` 进行筛选，才能统计调用次数并进行 IAM/SCP 检查。
:::

## 总结

- Prompt management 将模板、模型选择、推理设置和变量集中在应用代码之外进行管理。
- 提示词变体让您可以在锁定某个版本快照之前，测试并比较替代的消息、模型和参数。
- 通过 `Converse` 或 `InvokeModel` 调用托管提示词时，在 `modelId` 中传入提示词 ARN，在 `promptVariables` 中传入运行时输入，并可选择使用 `guardrailConfig` 进行保护。
- 不可变的提示词版本支持安全的生产部署、并排比较，以及在不同配置之间干净地切换。
- CloudTrail 默认记录管理事件；启用数据事件选择器后，还可捕获 `RenderPrompt`、`InvokeFlow` 和 `ApplyGuardrail`；而 `AwsServiceEvent` 记录则提供流结束后的词元用量。
