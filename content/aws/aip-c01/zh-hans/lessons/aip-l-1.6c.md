---
id: aip-l-1.6c
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.6
lang: zh-hans
title: 提示链、Amazon Bedrock Flows、会话与 Step Functions
summary: 使用 Amazon Bedrock Flows 和 AWS Step Functions 编排多步生成式 AI 工作流，并借助 Bedrock 会话管理 API 持久化对话检查点。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows.html
  title: Build an end-to-end generative AI workflow with Amazon Bedrock Flows
  checked: 2026-12-06
  expect:
  - working draft of the flow
  - routing configuration of the alias
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/flows-how-it-works.html
  title: How Amazon Bedrock Flows works
  checked: 2026-12-06
  expect:
  - connecting nodes
  - Node types for your flow
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/sessions.html
  title: Store and retrieve conversation history and context with session management APIs
  checked: 2026-12-06
  expect:
  - PutInvocationStep API operations
  - BedrockSessionSaver class
- url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-bedrock.html
  title: Invoke and customize Amazon Bedrock models with Step Functions
  checked: 2026-12-06
  expect:
  - Amazon Bedrock optimized integration
  - Task state definition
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
一家旅行科技公司正从单轮提示词转向两类复杂的工作流。第一类工作流将提示词生成、针对已批准行程的知识库查询，以及用于发送确认邮件的 AWS Lambda 函数串联起来，同时要求在无需修改客户端代码的情况下实现安全的版本发布和回滚。第二类工作流驱动一个基于 LangGraph 构建的多轮行程规划器，它可以在对话中途暂停、在断线后保持状态、在每一步保存文本和图像输入的检查点，并在恢复时无需让旅行者重复提供偏好。与此同时，一条已基于 AWS Step Functions 构建的运营批处理流水线，需要以超过 256 KiB 的大型 JSON 载荷调用 Amazon Bedrock。对于架构的每个部分，您都必须在 Amazon Bedrock Flows、AWS Step Functions 和 Amazon Bedrock 会话管理 API 之间做出选择。
:::

## 核心知识

### 使用 Amazon Bedrock Flows 编排提示链

**Amazon Bedrock Flows** 允许您将基础模型、提示词、知识库以及 AWS Lambda 等 AWS 服务链接为端到端的生成式 AI 工作流，可使用控制台中的可视化构建器，也可使用 API（`CreateFlow`、`UpdateFlow`、`InvokeFlow`）。Flow 中的每个步骤都是一个**节点**，您通过将一个节点的输出路由到下一个节点的输入来连接节点，并使用**表达式**提取整个输入中的相关部分。

标准的 Flow 生命周期分为三个阶段：

1. **创建并连接。** 定义 IAM 权限，准备诸如 Lambda 函数、知识库和提示词等支撑资源，添加节点（例如提示词节点、知识库节点和 Lambda 函数节点），并将节点输出连接到输入。
2. **测试工作草稿。** 准备 Flow，使近期的编辑应用到 **Flow 的工作草稿**中，然后使用示例输入调用它以验证输出。
3. **发布不可变版本并部署别名。** 发布一个**版本**，以冻结 Flow 定义的不可变快照，然后创建一个指向该版本的**别名**。应用程序通过别名调用 `InvokeFlow`；若要升级或回滚，应更新**别名的路由配置**，而不是重新部署应用代码。

Flow 同时支持同步调用和异步 Flow 执行、跨账户 Lambda 调用、护栏以及对话式 Flow。定价取决于每个节点所调用的底层资源（例如提示词节点中的基础模型用量）。

### 借助 AWS Step Functions 优化集成进行编排

当某个工作流已经依赖 **AWS Step Functions** 状态机，或需要在推理之外进行精细的编排时，Step Functions 为两个 API 提供了 **Amazon Bedrock 优化集成**：

