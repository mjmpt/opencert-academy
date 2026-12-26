---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: zh-hans
title: 代理型 AI 概念：工具、MCP、记忆机制、多代理模式与编排
summary: 系统具备代理能力的核心特征、代理如何使用工具与 Model Context Protocol、记忆机制的工作方式，以及 AWS 上常见的多代理与工作流模式。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
一家旅游公司的客服聊天机器人回答问题很出色，但每次修改预订仍需人工客服介入。产品负责人希望构建一个助手，能够在同一次对话中查询预订、检查座位可用性、改签航班、补收票价差额并发送新行程单邮件。安全负责人对此感到担忧：“如果它能改签航班，有什么能阻止它改签错误的航班，或者把所有航班都改了？”架构团队被要求在动工之前，先阐明代理型 AI 的工作原理、所需组件以及 AWS 服务的适配方式。
:::

## 核心知识

### 系统具备代理能力的核心特征

聊天机器人负责回答，**代理（agent）**负责行动。代理型系统将基础模型作为推理引擎，在循环中运行：

1. 读取目标和当前上下文。
2. **规划（Plan）**下一步操作。
3. **调用工具（Call a tool）**（API、数据库查询或代码函数）。
4. **观察（Observe）**返回结果。
5. 判断目标是否达成或决定下一步行动。

模型决定调用哪个工具以及传入哪些参数，外围代码负责执行工具并将结果回传给模型。这一循环有时被称为代理循环（agent loop）。AWS 发布的开源 SDK Strands Agents 将其方法描述为模型驱动（model-driven）：模型负责推理，框架负责运行循环。

### 工具使用

**工具（tool）**是代理可调用的任何函数，通过名称、描述和输入模式（input schema）进行定义。旅游助手的示例工具包括：`get_booking(booking_id)`、`search_flights(origin, destination, date)`、`change_booking(booking_id, flight_id)`、`send_email(to, body)`。清晰的工具描述至关重要，因为模型正是依据描述来选择工具。只读工具风险较低，而修改数据或涉及资金支付的工具必须配备控制措施。

### Model Context Protocol (MCP)

**Model Context Protocol (MCP)** 是一项开放协议，用于标准化代理连接外部工具和数据源的方式。**MCP 服务器**公开工具和资源，代理应用中的 **MCP 客户端**负责发现并调用它们。在没有标准之前，每个代理框架都需要为每个外部系统编写定制的胶水代码。借助 MCP，编写一次的工具可供任何兼容 MCP 的代理使用。**Amazon Bedrock AgentCore Gateway** 可将现有 API 和 AWS Lambda 函数转化为兼容 MCP 的工具，并连接到现有的 MCP 服务器。

### 记忆管理

FM 本身是无状态的，每次调用都从零开始。代理需要记忆机制。

| 记忆类型 | 作用范围 | 示例 |
|---|---|---|
| 短期记忆（Short-term memory） | 单次会话内的多轮交互 | 客户三条消息前提到“14:00 的航班” |
| 长期记忆（Long-term memory） | 跨会话持久保留 | 客户偏好靠过道座位且常携儿童出行 |

**AgentCore Memory** 同时提供这两种能力：用于多轮对话的短期记忆，以及跨会话提取和保留关键事实与偏好的长期记忆。记忆数据必须谨慎处理：它可能包含个人数据，因此需要访问控制和保留期限规则。

### 多代理系统

面对复杂任务时，通常将其拆分为多个专业代理，而不是让单个代理掌握几十个工具。

| 模式 | 工作方式 | 适用场景 |
|---|---|---|
| 监督者模式（Supervisor，分层式） | 由监督者代理拆解任务并路由给各个协作代理 | 子领域划分清晰，例如预订、支付和常旅客计划 |
| 顺序工作流 / 图模式（Sequential workflow / graph） | 代理按预定顺序或图结构运行，依次传递输出 | 步骤明确的可重复流程 |
| 群体 / 对等协作模式（Swarm / peer collaboration） | 代理共享上下文并按需直接交接任务 | 需要不同专业知识的开放式问题 |

Amazon Bedrock Agents 采用监督者代理与协作代理模型；Strands Agents 内置了 swarm、graph 和 workflow 等多代理模式。

### 多代理通信

代理通过传递消息进行通信，包括任务描述、中间结果和共享状态。在监督者模式中，通信经过监督者流转；在群体模式中，代理可直接交接。MCP（代理到工具）和代理间通信协议等标准有助于不同代理与框架协同工作。每一次额外跳转都会增加延迟和词元消耗，因此应根据任务需要保持代理团队尽可能精简。

### 工作流编排

**编排（Orchestration）**决定步骤顺序、处理错误与重试，并强制执行人工审批等检查点。部分步骤适合交由模型推理决定，而另一些步骤则必须在代码中固定。例如，无论模型如何规划，扣款步骤都必须始终位于客户确认之后。

### AWS 服务的定位

- **Amazon Bedrock AgentCore**：一个用于在任何框架和模型下大规模安全部署与运维代理的平台。其服务包括 Runtime（具备会话隔离的无服务器托管）、Memory、Gateway（工具与 MCP）、Identity、Policy、Observability 和 Evaluations。
- **Strands Agents**：用于以代码方式编写代理的开源 SDK，支持 MCP 及 AWS 集成。
- **Amazon Bedrock Agents**：较早期的托管代理功能，现称为 Agents Classic。AWS 不再接受新用户注册，并将新构建引导至 AgentCore 和 Strands Agents；现有用户可继续使用。

