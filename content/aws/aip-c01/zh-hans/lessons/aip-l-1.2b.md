---
id: aip-l-1.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-1.2
lang: zh-hans
title: 灵活切换模型、跨区域推理与弹性工作流
summary: 借助 AWS AppConfig 和推理配置文件解耦模型选择，使用跨区域推理实现跨区域扩展，并在 Step Functions 中构建弹性错误处理。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/appconfig/latest/userguide/what-is-appconfig.html
  title: What is AWS AppConfig?
  checked: 2026-12-06
  expect:
  - AI model invocation configurations
  - StartConfigurationSession
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/cross-region-inference.html
  title: Route model inference requests across AWS Regions with cross-Region inference
  checked: 2026-12-06
  expect:
  - Global cross-Region inference
  - additionalEventData.inferenceRegion
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/geographic-cross-region-inference.html
  title: Geographic cross-Region inference
  checked: 2026-12-06
  expect:
  - bedrock:InferenceProfileArn
  - CreateModelInvocationJob
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles.html
  title: Set up a model invocation resource using inference profiles
  checked: 2026-12-06
  expect:
  - Application inference profiles
  - system-defined
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-06
  expect:
  - JitterStrategy
  - States.TaskFailed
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
一个面向全球客户的支持平台上个月发生了两起事故。第一起是推理流量激增，触及了 `us-east-1` 的区域容量上限；由于模型 ID 被硬编码，运维人员无法在不进行完整 CI/CD 代码部署的情况下转移流量。第二起是模型端点超时，编排工作流立即崩溃，而没有带抖动地重试，也没有切换到更轻量的备用路径。您需要重新设计模型访问方式，使团队无需重新部署代码即可动态切换模型，在合规规则范围内跨区域分发推理，并在 AWS Step Functions 中妥善处理故障。
:::

## 核心知识

### 借助 AWS AppConfig 解耦模型配置

在应用代码中硬编码模型标识符和推理设置，会拖慢事件响应。AWS AppConfig 允许您在生产环境中更新应用行为而无需重新部署代码，其中包括功能标志、自由格式配置、AI 模型调用配置（将模型标识符、推理参数、消息和自定义参数存储为强类型数据），以及 AI 提示词配置（作为独立的、带版本的工件进行管理）。

AWS AppConfig 在灵活性之外还提供内置的安全控制：

- **验证器与部署策略。** 语法和语义验证器会在推出之前检查载荷，部署策略则以渐进方式推出变更。
- **自动回滚。** AppConfig 与 Amazon CloudWatch、Datadog、New Relic 及其他可观测性工具集成，一旦告警触发，即可自动回滚配置。
- **快速检索。** 运行在 EC2、Lambda、ECS 或 EKS 上的应用，可以从 AWS AppConfig Agent 提供的本地端点获取缓存配置，也可以直接通过 `StartConfigurationSession` 和 `GetLatestConfiguration` 获取。
- **实验。** 团队可以使用功能标志处理方式运行 A/B 测试和渐进式推出，同时将分配数据导出到 Amazon Redshift、Snowflake 或 Databricks。

### 用于路由和成本跟踪的推理配置文件

您的 AppConfig 配置无需直接调用单区域基础模型 ARN，而是可以引用 Amazon Bedrock 推理配置文件。推理配置文件定义了一个模型，以及可以将请求路由到的一个或多个 AWS 区域。Amazon Bedrock 支持两种类型：

- **跨区域（系统定义）推理配置文件。** 由 AWS 预先定义，用于将某个模型的请求分发到多个区域。
- **应用推理配置文件。** 由您创建，用于在 CloudWatch 中跟踪用量指标，并通过标签分摊按需成本。应用推理配置文件既可以指向单个区域中的基础模型，也可以指向跨多个区域的系统定义跨区域推理配置文件。