- **`InvokeModel`（`arn:aws:states:::bedrock:invokeModel`）。** 对文本、图像和嵌入模型运行推理。您必须传入 `ModelId`，以及 `Body`（最多 256 KiB，直接传递，不经过 Step Functions 校验）或 `Input`（`S3Uri`）之一。`Input` 和 `Output`（`S3Uri`）是 Step Functions 集成字段，原生 Bedrock API 中并不存在。当载荷超过 256 KiB 时，请使用带有 `S3Uri` 的 `Input`（如果省略 `ContentType`，Step Functions 会从 S3 输入中推断它），并指定带有 `S3Uri` 的 `Output`，以便将大型模型响应写入 S3，并用 S3 引用替换状态输出的正文。
- **`CreateModelCustomizationJob` 与 `CreateModelCustomizationJob.sync`。** 使用“请求-响应”或“运行作业（`.sync`）”集成模式启动微调作业，两者的 API 字段完全相同。

出于安全考虑，Step Functions 会在控制台中生成最小权限的 IAM 执行角色，并建议将 IAM 策略范围限定到特定的基础模型、自定义模型或预置模型 ARN，而不是使用通配符；在启动定制作业时，还需要 `iam:PassRole` 权限。

|| 能力 | Amazon Bedrock Flows | AWS Step Functions + Bedrock | Bedrock 会话管理 API |
||---|---|---|---|
|| 主要用途 | 通过可视化和 API 方式链接提示词、知识库、FM 和 Lambda | 通用 AWS 工作流编排，调用 `InvokeModel` 或定制作业 | 为开源框架提供持久状态和对话检查点 |
|| 关键抽象 | 节点、表达式、工作草稿、不可变版本、别名 | 状态机 `Task` 状态、`Body` 或 `S3Uri` 的 `Input`/`Output`、`.sync` 作业 | `CreateSession`、`CreateInvocation`、`PutInvocationStep`、`BedrockSessionSaver` |
|| 载荷与规模限制 | 取决于所连接的节点服务和 Flow 配额 | `Body` 最多 256 KiB；更大的载荷通过 `S3Uri` 的 `Input` 和 `Output` 处理 | 每个会话 1,000 个调用步骤，每步 50 MB，1 小时空闲超时，保留 30 天 |
|| 内置版本控制 | 不可变版本以及 `InvokeFlow` 别名路由 | 状态机版本和别名 | 托管的会话生命周期（`EndSession`、`DeleteSession`） |

### 使用会话管理 API 管理对话状态

使用 **LangGraph** 和 **LlamaIndex** 等开源框架构建的生成式 AI 应用，在为多步对话实现自定义数据库持久化时常常遇到困难。Amazon Bedrock **会话管理 API**（预览版）直接将检查点存储在 Bedrock 中，从而无需构建或扩展自定义的状态后端。

借助会话管理 API，您的应用可以：

- 为迭代测试和人机协同工作流保存工作流阶段的检查点。
- 恢复被中断或失败的多步对话（包括文本和图像），而无需迫使用户重新输入上下文。
- 检查会话日志，以调试工作流故障。

该 API 生命周期包含六项核心操作（仅限 API/SDK，无法通过 AWS 管理控制台管理）：

1. **`CreateSession`** 在对话开始时初始化会话 ID。
2. **`CreateInvocation`** 将会话内的相关交互分组，**`PutInvocationStep`** 则为每个步骤存储细粒度的检查点（文本和图像）。
3. **`GetSession`**、**`ListInvocations`** 和 **`GetInvocationStep`** 检索元数据和检查点详情，以便恢复或调试。
4. **`EndSession`** 将对话标记为已完成，使数据仍可读取，但无法再添加新的步骤；**`DeleteSession`** 则会删除会话及其全部数据。

对于 LangGraph 应用，请使用 `langgraph_checkpoint_aws.saver` 中的 **`BedrockSessionSaver`** 类（它是 LangGraph `CheckpointSaver` 的自定义实现）。请注意与 **Amazon Bedrock Agents** 之间的架构区别：如果您使用 Bedrock Agents，服务会通过 `InvokeAgent` 上的 `sessionId` 参数自动管理对话历史，因此您无需调用独立的会话管理 API。

