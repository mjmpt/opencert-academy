---
id: aip-l-2.5
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.5
lang: zh-hans
title: 应用集成模式：Step Functions、Bedrock Flows 与会话
summary: 将 Bedrock 与 Step Functions 优化集成 API 结合使用，借助版本和别名构建并部署 Bedrock Flows，并通过会话持久化多步骤状态。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - optimized integration
  - CreateModelCustomizationJob for Request Response
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - immutable workflows
  - working draft of the flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - session management APIs
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-management-deploy.html
  title: Deploy a prompt to your application using versions in Prompt management
  checked: 2026-12-06
  expect:
  - draft version
  - snapshot of your prompt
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
一个金融运营团队需要两种不同的生成式 AI 工作流。第一种是每晚运行的批处理流水线：当新的带标签备案文件到达时，微调一个自定义模型，然后对输入和输出超过 256 KiB 的多兆字节合规 PDF 进行摘要。第二种是使用 LangGraph 构建的交互式客户入职助手，它连接提示词模板、知识库查询以及一个发送日历邀请的 Lambda 函数，并保存对话检查点，使顾问可以在数小时后恢复被中断的会话。您需要决定 AWS Step Functions 优化集成应在何处使用，如何安全地部署和回滚 Bedrock Flows 与提示词管理的版本，以及 Amazon Bedrock 会话管理 API 如何在无需自定义数据库基础设施的情况下持久存储工作流状态。
:::

## 核心知识

### AWS Step Functions 与 Amazon Bedrock 的优化集成

AWS Step Functions 为两个 Amazon Bedrock 操作提供了优化的服务集成：`InvokeModel` 和 `CreateModelCustomizationJob`。这些优化的 Task 状态让状态机可以直接编排模型调用和微调作业，而无需为基础调用编写包装 Lambda 函数。

- **`InvokeModel`（`arn:aws:states:::bedrock:invokeModel`）。** 为文本、图像和嵌入模型运行推理。您必须提供 `ModelId`，并且 `Body`（最大 `256 KiB`）或 `Input`（`{"S3Uri": "..."}`）二者只能选其一，不能同时提供。当载荷超过 256 KiB 时，请通过 `Input.S3Uri` 传递提示词；使用 `Input` 时若省略 `ContentType`，Step Functions 会采用 S3 对象的内容类型。同样，指定 `Output.S3Uri` 会将模型响应写入 Amazon S3，并用指向该 S3 位置的引用替换内联的状态输出，从而使状态历史保持在 Step Functions 的载荷限制之内。请注意，Step Functions 不会验证 `Body` 中特定于模型的内容。
- **`CreateModelCustomizationJob` 与 `CreateModelCustomizationJob.sync`。** 创建微调作业以定制基础模型。在使用请求-响应模式时采用 `CreateModelCustomizationJob`，在使用“运行作业（`.sync`）”模式时采用 `CreateModelCustomizationJob.sync`，这样 Step Functions 会自动等待训练完成。

出于安全考虑，当设计阶段就已知模型 ID 时，应将状态机的 IAM 执行角色限定于特定的模型 ARN，而不是使用通配符。`InvokeModel` 状态需要对目标 `foundation-model` 或 `provisioned-model` ARN 拥有 `bedrock:InvokeModel` 权限；而 `CreateModelCustomizationJob.sync` 还需要 `bedrock:GetModelCustomizationJob`、`bedrock:StopModelCustomizationJob`，以及对定制服务角色的 `iam:PassRole` 权限。

### Amazon Bedrock Flows 与不可变部署

Amazon Bedrock Flows 允许开发人员以可视化或编程方式，将提示词、基础模型、知识库和 AWS Lambda 函数链接为端到端的生成式 AI 工作流，并在节点之间传递数据。AWS 指南中记载的示例包括：查询知识库以获取团队地址并调用 Lambda 节点发送邀请、根据文档和日志排查错误、将销售指标汇总为报告，以及总结数据集摄取失败的情况。Flows 支持异步执行（`flow executions`）、护栏、对话式交互以及跨账户 Lambda 调用。

