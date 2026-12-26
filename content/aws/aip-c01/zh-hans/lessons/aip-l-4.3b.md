---
id: aip-l-4.3b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-4.3
lang: zh-hans
title: 智能体可观测性：CloudWatch 指标、AgentCore 遥测、跟踪与 EventBridge
summary: 通过 Amazon Bedrock Agents 的 CloudWatch 指标、InvokeAgent 跟踪、Amazon Bedrock AgentCore 的 OpenTelemetry 遥测以及 EventBridge 作业事件，观测和调试智能体。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-agents-cw-metrics.html
  title: Monitor Amazon Bedrock Agents using CloudWatch Metrics
  checked: 2026-12-06
  expect:
  - Time-to-first-token metric
  - Amazon Bedrock Agents
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-test.html
  title: Test and troubleshoot agent behavior
  checked: 2026-12-06
  expect:
  - calling PrepareAgent
  - working draft
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: Observability, audit logging, and tracing for your agents
  checked: 2026-12-06
  expect:
  - AgentCore Observability
  - CloudTrail data event logging
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - Model customization jobs
  - Batch inference jobs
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
某内部 IT 服务台运行着一个多步骤智能体：它在知识库中查询工单历史，并通过操作组触发修复 API。用户反映，部分请求的耗时是正常情况的三倍，或在工作流中途停滞，但团队在 CloudWatch 中看不到任何智能体指标。同时，该团队每晚还运行批量推理和模型定制作业，而其编排用 Lambda 每隔几秒就轮询一次 `GetModelInvocationJob`，因此不断触及 API 速率限制。您需要修复缺失的智能体指标，借助跟踪逐步检查智能体的推理过程，统一 AgentCore 工作负载的可观测性，并以 EventBridge 取代作业轮询。
:::

## 核心知识

### Amazon Bedrock Agents 的 CloudWatch 指标

Amazon Bedrock Agents 会在 `AWS/Bedrock/Agents` 命名空间下发布运行时指标。关键指标分为两组：

- **智能体请求指标。** `InvocationCount`、`TotalTime`（服务器处理时间，单位为毫秒）、`TTFT`（首个令牌的生成时间，单位为毫秒，在为 `invokeAgent` 或 `invokeInlineAgent` 启用流式输出时发出）、`InvocationThrottles`、`InvocationClientErrors` 和 `InvocationServerErrors`。
- **底层 FM 指标。** `ModelLatency`、`ModelInvocationCount`、`ModelInvocationThrottles`、`ModelInvocationClientErrors`、`ModelInvocationServerErrors`、`InputTokenCount` 和 `outputTokenCount`。将 `TotalTime` 与 `ModelLatency` 区分开来，可以判断性能下降是源于基础模型内部，还是源于编排、操作组和知识库调用。

您可以按三种维度组合切分这些指标：`Operation`（`InvokeAgent`、`InvokeInlineAgent`）、`Operation, ModelId`，以及 `Operation, AgentAliasArn, ModelId`。如果指标没有出现在 CloudWatch 中，请检查智能体的 IAM 服务角色：它必须允许 `cloudwatch:PutMetricData`，并附加字符串条件，将 `cloudwatch:namespace` 限定为 `AWS/Bedrock/Agents`。另请注意，被节流的请求以及其他调用错误，不会计入 `InvocationCount` 及错误序列中的调用或错误。如果组织不希望 CloudWatch 使用所收集的数据来改进服务，可以配置 AI 服务退出策略。

### 测试智能体与阅读编排跟踪

在维护现有的 Amazon Bedrock Agents 时（请注意，AWS 已将 Amazon Bedrock Agents Classic 对现有用户置于维护模式，并推荐新的基于代码定义的智能体使用 Strands Agents SDK 与 Amazon Bedrock AgentCore），所做的更改会保存到工作草稿（`DRAFT` 版本）中。在通过控制台或 API 测试编辑内容之前，您必须调用 `PrepareAgent`（或在控制台中选择 Prepare）来打包工作草稿，并通过 `GetAgent` 检查 `preparedAt`，以确认测试反映的是您最新的配置。