### 会话的安全、加密与配额

由于会话是 Amazon Bedrock 资源，因此通过 IAM 策略控制对其的访问。默认情况下，Amazon Bedrock 使用 AWS 托管密钥对会话数据和元数据进行加密；您也可以在创建会话时指定**客户托管的 AWS KMS 密钥**（创建会话的 IAM 用户或角色必须具有使用该 KMS 密钥的权限）。在设计长期运行的工作流时，请牢记以下文档化的配额：

- **每个会话在所有调用中的最大调用步骤数：** 1,000 步。
- **每个调用步骤的最大大小：** 50 MB。
- **IdleSession Timeout（空闲会话超时）：** 1 小时。
- **保留期：** 会话数据在 30 天后自动删除。

## 实践运作方式

对于通过 AWS Step Functions 调用 Amazon Bedrock 且载荷超过 256 KiB 的运营批处理流水线，状态机使用 Amazon Bedrock 优化集成的 `Task` 状态，并带有 `Input` 和 `Output` 的 `S3Uri` 字段，而不使用内联 `Body`。对于较小的内联提示词，`Task` 状态会直接传递 `Body`。下面是一个有效的 Step Functions `Task` 状态定义，使用了为优化集成所记录的 `Input` 和 `Output` S3 扩展：

```json
{
  "Type": "Task",
  "Resource": "arn:aws:states:::bedrock:invokeModel",
  "Arguments": {
    "ModelId": "cohere.command-text-v14",
    "Input": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/requests/large-prompt.json"
    },
    "Output": {
      "S3Uri": "s3://travel-ops-prompts-111122223333/responses/large-output.json"
    },
    "Accept": "application/json"
  },
  "End": true
}
```

与此同时，基于 LangGraph 构建的交互式行程工作流使用 `BedrockSessionSaver`（由 `CreateSession`、`CreateInvocation` 和 `PutInvocationStep` 支撑），在每次目的地更新后保存文本和图像检查点；而邮件确认流水线则作为 Amazon Bedrock Flow 运行，它通过一个别名连接提示词节点、知识库节点和 Lambda 函数节点，因此版本升级只需调整别名的路由配置。

:::predict Step Functions 请求正文超过 256 KiB，而 LangGraph 对话需要在图像检查点中断后恢复；哪些存储与编排选项适用？
对于超大模型请求和响应，使用优化版 Bedrock 集成的 `Input` 和 `Output` `S3Uri` 字段。对于 LangGraph 检查点，使用 Bedrock Session Management APIs 和框架的 `BedrockSessionSaver`。第一项需求涉及通过 Step Functions 任务传输负载，其内联 `Body` 上限为 256 KiB。第二项需求涉及持久化对话状态，包括图像检查点，而不是单次推理负载。应将这两种职责区分开来。将会话视为永久记录前，应检查会话保留策略和配额；如果配置了客户管理的加密，则应授予创建角色对所选 KMS 密钥的权限。Flow 别名可以管理工作流版本，但不能替代会话检查点存储。
:::