Flows 遵循严格的三阶段部署生命周期，旨在实现安全的发布与回滚：

1. **创建并准备。** 定义流的名称、描述、IAM 权限和底层节点资源（例如 Lambda 函数），将节点输出连接到下游输入，并准备工作草稿，使更改在迭代测试中生效。
2. **发布不可变版本。** 测试通过后，发布一个版本。版本会在创建时捕获流定义的不可变快照。
3. **通过别名部署。** 创建一个指向已测试版本的别名，并将应用程序配置为针对该别名调用 `InvokeFlow`。若要升级到较新版本或恢复到之前的版本，只需更新别名的路由配置，无需重新部署应用程序代码。

提示词管理采用与之互补的版本模型：保存编辑会更新一个可变的草稿版本，而发布则会创建一个不可变的版本快照，使应用程序能够比较配置，并在提示词版本之间安全切换。

### 使用 Amazon Bedrock 会话管理 API 持久化状态

虽然 Bedrock Agents 会通过 `InvokeAgent` 特定于代理的 `sessionId` 自动跟踪对话上下文，但使用 LangGraph 或 LlamaIndex 等开源框架构建的应用程序，通常需要在人工介入的暂停、多步骤工作流或故障之间保存持久化检查点。Amazon Bedrock 会话管理 API（预览版）提供托管的状态和上下文持久化，无需自行构建或扩展数据库层。请注意，会话只能通过 Bedrock API 和 AWS SDK 进行管理，不能通过 AWS 管理控制台管理。

会话生命周期包含四项操作：

1. **创建会话**（`CreateSession`）：对话开始时调用，接收或指定会话 ID。
2. **存储交互与检查点**：使用 `CreateInvocation` 将相关轮次分组，并使用 `PutInvocationStep` 保存细粒度的状态快照（同时支持文本和图像）。
3. **检索上下文并检查故障**：使用 `GetSession`、`ListInvocations` 和 `GetInvocationStep`。
4. **结束或删除会话**：使用 `EndSession`（冻结写入，同时保持内容可读）或 `DeleteSession`（删除会话及其所有已存储的数据）。

对于 LangGraph 应用程序，`BedrockSessionSaver` 类（来自 `langchain-aws` 中的 `langgraph_checkpoint_aws.saver`）直接基于这些 API 实现了 LangGraph 的 `CheckpointSaver`。访问通过 IAM 控制，数据和元数据默认使用 AWS 托管密钥加密，也可以选择使用客户托管的 AWS KMS 密钥进行加密（调用方需要 KMS 权限）。请牢记四项服务配额：单个会话中所有调用的调用步骤总数最多为 1,000 个，每个调用步骤最大 50 MB，空闲会话超时时间为 1 小时（`IdleSession Timeout`），以及在 30 天保留期后自动删除。

### 组合使用 Flows、Step Functions 与 Lambda 节点

在 Step Functions 与 Bedrock Flows 之间做出选择，取决于集成的范围。当生成式 AI 步骤嵌入到更广泛的 AWS 基础设施流水线中时，Step Functions 更为合适，例如在训练后验证之前运行 `CreateModelCustomizationJob.sync`，或将超过 256 KiB 的 S3 载荷传递给 `InvokeModel`。当需要在版本化、通过别名路由的 `InvokeFlow` 端点之后串联提示词、知识库、护栏以及轻量级 Lambda 粘合节点（例如获取 CRM 记录、发送邀请或更新资源）时，Bedrock Flows 更为合适。

## 实践运作方式

对于每晚运行的合规批处理流水线，请使用 Step Functions 的 `Task` 状态，并结合 Bedrock 优化的 `invokeModel` 集成，将 `Input` 和 `Output` 都指向 Amazon S3 URI，使超过 256 KiB 的载荷永远不会经过状态历史：