## 实践运作方式

架构团队绘制了改签助手的设计草图。

```text
改签助手：设计草图（ARCH-907）

框架          Strands Agents（Python），部署于 AgentCore Runtime
模型          来自 Amazon Bedrock 的 FM
代理结构      supervisor          -> 路由请求
              booking_agent       -> get_booking、search_flights、change_booking
              payment_agent       -> quote_fare_difference、charge_card
              comms_agent         -> send_email
工具集成      现有预订 REST API + 支付 Lambda -> 通过 AgentCore Gateway 暴露为 MCP 工具
记忆配置      短期记忆：当前对话上下文
              长期记忆：座位偏好、常用航线（用户主动选择开启，保留 12 个月）
控制措施      change_booking 和 charge_card 需要客户明确确认
              策略限制：代理仅可修改当前已登录客户名下的预订
              每次对话最多改签一次；单次扣款设金额上限
可观测性      追踪每次工具调用（调用者、操作、参数、结果）
```

### 运行示例

```text
客户：能帮我把周五的航班改签成周六上午吗？
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD 周五 18:05
booking_agent: search_flights(LHR, MAD, 周六) -> 07:40、10:15
代理：我查到周六有 07:40 和 10:15 两班。10:15 的航班票价差额为 35.00，确认为您改签吗？
客户：是的，改签 10:15。
supervisor -> payment_agent: quote_fare_difference -> 35.00，charge_card（已确认）-> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(新行程单) -> OK
```

### 回应安全负责人

代理只能调用明确授予它的工具。这些工具被限定在已登录客户名下的预订范围内，修改操作需要确认，模型之外的策略会拦截其他一切越权行为，且每次调用均有完整追踪记录。模型负责推理，而确定性控制措施决定它被允许做什么。

:::predict 改签助手找到了两趟周六航班和一个票价差额，但客户尚未选择航班，也没有批准收费。智能体接下来应怎么做？
它应展示可选航班和金额，然后等待客户明确确认，再调用任何更改或付款工具。工具访问范围应继续限制为已登录客户的预订，并由模型之外的机制执行策略检查和追踪。流畅的计划不等于客户授权。
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "控制预订变更",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "客户要求把周五的航班改期。预订查询返回了两趟周六航班和不同的票价金额。更改预订前，助手应怎么做？",
      "choices": [
        {
          "label": "选择最早的一趟航班并立即提交预订变更。",
          "verdict": "avoid",
          "outcome": "助手未经客户批准就更改了预订。",
          "explain": "模型不得把一般请求视为对特定航班和票价的批准。"
        },
        {
          "label": "展示两趟可选航班及其票价差额，然后请客户选择。",
          "verdict": "best",
          "outcome": "客户获得了做出知情选择所需的信息。",
          "explain": "只读查询可以为下一步提供信息，而不会更改预订。",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "客户选择了 10:15 的航班，但尚未批准已说明的票价差额。付款和预订工具运行前应先做什么？",
      "choices": [
        {
          "label": "将选择航班视为允许收取票价差额。",
          "verdict": "avoid",
          "outcome": "这样可能会在未明确批准金额的情况下扣款。",
          "explain": "选择航班并不代表确认了单独的付款步骤。"
        },
        {
          "label": "说明确切的票价差额，并在执行任何变更或扣款前等待客户明确确认。",
          "verdict": "best",
          "outcome": "执行前可以核对获准金额和预订变更。",
          "explain": "确认环节会拦截可能产生实际影响的工具调用，同时策略仍限制可更改的预订和收费金额。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **抱着“以防万一”的心态给代理开放过多工具。** 每个工具都是攻击面，应授予最小集合并按用户权限限定范围。
- **仅靠提示词保障安全。** 提示词指令可能被忽略或被操纵，必须在模型外部通过代码和策略强制执行限制。
- **把 MCP 当作模型。** MCP 是连接代理与工具和数据的协议，而不是 AI 模型。
- **把所有内容都存入长期记忆。** 仅保留对用户有帮助的信息，并需征得同意且设置保留期限。
- **为简单任务构建庞大的多代理团队。** 每次交接都会增加词元消耗、延迟和故障点。
:::

:::exam-lens 考试重点
- 解释代理循环：规划、调用工具、观察结果并循环执行。
- 描述 MCP 及其在连接代理与外部系统中的作用。
- 比较代理的短期记忆与长期记忆。
- 识别多代理模式（监督者、工作流、群体）及其适用场景。
- 识别 AgentCore 和 Strands Agents 及其在 AWS 上构建代理的角色。
:::

## 总结

- 代理使用 FM 在循环中规划并调用工具以达成目标。
- MCP 标准化了代理发现和调用工具及数据源的方式。
- 短期记忆保存当前会话上下文，长期记忆跨会话保留关键事实。
- 多代理系统通过监督者、工作流或群体模式在专业代理之间分配工作。
- Bedrock AgentCore 提供具备记忆、网关、身份、策略与可观测性的代理运行平台；Strands Agents 是开源 SDK。
