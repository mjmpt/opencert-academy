---
id: dva3-l-1.1d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: 使用 Amazon EventBridge 与 AWS Step Functions 的事件驱动模式
summary: 事件总线、规则与事件模式、计划任务与死信队列，以及何时更适合用 Step Functions 状态机作为协调器。
sources:
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
  title: Amazon EventBridge rules
  checked: 2026-12-13
  expect:
  - rule
  - event bus
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
  title: Amazon EventBridge event patterns
  checked: 2026-12-13
  expect:
  - event pattern
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
  title: Using dead-letter queues in EventBridge
  checked: 2026-12-13
  expect:
  - dead-letter
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-13
  expect:
  - retry
  - catch
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
  title: Choosing workflow type in Step Functions
  checked: 2026-12-13
  expect:
  - express
  - standard
---

:::brief 多步骤履约流程需要分支、等待与补偿
一家物流公司需要对三件事做出响应：来自自有应用的包裹扫描事件、落入 S3 存储桶的文件，以及凌晨 02:00 的夜间作业。每件事都应启动不同的代码，而且一个新团队希望在不改动生产者的情况下添加第四个消费者。随后，该公司还需要一个多步骤的“退回包裹”流程：创建运单标签、等待客户扫描标签、退还付款，并在退款失败时执行补偿操作。您将使用 Amazon EventBridge 满足第一项需求，使用 AWS Step Functions 满足第二项需求。
:::

## 对比 Amazon EventBridge 路由与 AWS Step Functions 工作流

### Amazon EventBridge：总线、事件、规则、目标

Amazon EventBridge 是一个无服务器事件路由器。其核心组件包括：

- **事件（Event）**：表示某事已发生的 JSON 文档。它始终包含 `source`、`detail-type` 和 `detail` 等字段，以及 `time` 和 `account` 等元数据。
- **事件总线（Event bus）**：接收事件的通道。每个账号都有一个接收来自 AWS 服务事件的**默认（Default）**总线。您还可以为自己的应用程序创建**自定义（Custom）**总线，并在合作伙伴总线上接收来自 SaaS 合作伙伴的事件。
- **规则（Rule）**：关联到总线，通过**事件模式（Event pattern）**匹配事件，或按**计划（Schedule）**触发。匹配的事件会被发送到您关联到该规则的目标。
- **目标（Target）**：事件的去向，例如 Lambda 函数、SQS 队列、SNS 主题、Step Functions 状态机、Kinesis 流、API 目标（HTTPS 终端节点）或另一条总线。

规则不会主动轮询。生产者调用 `PutEvents`（或由 AWS 服务自动发出事件），总线评估规则并将事件推送给目标。

### 事件模式

事件模式是一段镜像事件结构的 JSON。当字段值出现在您给出的列表中时即匹配成功。列表表示“任意一项（any of）”。您还可以按前缀、数值范围、字段是否存在等条件进行匹配。

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

该模式仅匹配重量超过 20 公斤的已送达或已退回包裹。其他所有事件都会被此规则忽略，不会给消费者带来任何费用。在总线层过滤比接收所有事件后再在代码中丢弃更便宜、更简单。

### 计划任务

规则也可以按计划运行：**速率（rate）**表达式（`rate(5 minutes)`）或 **cron** 表达式（`cron(0 2 * * ? *)`，共六个字段，规则默认采用 UTC 时间）。EventBridge Scheduler 是较新的服务，支持带自定义时区的一次性和周期性计划任务，但考试指南考察的概念相同：时钟产生事件并启动目标。

### 可靠性：重试与死信队列

当向目标投递失败且遇到可重试错误时，EventBridge 会自动重试。您可以为每个目标配置**重试策略**（事件最大存活时间和最大重试次数），并附加一个**死信队列（DLQ）**，即用于接收无法投递事件的 SQS 队列。如果不配置 DLQ，超过重试次数仍无法投递的事件将被丢弃。请记住这一区别：EventBridge 的 DLQ 捕获的是投递到目标过程中的**投递**失败；在目标代码内部发生的失败由目标自行负责（例如 Lambda 函数有自己的 DLQ 或目标配置）。

EventBridge 还提供用于存储事件的**归档（Archive）**功能，以及将归档事件重新发回总线的**重放（Replay）**功能，这在新消费者需要历史数据或修复缺陷后非常有用。

### Schema 与测试

Schema 注册表存储事件结构并能生成代码绑定，使团队对事件格式达成一致。在开发过程中，您可以在控制台或使用 `aws events test-event-pattern` 对照示例事件测试模式。

### AWS Step Functions：编排

Step Functions **状态机（State machine）**使用 **Amazon States Language (ASL)** 定义，它是一种 JSON 文档。状态类型包括 `Task`（执行工作，例如调用 Lambda 或直接调用 AWS API）、`Choice`（条件分支）、`Parallel`（并行）、`Map`（迭代）、`Wait`（等待）、`Pass`、`Succeed` 和 `Fail`。内置的**集成（Integrations）**允许状态直接调用许多 AWS 服务的 API，而无需编写胶水 Lambda 函数。