若要以编程方式进行测试，请通过 AWS SDK 调用 `InvokeAgent`（AWS CLI 不支持 `InvokeAgent`），并传入 `agentId`、`agentAliasId`（使用 `TSTALIASID` 可指向 `DRAFT` 版本，或指向某个指向静态快照版本的生产别名）、`sessionId`（2 至 100 个字母数字字符）以及 `inputText`。将 `enableTrace` 设为 `True`，即可在响应事件流中返回逐步的 `trace` 对象，其中显示提示词、推理设置、编排推理过程、操作组调用以及知识库查询。

另有两种 `InvokeAgent` 机制有助于调试：

- **流式输出与护栏。** 传入 `streamingConfigurations` 并将 `streamFinalResponse` 设为 `True`，即可流式返回 `chunk` 事件（包含 `bytes`，并在查询知识库时附带 `citations`）。若附加了护栏，流式输出将按护栏字符间隔（默认为 50 个字符）到达，并且智能体执行角色需要 `bedrock:InvokeModelWithResponseStream` 权限。
- **控制权返回与组件隔离。** 当操作组使用控制权返回而非 Lambda 执行器时，`InvokeAgent` 会在 `returnControl` 中返回一个 `ReturnControlPayload`，其中包含 `invocationId` 和 `invocationInputs`（`ApiInvocationInput` 或 `FunctionInvocationInput`），使您能够直接测试预测的参数。在工作草稿中，您还可以将单个操作组或知识库在 `Enabled` 与 `Disabled` 之间切换（之后重新 Prepare），以隔离有故障的集成。

### Amazon Bedrock AgentCore 的可观测性与审计日志

对于在 Amazon Bedrock AgentCore 上构建和部署的智能体，其可观测性涵盖三大支柱：

- **跟踪与遥测。** AgentCore Observability 可视化智能体执行路径的每一个步骤，使您能够审计中间输出，并精确定位瓶颈或故障。遥测数据以标准化的 OpenTelemetry（OTEL）兼容格式输出，因此可与现有的可观测性技术栈干净地集成。
- **指标与监控。** AgentCore 默认会为智能体、网关资源和内存资源输出内置指标（会话数、延迟、时长、令牌用量和错误率），并支持元数据标记与过滤。内存资源在启用后还可以输出 span 和日志数据，您也可以为智能体代码添加插桩，以生成自定义的 span 指标和日志。所有指标、span 和日志都存储在 Amazon CloudWatch 中，并可通过 AgentCore 可观测性页面、CloudWatch 控制台（包括带有跟踪可视化和错误细分的智能体运行时可观测性仪表板）、AWS CLI 或 SDK 查看。
- **审计日志。** AWS CloudTrail 会记录受支持的 AgentCore 功能的服务 API 活动，具体包括 AgentCore Gateway（可选择启用 CloudTrail 数据事件日志）和 Agent Registry，从而确定每项操作由谁在何时发起。

### 借助 Amazon EventBridge 实现事件驱动的监控

CloudWatch 指标和跟踪覆盖的是同步的智能体调用，而异步的 Bedrock 作业（例如**模型定制作业**和**批量推理作业**）会以尽力而为的方式，近实时地向 Amazon EventBridge 发出状态变更事件。通过 EventBridge 接收 AWS 服务事件不产生事件费用，并可消除对 `GetModelCustomizationJob` 和 `GetModelInvocationJob` 的轮询循环，从而避免 API 速率限制节流，并减少不必要的计算开销。EventBridge 规则可以将作业完成或失败的通知直接路由至下游工作流，例如告警、评估触发器或后处理函数。

