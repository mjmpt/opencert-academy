---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: zh-hans
title: "其他考试范围服务：消息队列、业务应用、开发工具、终端用户计算与物联网"
summary: "用于解耦的 SQS、SNS 与 EventBridge，用于业务的 Amazon Connect 与 Amazon SES，面向开发者的 CodeBuild、CodePipeline 与 X-Ray，以及 WorkSpaces、Amplify 和 AWS IoT Core。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 电商平台冲刺需求包
一家电商公司在同一个冲刺中提出五项实际需求：将频繁超时的结账 API 与慢速仓库后端解耦、用云端呼叫中心替换老旧交换机、发送大批量订单确认邮件、无需寄送笔记本即可为海外外包人员提供安全的 Windows 虚拟桌面，以及自动化 CI/CD 发布并追踪慢速结账调用。每项需求都准确对应一项 AWS 托管服务。
:::

## 用 SQS、SNS 与 EventBridge 解耦分布式应用

紧耦合 API 会一起故障：仓库后端变慢时，结账前端会超时并丢失订单。通过托管消息缓冲解耦即可阻断故障链：

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "使用 Amazon SQS 解耦结账订单并通过 Amazon SNS 扇出配送通知",
  "caption": "Amazon SQS 缓冲订单消息防止慢速仓库拖垮结账，Amazon SNS 则将单次发货事件同时推送至多个订阅者。",
  "trademark": "OpenCert Academy 基于 AWS 文档绘制的原创架构图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "nodes": [
    { "id": "ord", "role": "生产者", "label": "结账订单 API" },
    { "id": "sqs", "role": "拉取队列", "label": "Amazon SQS" },
    { "id": "wh", "role": "消费者", "label": "仓库工作节点" },
    { "id": "sns", "role": "发布/订阅扇出", "label": "Amazon SNS Topic" },
    { "id": "sub", "role": "订阅方", "label": "SES 邮件 + 分析" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "按自身节奏拉取" },
    { "from": "wh", "to": "sns", "label": "发布已发货" },
    { "from": "sns", "to": "sub", "label": "推送扇出" }
  ],
  "steps": [
    {
      "label": "1. 异步缓冲订单（Amazon SQS）",
      "note": "结账服务将订单写入 Amazon SQS 并返回确认。FIFO 在消息组内保序并在配置窗口内去重，消费者仍需保持业务逻辑幂等。",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "订单安全缓冲" },
      "badge": "仓库故障时订单在 SQS 中安全等待，不会拖垮结账"
    },
    {
      "label": "2. 按可持续速度拉取并处理（仓库工作节点）",
      "note": "仓库工作节点轮询 SQS、按自身节奏处理订单并删除已完成消息。即使在闪购高峰期也不会丢失订单。",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "拉取并删除消息" },
      "badge": "SQS = 拉取队列；SNS = 推送发布/订阅"
    },
    {
      "label": "3. 向多个消费者扇出发货事件（Amazon SNS）",
      "note": "发货后仓库只需向 Amazon SNS 主题发布一次，即可同时推送到 Amazon SES 邮件流程与分析队列，无需改动仓库代码。",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 次发布 -> N 个目标" },
      "badge": "需按规则路由 AWS 与 SaaS 结构化事件请选择 Amazon EventBridge"
    }
  ]
}
```

## CLF-C02 任务 3.8 完整服务速配表

| 类别 | AWS 服务 | 核心职责与考试关键词 |
|---|---|---|
| **消息与集成** | **Amazon SQS** | 托管**队列**（拉取式解耦；**Standard** 与 **FIFO** 队列） |
| **消息与集成** | **Amazon SNS** | **发布/订阅**推送扇出至主题（SMS、邮件、HTTP、Lambda、SQS） |
| **消息与集成** | **Amazon EventBridge** | 无服务器**事件总线**，按规则匹配 AWS、自定义及 **SaaS 伙伴事件** |
| **业务应用** | **Amazon Connect** | 按量付费云端**呼叫中心**（语音与聊天；集成 Amazon Lex） |
| **业务应用** | **Amazon SES** | 大批量事务与营销**电子邮件**收发 |
| **开发 CI/CD 与追踪** | **AWS CodeBuild** | 无服务器构建与测试运行器（编译代码并跑单元测试） |
| **开发 CI/CD 与追踪** | **AWS CodePipeline** | 编排端到端发布阶段（源码 -> 构建 -> 测试 -> 部署） |
| **开发 CI/CD 与追踪** | **AWS CodeDeploy** | 自动化部署应用到 EC2、本地、Lambda 与 ECS |
| **开发 CI/CD 与追踪** | **AWS X-Ray** | 分布式**请求追踪**，定位缓慢或失败的微服务调用 |
| **终端用户计算** | **Amazon WorkSpaces** | 托管 Windows 或 Linux 虚拟桌面；数据传输取决于所配控制与存储位置 |
| **终端用户计算** | **Amazon WorkSpaces Secure Browser** | 托管安全浏览器，便于从非托管设备访问内部 Web/SaaS 应用 |
| **Web、移动与 IoT** | **AWS Amplify** | 构建全栈 Web 应用并托管其前端界面 |
| **Web、移动与 IoT** | **AWS AppSync** | 托管无服务器 **GraphQL** API |
| **Web、移动与 IoT** | **AWS IoT Core** | 将海量 **IoT 设备**安全连接至 AWS 服务 |

对于订单 A-1042，结账生产者可通过 SQS `SendMessage` 排队任务，由仓库消费者异步处理。以下只读命令可在不收发消息的前提下查看积压信号。

:::predict 先预测再查看：开发团队需要定位**哪个微服务步骤**造成了 80% 的结账延迟，并且需要使用模式匹配规则把外部 SaaS 的支付失败事件路由到 AWS Lambda。请写出两项准确的 AWS 服务名。
**1. AWS X-Ray**（分布式追踪与服务拓扑诊断慢请求）。**2. Amazon EventBridge**（无服务器事件总线，按规则路由 AWS、自定义与 SaaS 伙伴事件）。
:::

:::warning 集成与开发工具常见混淆
- **慢速消费者需要缓冲拉取存储却选用 SNS**：SNS 立即推送；**SQS** 安全保存消息等待消费者主动拉取。
- **混淆 CodeBuild、CodePipeline 与 X-Ray**：**CodeBuild** 编译与测试；**CodePipeline** 编排发布阶段；**X-Ray** 追踪分布式实时请求。
- **外包只需访问内部 Web 应用却采购完整 WorkSpaces**：**Amazon WorkSpaces Secure Browser** 无需完整桌面虚拟机即可提供托管安全浏览器。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.8）检查点
- 区分 **SQS**（拉取队列、Standard/FIFO）、**SNS**（发布/订阅推送扇出）与 **EventBridge**（含 SaaS 事件的规则总线）。
- 速配：**Connect**（云端呼叫中心）、**SES**（邮件）、**CodeBuild**（构建/测试）、**CodePipeline**（CI/CD 编排）、**CodeDeploy**（部署）、**X-Ray**（分布式追踪）、**WorkSpaces / WorkSpaces Secure Browser**（虚拟桌面 / 安全浏览器）、**Amplify**（Web 托管）、**AppSync**（GraphQL）、**IoT Core**（物联网设备）。
:::


## 在不消费消息的情况下读取队列健康状态

```bash
# 仅检查近似计数，不接收也不删除消息。
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