您可以将推理配置文件传递给 `InvokeModel`、`InvokeModelWithResponseStream`、`Converse`、`ConverseStream`、批处理作业（`CreateModelInvocationJob`）、代理（`CreateAgent` 的 `foundationModel`）、知识库、模型评估、Prompt management 以及 Bedrock Flows。定价始终按您发起 API 调用时所在的区域计算，且不收取额外的路由费用。请注意，推理配置文件目前不支持 Provisioned Throughput。

### 地理跨区域推理与全球跨区域推理

选择系统定义的跨区域推理配置文件时，您需要根据合规和成本优先级，在地理路由与全球路由之间做出选择：

|| 功能 | 地理跨区域推理 | 全球跨区域推理 |
||---|---|---|
|| 数据驻留 | 位于地理边界之内（例如美国、欧盟、亚太） | 全球任何受支持的 AWS 商业区域 |
|| 路由范围 | 地理配置文件中定义的 AWS 区域 | 所有受支持的 AWS 商业区域 |
|| 成本 | 调用区域的标准定价 | 约节省 10% |
|| SCP 配置 | 允许所有目标区域，或添加 `bedrock:InferenceProfileArn` 例外 | 允许 `"aws:RequestedRegion": "unspecified"` |
|| 最佳适用场景 | 数据驻留和合规类工作负载 | 不受地理边界限制的成本优化 |

两种选项下，流量都会保留在 AWS 网络中并进行传输加密，并且无需在您的账户中手动启用目标区域。CloudTrail 会在源区域记录每个请求，并通过 `additionalEventData.inferenceRegion` 显示推理实际执行的位置。对于需要滥用检测存储的模型，提示词和输出会存储在目标区域中。

对于地理跨区域推理，请特别留意 IAM 和 AWS Organizations 服务控制策略（SCP）。IAM 策略必须同时授予地理前缀推理配置文件 ARN（例如 `us.`）上的 `bedrock:InvokeModel` 权限，以及源区域和每个候选目标区域中基础模型 ARN 上的该权限，并可选择使用 `bedrock:InferenceProfileArn` 条件键加以限定。由于 `bedrock:InferenceProfileArn` 会在基础模型评估中填充（而推理配置文件评估本身则不会），因此区域拒绝类 SCP 可以通过 `bedrock:InferenceProfileArn` 豁免跨区域路由，而无需向所有其他 AWS 服务开放目标区域。

### 借助 Step Functions Retry 与 Catch 实现弹性编排

即使使用跨区域推理，AWS 仍建议在应用中增加有界重试，以及多区域或多模型的备用机制，以达到可用性目标。在 AWS Step Functions 中，`Task`、`Parallel` 和 `Map` 状态支持 `Retry` 和 `Catch` 数组，用于实现弹性错误处理和工作流断路器：

- **带抖动的有界重试。** 每个重试器都需指定 `ErrorEquals`、`IntervalSeconds`、`MaxAttempts`、`BackoffRate`，以及可选的 `MaxDelaySeconds`（用于限制指数增长）和 `JitterStrategy`（`FULL` 或 `NONE`）。将 `JitterStrategy` 设置为 `FULL`，可使等待时间在 0 到计算出的间隔之间随机化，从而防止同步的重试风暴。
- **通过 Catch 实现备用路径。** 重试耗尽之后，或没有任何重试器匹配时，Step Functions 会按顺序扫描 `Catch` 条目，并转换到 `Next` 指定的备用状态（例如调用备份模型，或返回优雅降级的缓存消息）。使用 `ResultPath` 可在保留原始状态输入的同时写入错误 `Cause` 对象，而不是用 `$` 覆盖输入。
- **错误匹配规则。** 可匹配 `States.TaskFailed`（除 `States.Timeout` 之外的所有任务错误）、`States.Timeout`、`Lambda.ServiceException`、`Lambda.SdkClientException`、`Lambda.TooManyRequestsException` 或 `Sandbox.Timedout`。`States.ALL` 应作为独立的最后一项保留使用，并请记住，`States.ALL` 永远不会捕获 `States.Runtime` 或 `States.DataLimitExceeded`（不过 `States.DataLimitExceeded` 可以显式指定）。