| 可观测性工具 | 目标工作负载 | 捕获的数据 | 主要收益 |
|---|---|---|---|
| `AWS/Bedrock/Agents` 指标 | Bedrock Agents（`InvokeAgent`、`InvokeInlineAgent`） | `InvocationCount`、`TotalTime`、`TTFT`、`ModelLatency`、令牌计数 | 将 FM 延迟与智能体编排开销区分开来 |
| `InvokeAgent` 跟踪流 | Bedrock Agents 的测试与调试 | 逐步的 `trace` 事件、`citations`、`returnControl` 负载 | 精确定位错误的推理、提示词或操作组输入 |
| AgentCore Observability | AgentCore 智能体、网关、内存 | OpenTelemetry span、内置指标、日志、运行时仪表板 | 标准化的 OTEL 跟踪与丰富的元数据过滤 |
| AWS CloudTrail（AgentCore） | AgentCore Gateway 和 Agent Registry | 管理事件与 Gateway 数据事件的 API 审计日志 | 跟踪谁在何时调用了网关或注册表的 API |
| Amazon EventBridge | 模型定制与批量推理作业 | 近实时的作业状态变更事件 | 消除 `Get*` 轮询并避免 API 速率限制 |

## 实践运作方式

团队首先在智能体的 IAM 服务角色中添加缺失的 `cloudwatch:PutMetricData` 权限（并附加条件 `"cloudwatch:namespace": "AWS/Bedrock/Agents"`），使 `InvocationCount`、`TotalTime` 和 `ModelLatency` 开始出现在 CloudWatch 中。接着，他们运行一个自动化诊断脚本：该脚本会 Prepare 工作草稿，核实 `preparedAt`，然后针对 `TSTALIASID` 调用 `invoke_agent`，并启用 `enableTrace=True` 和流式输出，以检查每一个推理步骤和工具调用：

```python
import time
import boto3

agent_mgmt = boto3.client("bedrock-agent", region_name="us-east-1")
agent_rt = boto3.client("bedrock-agent-runtime", region_name="us-east-1")

agent_id = "my-agent-id"
prep = agent_mgmt.prepare_agent(agentId=agent_id)
agent_info = agent_mgmt.get_agent(agentId=agent_id)
print("Prepared at:", agent_info["agent"]["preparedAt"])

time.sleep(2)

response = agent_rt.invoke_agent(
    agentId=agent_id,
    agentAliasId="TSTALIASID",
    sessionId="diagSession001",
    inputText="Check open tickets for order 1042 and explain next steps.",
    enableTrace=True,
    streamingConfigurations={"streamFinalResponse": True},
)

for event in response["completion"]:
    if "trace" in event:
        print("TRACE:", event["trace"])
    if "chunk" in event:
        text = event["chunk"]["bytes"].decode("utf-8")
        print("CHUNK:", text)
    if "returnControl" in event:
        print("RETURN_CONTROL:", event["returnControl"])
```

跟踪输出显示，智能体在调用修复操作组之前两次调用了知识库，这也解释了为何 `TotalTime` 超过了 `ModelLatency`。最后，为消除夜间批量推理作业的轮询循环，团队配置了一条 EventBridge 规则，用于监听 Bedrock 批量推理作业的状态变更，使作业完成时下游通知能够自动触发。

:::predict 某个代理请求的 `TotalTime` 很长，`ModelLatency` 短得多，且跟踪记录显示在操作组之前调用了两次知识库。操作员应先调查哪一部分？
检查跟踪记录中的知识库调用及其间的编排步骤。`TotalTime` 与 `ModelLatency` 之间的差值表明耗时发生在模型推理之外，而记录的调用提供了可具体测量延迟的位置。
:::