FIFO 发送去重覆盖 5 分钟窗口内的重复发送。若消费者未在 visibility timeout 到期前删除消息，订单可能会再次被投递，因此仍需基于订单 ID 实现幂等。AWS 文档也说明这些近似计数在生产者停止发送后可能至少需要一分钟才能一致。切勿为了“看看队列”而调用 `receive-message`，因为这会改变消息可见性并干扰生产工作节点。

## 按通信模式选择集成服务

| 需求 | 服务 | 关键边界 |
|---|---|---|
| 缓冲任务直到消费者可处理 | **Amazon SQS** | 解耦生产者与消费者节奏 |
| 向多个订阅方推送同一通知 | **Amazon SNS** | 并非持久化的拉取工作队列 |
| 按事件模式路由 AWS 与应用事件 | **Amazon EventBridge** | 并非有序 FIFO 订单队列 |
| 处理呼入呼出联络中心交互 | **Amazon Connect** | 并非电子邮件基础设施 |
| 发送应用电子邮件 | **Amazon SES** | 生产前需完成发信身份验证 |
| 构建、托管与部署 Web/移动应用 | **AWS Amplify** | 并非通用消息代理 |
| 自动化构建与发布流程 | **AWS CodeBuild / AWS CodePipeline** | 构建测试与流水线编排分离 |
| 追踪分布式请求 | **AWS X-Ray** | 新项目建议采用 OpenTelemetry 上报至 X-Ray |
| 提供托管虚拟桌面 | **Amazon WorkSpaces** | 需配合账号、身份、网络与生命周期管控 |
| 连接与管理 IoT 设备 | **AWS IoT Core** | 并非呼叫中心或邮件服务 |

验收测试应同时验证正向（确认收妥并完成处理）与负向场景（工作节点离线时消息留在队列、不匹配 EventBridge 规则的事件不触发无关目标）。

:::predict 选择服务家族
结账服务需要为可能临时离线的工作节点缓冲订单、向三个独立订阅方发布完成通知，并按事件模式路由 AWS 服务事件。哪三项服务分别适合？
使用 Amazon SQS 做持久化工作队列与拉取轮询，使用 Amazon SNS 做主题扇出，使用 Amazon EventBridge 做事件模式匹配与路由。
:::

:::warning 队列属性不能证明精确交付状态
SQS 队列计数为近似趋势信号，并非已完成业务交易的精确账本。切勿通过消费消息检查积压，也勿假设空队列即等于全部处理成功。
:::

:::exam-lens CLF-C02 目标 clf-3.8：识别服务家族
SQS 缓冲任务，SNS 扇出通知，EventBridge 匹配并路由事件；Connect 支持联络中心，SES 支持邮件；CodeBuild/CodePipeline 支持构建与交付，X-Ray 追踪请求；WorkSpaces 提供虚拟桌面，Amplify 支持 Web 开发托管，AWS IoT Core 连接 IoT 设备。
:::


### 检查当前 X-Ray 插桩路径

AWS X-Ray 仍是追踪服务，但旧版 X-Ray SDK 与 daemon 已于 2026 年 2 月 25 日进入维护模式，目前仅接收安全修复且无新增功能（未公布终止日期）。AWS 建议新应用采用 OpenTelemetry 方案进行插桩并将追踪数据发送到 X-Ray。选择 X-Ray 作为后端并不意味着新项目应从旧 SDK 与 daemon 起步，变更工单应明确写明 OpenTelemetry 插桩路径与追踪目的地。