```json
{
  "Comment": "Batch compliance summarization via Bedrock S3 integration",
  "StartAt": "SummarizeFiling",
  "States": {
    "SummarizeFiling": {
      "Type": "Task",
      "Resource": "arn:aws:states:::bedrock:invokeModel",
      "Arguments": {
        "ModelId": "amazon.titan-text-express-v1",
        "ContentType": "application/json",
        "Accept": "application/json",
        "Input": {
          "S3Uri": "{% 's3://compliance-inputs-111122223333/' & $states.input.fileKey %}"
        },
        "Output": {
          "S3Uri": "{% 's3://compliance-outputs-111122223333/' & $states.input.outputKey %}"
        }
      },
      "End": true
    }
  }
}
```

将该状态机与一个限定范围的 IAM 策略配合使用：该策略仅授予 `arn:aws:bedrock:us-east-1::foundation-model/amazon.titan-text-express-v1` 的 `bedrock:InvokeModel` 权限（避免使用通配符），并授予对这两个存储桶的 S3 读写权限。对于 LangGraph 入职助手，请实例化 `BedrockSessionSaver`，以便在每个步骤持久化检查点；并针对“知识库加 Lambda 发送邀请邮件”这一步调用 Bedrock Flow 别名，使提示词或流的更新通过别名路由变更来推出，而无需进行代码部署。

### 集成与状态选项对比

|| 机制 | 主要用例 | 状态或载荷处理 | 部署与生命周期 |
||---|---|---|---|
|| Step Functions `bedrock:invokeModel` | 基础设施工作流和大型批处理载荷 | `Body` 最大 256 KiB，或通过 `Input`/`Output` 的 `S3Uri` 使用 S3 | 状态机版本和 IAM 执行角色 |
|| Step Functions `CreateModelCustomizationJob.sync` | 自动化模型微调流水线 | 在下一个状态之前等待作业完成 | 需要 `GetModelCustomizationJob`、`StopModelCustomizationJob`、`iam:PassRole` |
|| Amazon Bedrock Flows | 串联提示词、知识库、基础模型和 Lambda 节点 | 在相互连接的图节点之间传递数据 | 工作草稿 -> 不可变版本 -> 别名路由（`InvokeFlow`） |
|| 提示词管理版本 | 复用并治理提示词模板 | 可变草稿与不可变版本快照 | 从应用或 Flows 中引用提示词 ARN 和版本 |
|| Bedrock 会话管理 API | 为 LangGraph 或 LlamaIndex 提供持久化状态 | 最多 1,000 个步骤（每个 50 MB）、1 小时空闲、30 天保留 | 仅限 API 和 SDK（无控制台）；`EndSession` 冻结写入 |

:::predict 证据：团队需要可重复的提示词工作流，但当前提示词直接在控制台中编辑，生产行为也因此在没有应用发布的情况下发生了变化。团队应如何调整？
将提示词纳入版本控制，并让应用引用获批的提示词版本。在推广之前，使用有代表性的输入测试变更后的版本，同时保留先前版本以便回滚。这样审查者可以明确变更范围，也能将提示词迭代与未追踪的控制台编辑分开管理。
:::