```oca-lab
{
  "id": "aip16c-branch-01",
  "type": "branch",
  "title": "路由大型工作流请求",
  "start": "payload",
  "nodes": {
    "payload": {
      "prompt": "一个 Step Functions Bedrock 任务接收 300 KiB 的提示词，并且必须写入大型响应。任务应如何传递数据？",
      "choices": [
        {
          "label": "将请求和响应放入 S3，并使用 Input 和 Output S3Uri 字段。",
          "verdict": "best",
          "outcome": "该任务使用了文档说明的大型负载传递路径。",
          "explain": "内联 Body 的上限为 256 KiB。",
          "next": "state"
        },
        {
          "label": "将完整请求保留在内联 Body 字段中。",
          "verdict": "avoid",
          "outcome": "该任务超出了内联负载上限。",
          "explain": "请求大于 256 KiB。"
        }
      ]
    },
    "state": {
      "prompt": "随后，LangGraph 对话在图像审查期间中断，稍后必须恢复。应用应使用什么作为对话检查点？",
      "choices": [
        {
          "label": "发布另一个 Flow 版本，并期望它保留对话状态。",
          "verdict": "avoid",
          "outcome": "工作流版本无法提供所需的检查点。",
          "explain": "Flow 版本管理与会话持久化用途不同。"
        },
        {
          "label": "将 BedrockSessionSaver 与 Session Management APIs 配合使用。",
          "verdict": "best",
          "outcome": "该框架可以持久化并恢复检查点状态。",
          "explain": "会话步骤可以包含文本和图像。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 Step Functions 的 `Body` 中传递超过 256 KiB 的载荷。** 优化的 `InvokeModel` 的 `Body` 参数将载荷上限设为 256 KiB；对于更大的输入，请使用 `Input` 的 `S3Uri` 字段，并使用 `Output` 的 `S3Uri` 字段将响应卸载到 S3。
- **尝试在 AWS 管理控制台中管理 Bedrock 会话。** 会话管理 API 只能通过 Amazon Bedrock API 和 AWS SDK 访问，控制台中无法使用。
- **在 `EndSession` 之后调用 `PutInvocationStep`。** 结束会话会将其冻结，仅供只读检查和调试；会话结束后，无法再追加额外的调用或步骤。
- **为 Amazon Bedrock Agents 构建自定义的会话管理调用。** Bedrock Agents 会通过 `InvokeAgent` 中的 `sessionId` 自动存储对话上下文；独立的会话管理 API 面向的是 LangGraph 和 LlamaIndex 等开源框架。
- **忽视加密会话所需的 KMS 权限。** 在 `CreateSession` 期间指定客户托管的 AWS KMS 密钥会失败，除非调用方的 IAM 身份具有使用该密钥的权限。
:::

:::exam-lens 考试重点
- 区分何时使用 **Amazon Bedrock Flows**（使用表达式链接提示词、知识库、FM 和 Lambda，涉及工作草稿、不可变版本以及通过 `InvokeFlow` 进行别名路由），以及何时使用 **AWS Step Functions** 优化集成（带 `Body` <= 256 KiB 或 `S3Uri` 的 `Input`/`Output` 的 `InvokeModel`，以及 `CreateModelCustomizationJob.sync`）。
- 了解会话管理 API 的工作流（`CreateSession`、`CreateInvocation`、`PutInvocationStep`、`GetSession`/`ListInvocations`/`GetInvocationStep`、`EndSession`、`DeleteSession`），以及用于 LangGraph 的 `BedrockSessionSaver`。
- 熟记会话的配额和行为：每个会话 1,000 步、最大步骤大小 50 MB、1 小时空闲超时、30 天自动保留，以及 AWS 托管或客户托管的 KMS 加密。
- 记住 Step Functions 不会校验 `Body` 中特定于模型的载荷内容，并且最小权限的 IAM 策略应指定确切的基础模型或预置模型 ARN，而非使用通配符。
:::

## 总结

- Amazon Bedrock Flows 使用表达式连接提示词、知识库和 Lambda 节点，并通过不可变版本和别名经由 `InvokeFlow` 实现安全发布。
- Step Functions 通过 `InvokeModel`（内联 `Body` 最多 256 KiB，或 S3 的 `Input`/`Output`）以及 `CreateModelCustomizationJob`（支持 `.sync`）与 Bedrock 集成。
- 会话管理 API 为 LangGraph（`BedrockSessionSaver`）和 LlamaIndex 等开源代理框架持久化多步的文本和图像检查点。
- 会话强制执行 IAM 访问控制、可选的客户托管 KMS 加密、1,000 步和 50 MB 限制、1 小时空闲超时以及 30 天保留期。
- Amazon Bedrock Agents 通过 `InvokeAgent` 上的 `sessionId` 自动处理对话状态，这与独立的会话管理 API 是分开的。