错误处理采用声明式配置而非硬编码：`Retry` 块设置错误名称、重试间隔、退避率与最大尝试次数；`Catch` 块在重试耗尽后将流程路由到恢复状态，这正是实现**补偿（Compensation，撤销前面步骤）**的方式。

两种工作流类型：

| | Standard（标准） | Express（快速） |
|---|---|---|
| 持续时间 | 长时间运行（最长一年） | 短时间（最长五分钟） |
| 执行模型 | 严格一次，保留完整历史记录 | 至少一次，结果输出到 CloudWatch Logs |
| 定价方式 | 按状态转换次数计费 | 按执行次数与持续时间计费 |
| 适用场景 | 订单处理、审批、人工等待 | 高吞吐事件处理、流式 ETL |

Standard 工作流还可以等待任务令牌（Task token），使状态暂停，直到外部系统（或人工）通过 `SendTaskSuccess` 或 `SendTaskFailure` 回调恢复。

### 何时使用哪种服务

当您需要将事件**路由**给独立消费者时，使用 EventBridge（编舞）。当您需要一个有序流程，并在同一个可见定义中管理分支、等待、重试和回滚时，使用 Step Functions（编排）。两者配合良好：由一条 EventBridge 规则来启动状态机。

**用编舞实现需要回滚的流程。** 许多相互响应的规则很难轻松撤销先前步骤。请使用带 `Catch` 路径的 Step Functions。

## 显式建模事件规则、重试与 Catch 路径

使用 AWS CLI v2 创建自定义总线和两条规则：

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

对于 Lambda 目标，函数需要配置允许 EventBridge 调用它的资源策略（使用 `aws lambda add-permission`，主体为 `events.amazonaws.com`，源为该规则 ARN）。缺少权限是规则匹配成功却没有任何函数运行的常见原因。SQS、SNS 和其他目标同样需要权限，既可以通过目标上的资源策略，也可以通过 EventBridge 代入的 IAM 角色授予。

生产者代码指定自定义总线名称发布事件：

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

检查 `FailedEntryCount`：即使部分条目失败，`PutEvents` 整个调用仍会返回成功。

针对“退回包裹”流程，下面的 ASL 对退款进行两次带退避的重试，如果仍然失败，则运行补偿步骤：

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict 什么时候应选择 AWS Step Functions 而不是单独使用 EventBridge 规则？
当流程需要在单次执行中显式追踪状态转换、并行分支、等待、重试或回滚补偿时。
:::

:::warning 避免将复杂流程状态隐藏在链式 Lambda 调用中
- **规则匹配但目标从未运行。** 检查目标的权限配置（Lambda 资源策略、SQS 队列策略、IAM 角色）。EventBridge 会在 `FailedInvocations` 指标中报告此类失败。
- **以为 `PutEvents` 要么全部成功要么全部失败。** 请检查 `FailedEntryCount` 并重试失败的条目。
- **规则目标未配置 DLQ。** 超过重试窗口后无法投递的事件将会丢失。
- **模式过于宽泛或拼写错误。** 永远不匹配的模式会悄无声息地漏掉事件。请配合真实示例事件使用 `test-event-pattern` 进行测试。
- **对极高并发的短任务使用 Standard 工作流。** 按状态转换计费的成本会迅速累积。Express 工作流更适合此类场景。
- **在工作流中的每个 Lambda 内部编写重试逻辑。** 应在状态机中声明 `Retry` 和 `Catch`，让错误处理行为集中一处清晰可见。
:::

:::exam-lens 区分 EventBridge 编排与 Step Functions 协调
- 需要向多个目标路由并过滤事件时选择 EventBridge，需要协调多步骤工作流时选择 Step Functions。
- 能够编写或阅读事件模式，并判断某条事件是否匹配。
- 掌握计划规则（rate 与 cron）、归档与重放，以及针对目标投递失败的 DLQ。
- 根据持续时间、并发量和严格一次执行需求在 Standard 与 Express 工作流之间做出选择。
- 在状态机中应用 `Retry` 和 `Catch` 实现错误处理与补偿。

核心要点：

- EventBridge 使用事件模式或计划任务的规则，将事件从总线路由到目标。
- 为目标添加重试策略和 DLQ。调用 `PutEvents` 后检查 `FailedEntryCount`。
- 归档和重放有助于满足新消费者需求和故障恢复。
- Step Functions 状态机（ASL）通过声明式的 Retry、Catch、Choice、Parallel 和 Map 编排各个步骤。
- Standard 工作流适合长时间运行且严格一次执行，Express 工作流适合短时间且高并发的场景。
:::