```oca-lab
{
  "id": "aip-c01-agent-trace-review-001",
  "type": "branch",
  "title": "定位代理请求中的延迟",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "CloudWatch 显示 TotalTime 上升，而 ModelLatency 保持稳定。更改模型前，操作员应收集什么证据？",
      "choices": [
        {
          "label": "仅根据总耗时选择更快的模型。",
          "verdict": "avoid",
          "outcome": "更改后延迟仍可能存在。",
          "explain": "推理指标保持稳定。总耗时包含模型之外执行的工作。"
        },
        {
          "label": "比较受影响时间段内的慢请求跟踪记录与一般请求跟踪记录。",
          "verdict": "best",
          "outcome": "团队可以测量推理前后的操作耗时。",
          "explain": "差值可能包含检索和操作组的耗时。跟踪记录有助于确定具体哪一步发生了变化。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "慢请求跟踪记录显示，大部分时间都在等待库存操作组。应进行什么检查以缩小原因范围？",
      "choices": [
        {
          "label": "将受影响的操作调用与库存服务日志对应起来，并将其耗时与正常调用进行比较。",
          "verdict": "best",
          "outcome": "依赖服务负责人会获得可检查的具体时间段和操作。",
          "explain": "将同一批请求对应起来，可以区分库存处理缓慢与编排其他位置的延迟。"
        },
        {
          "label": "增加从知识库检索的段落数量。",
          "verdict": "avoid",
          "outcome": "库存等待问题仍未得到检查。",
          "explain": "这些跟踪记录中的检索已及时完成。获取更多段落会改变无关步骤。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **在未调用 `PrepareAgent` 的情况下测试智能体草稿。** 对指令、操作组或知识库的编辑，在您 Prepare 智能体并核实 `preparedAt` 之前，不会在 `TSTALIASID` 中生效。
- **尝试从 AWS CLI 运行 `InvokeAgent`。** AWS CLI 不支持 `InvokeAgent`；请使用 AWS SDK（例如 `boto3`）或 Amazon Bedrock 控制台的测试窗口。
- **在智能体服务角色上遗漏 `cloudwatch:PutMetricData`。** 如果没有以 `AWS/Bedrock/Agents` 为条件的该权限，智能体运行时指标将无法在 CloudWatch 中填充。
- **启用流式输出时忽略 `bedrock:InvokeModelWithResponseStream`。** 启用流式输出创建的智能体，需要在智能体执行角色上具备流式调用权限。
- **以紧密循环轮询 `GetModelInvocationJob` 或 `GetModelCustomizationJob`。** 轮询会浪费计算资源并触发 API 速率限制；应改用 EventBridge 状态变更规则。
:::

:::exam-lens 考试重点
- 了解如何通过比较 `TotalTime` 与 `ModelLatency`，并在 `AWS/Bedrock/Agents` 中启用流式输出时检查 `TTFT`，来隔离智能体的性能瓶颈。
- 记住 `PrepareAgent` + `GetAgent`（`preparedAt`）+ `InvokeAgent`（`TSTALIASID`、`enableTrace`、`returnControl`）的工作流，以及 AWS CLI 的限制。
- 理解 AgentCore Observability 的三大支柱：兼容 OTEL 的跟踪、针对智能体/网关/内存的 CloudWatch 指标与仪表板，以及针对 AgentCore Gateway 和 Agent Registry 的 CloudTrail 审计。
- 知道 EventBridge 能够近实时地监控 Amazon Bedrock 模型定制作业和批量推理作业，且无需 `Get*` 轮询。
:::

## 总结

- `AWS/Bedrock/Agents` 指标会按 `Operation`、`ModelId` 和 `AgentAliasArn` 维度，跟踪智能体调用次数、`TotalTime`、`TTFT`、`ModelLatency`、节流情况和令牌计数。
- 在 `PrepareAgent` 将 `DRAFT` 打包之后，使用 `InvokeAgent`（`enableTrace=True`）进行测试，可以暴露逐步的编排跟踪、知识库引用以及 `ReturnControlPayload` 预测。
- Amazon Bedrock AgentCore 会输出兼容 OpenTelemetry 的跟踪、CloudWatch 指标与运行时仪表板，以及针对 Gateway 和 Registry API 的 CloudTrail 审计日志。
- Amazon EventBridge 为模型定制作业和批量推理作业提供近实时的状态变更事件，从而取代受速率限制的轮询。