## 实践运作方式

支持平台将活动模型标识符（例如美国地理推理配置文件 ID）和推理参数存储在 AWS AppConfig 的 AI 模型调用配置中。Lambda 工作节点从本地 AWS AppConfig Agent 读取该配置，并在 Step Functions 状态机中调用 Bedrock。

为防范限流或超时，Step Functions 的 `Task` 状态定义了带完全抖动的有界指数退避，并通过 `Catch` 转换优雅地降级到二级备用状态：

```json
{
  "Comment": "Resilient model invocation with Retry and Catch fallback",
  "StartAt": "InvokePrimaryModel",
  "States": {
    "InvokePrimaryModel": {
      "Type": "Task",
      "Resource": "arn:aws:lambda:us-east-1:111122223333:function:InvokeBedrock",
      "TimeoutSeconds": 10,
      "Retry": [
        {
          "ErrorEquals": [
            "Lambda.TooManyRequestsException",
            "Lambda.ServiceException",
            "States.Timeout"
          ],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2.0,
          "MaxDelaySeconds": 8,
          "JitterStrategy": "FULL"
        }
      ],
      "Catch": [
        {
          "ErrorEquals": [
            "States.TaskFailed",
            "States.Timeout"
          ],
          "ResultPath": "$.errorInfo",
          "Next": "FallbackModelOrStaticReply"
        }
      ],
      "End": true
    },
    "FallbackModelOrStaticReply": {
      "Type": "Pass",
      "Result": "Our assistant is experiencing high demand. Please retry shortly.",
      "End": true
    }
  }
}
```

如果 `InvokeBedrock` 遇到暂时性限流，Step Functions 会使用上限为 8 秒的 `FULL` 抖动最多重试三次。如果故障持续存在，或 10 秒的 `TimeoutSeconds` 限制已经到期，`Catch` 块会将输入保留在 `$.errorInfo` 下，并干净地路由到 `FallbackModelOrStaticReply`；同时，AppConfig 验证器和 CloudWatch 告警会保护模型切换免受错误部署的影响。

:::predict 计划工作负载期间，已配置的模型受到限流。现有跨区域配置文件，但请求包含受监管的客户数据。工作流应立即通过该配置文件重试吗？
首先确认该配置文件和目标区域已获准用于此类数据和工作负载。如果已获准，则按设计执行有界重试并记录推理区域。否则停止处理，显示清晰且可采取行动的失败信息，并将问题转交服务负责人。
:::

将模型切换视为具有明确契约的配置变更。应用应读取经过验证的配置，记录处理请求的模型和推理配置文件，并保留先前已知良好的配置以便回滚。AWS AppConfig 可以分发配置，但不能证明新模型会生成可接受的回答。变更设置前，应使用同一组经过评审的示例对拟用目标进行测试。变更记录应标明负责人、验证证据、预期影响和回滚触发条件。

跨区域推理可以帮助在受支持的区域间路由请求，但设计评审必须考虑模型配置文件、数据处理要求以及实际使用的区域。试用后，使用请求元数据和服务记录了解路由行为。在 Step Functions 工作流中，重试前先对错误分类。暂时性服务故障可能适合采用带退避机制的有界重试；无效输入或权限失败需要修正，而不是反复调用。为工作流设置终止路径，记录失败阶段并允许操作员采取措施。这样可以让弹性行为可观测，避免重试掩盖配置故障。