```oca-lab
{
  "id": "prompt-release",
  "type": "branch",
  "title": "审查提示词变更",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "支持团队在控制台中更改了 Bedrock 提示词。生产环境使用该提示词前，应先执行哪个发布步骤？",
      "choices": [
        {
          "label": "将有版本记录的候选版本与有代表性的支持请求进行比较，然后推广获批版本。",
          "verdict": "best",
          "outcome": "审查者可以在推广前检查变更及其结果。",
          "explain": "有版本记录的候选版本可提供明确的审查点和回滚点。",
          "next": "second"
        },
        {
          "label": "立即让生产环境使用草稿，然后评估客户反馈。",
          "verdict": "avoid",
          "outcome": "未经审查的行为会先影响客户。",
          "explain": "草稿可能在没有受控发布决策的情况下发生变化。"
        }
      ]
    },
    "second": {
      "prompt": "某个提示词候选版本通过了初步审查。发布负责人接下来应怎么做？",
      "choices": [
        {
          "label": "推广已审查的版本，并保留先前版本以便回滚。",
          "verdict": "best",
          "outcome": "此次发布有获批的目标版本和恢复路径。",
          "explain": "推广应在审查后进行，先前版本可用于恢复。",
          "next": ""
        },
        {
          "label": "在推出之前删除先前版本。",
          "verdict": "avoid",
          "outcome": "回滚目标将不再可用。",
          "explain": "保留已知版本有助于从生产回归中恢复。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **向 Step Functions 的 `InvokeModel` 同时传递 `Body` 和 `Input`。** 优化集成只允许二者选其一，绝不能同时使用；只要载荷超过 256 KiB，就应使用 `Input.S3Uri`。
- **期望 Step Functions 验证 `Body` 的内容。** Step Functions 会将 `Body` 直接传递给 Bedrock，而不会验证特定于模型的参数，因此格式错误的载荷会在调用时失败。
- **在生产环境中调用 Bedrock Flow 的工作草稿。** 应始终发布不可变版本，并将别名指向该版本，以便通过切换别名路由配置来升级或回滚。
- **在 AWS 管理控制台中查找 Bedrock 会话。** 会话管理 API 仅可通过 Bedrock API、AWS SDK（或 `BedrockSessionSaver`）使用，控制台中没有相关界面。
- **混淆 `EndSession` 与 `DeleteSession`。** `EndSession` 会阻止新的写入，同时保留历史记录以供审计或调试，而 `DeleteSession` 则会删除会话及其所有数据。
- **忽视 Step Functions 中 `bedrock-runtime` 的通配符策略。** 自动生成的控制台策略虽然方便，但生产环境的状态机应将 `bedrock:InvokeModel` 限定在明确的模型 ARN 范围内。
:::

:::exam-lens 考试重点
- 了解两种 Step Functions 优化的 Bedrock 集成（`InvokeModel` 的 256 KiB `Body` 与 `Input`/`Output` `S3Uri` 两种方式，以及 `CreateModelCustomizationJob` 及其 `.sync` 模式）及其所需的 IAM 操作。
- 了解 Bedrock Flows 与提示词管理的生命周期：可变的工作草稿、不可变的已发布版本快照，以及用于 `InvokeFlow` 升级和回滚的别名路由。
- 了解会话管理 API 的工作流（`CreateSession`、`CreateInvocation`、`PutInvocationStep`、`GetSession`、`ListInvocations`、`GetInvocationStep`、`EndSession`、`DeleteSession`）及其配额（1,000 个步骤、每个步骤 50 MB、1 小时空闲超时、30 天保留）。
- 了解适用于 LangGraph 的 `BedrockSessionSaver`，与 Bedrock Agents（`InvokeAgent`）内部自动管理 `sessionId` 之间的区别。
:::

## 总结

- 使用 Step Functions 优化的 Bedrock 集成，在更广泛的 AWS 流水线中编排 `InvokeModel`（超过 256 KiB 时通过 S3 卸载载荷）以及 `.sync` 微调作业。
- 使用 Bedrock Flows 连接提示词、基础模型、知识库和 Lambda 节点，并将不可变版本部署在别名之后，以实现无需修改代码的回滚。
- 使用提示词管理的草稿进行迭代，使用不可变的版本快照保证生产环境的稳定性。
- 使用 Bedrock 会话管理 API（或 LangGraph 中的 `BedrockSessionSaver`）持久化多步骤的文本和图像检查点，并通过 IAM 访问控制和 KMS 加密加以保护。
- 遵守会话限制：1,000 个步骤、每个步骤 50 MB、1 小时空闲超时，以及 30 天后自动删除。