```oca-lab
{
  "id": "aip12b-branch-01",
  "type": "branch",
  "title": "评审运维决策",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "通过 AppConfig 提议更改模型。新设置开始处理请求之前必须完成什么？",
      "choices": [
        {
          "label": "根据经过评审的工作负载验证候选模型，并定义回滚方案。",
          "verdict": "best",
          "outcome": "配置变更有证据支持，也有恢复路径。",
          "explain": "配置分发工具不会验证模型行为。",
          "next": "second"
        },
        {
          "label": "更改模型标识符，并依赖第一条线上请求来验证。",
          "verdict": "avoid",
          "outcome": "用户成了第一批评估样本。",
          "explain": "配置发布前需要先进行验证。"
        }
      ]
    },
    "second": {
      "prompt": "请求在获准的跨区域配置文件上遇到暂时性限流错误。工作流应如何处理？",
      "choices": [
        {
          "label": "无限重试且不记录尝试次数。",
          "verdict": "avoid",
          "outcome": "工作流可能放大故障并掩盖路由情况。",
          "explain": "重试需要有界，并保留运维证据。"
        },
        {
          "label": "应用有界重试策略，并记录所选推理区域。",
          "verdict": "best",
          "outcome": "重试仍然受控且可追踪。",
          "explain": "目标区域已获准时，暂时性错误可以按设计进行重试。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在 IAM 或 SCP 中，对地理配置文件只允许源区域。** 除非 IAM 策略和 SCP 允许目标区域，或包含 `bedrock:InferenceProfileArn` 例外，否则跨区域推理将失败。
- **尝试将 Provisioned Throughput 附加到推理配置文件。** 推理配置文件不支持 Provisioned Throughput。
- **在 Step Functions 重试中省略 `JitterStrategy: "FULL"`。** 不带抖动的指数重试会在并发执行之间同步，从而加剧限流。
- **假定 `States.ALL` 能捕获所有错误。** `States.ALL` 无法捕获 `States.Runtime` 或 `States.DataLimitExceeded`，而 `States.TaskFailed` 不包括 `States.Timeout`。
- **在严格的数据驻留规则下使用全球跨区域推理。** 全球配置文件会路由到全球任何受支持的商业区域；当处理必须保留在美国、欧盟或亚太边界之内时，应选择地理配置文件。
:::

:::exam-lens 考试重点
- 了解何时使用 AWS AppConfig 的 AI 模型调用配置和提示词配置（无需重新部署代码即可动态更新模型和提示词、验证器、基于告警的自动回滚，以及本地 Agent 与 `StartConfigurationSession` 和 `GetLatestConfiguration` 之间的区别）。
- 对比地理跨区域推理（驻留边界、标准定价、目标区域或 `bedrock:InferenceProfileArn` 的 SCP 规则）与全球跨区域推理（全球商业区域、约 10% 的节省、`"aws:RequestedRegion": "unspecified"` 的 SCP）。
- 了解 CloudTrail 会在源区域记录跨区域请求，并通过 `additionalEventData.inferenceRegion` 标识处理发生的位置；了解应用推理配置文件可包装单区域或系统定义的跨区域配置文件，以便按标签跟踪成本。
- 理解 Step Functions 的 `Retry`（`BackoffRate`、`MaxDelaySeconds`、`JitterStrategy`）和 `Catch`（`ResultPath`、`States.TaskFailed`、`States.Timeout`）的执行顺序（重试先于捕获执行）。
:::

## 总结

- 使用带验证器、渐进式推出和告警触发回滚的 AWS AppConfig，将模型标识符、推理参数和提示词与应用代码解耦。
- 使用系统定义的跨区域推理配置文件实现多区域吞吐和弹性；当需要基于标签的成本分摊时，将其包装在应用推理配置文件中。
- 对于区域合规边界，选择地理跨区域推理；如需在全球范围内降低约 10% 的成本，则选择全球跨区域推理，同时确保 IAM 和 SCP 规则相匹配。
- 在 Step Functions 中实现带 `FULL` 抖动的有界重试，以及 `Catch` 备用状态，以便在超时或下游错误期间优雅降级。
