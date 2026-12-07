---
id: clf-l-3.8
exam: clf-c02
lang: zh-hans
title: "其他考纲范围服务：消息队列、业务应用、开发工具、终端用户计算与物联网"
summary: "用于解耦的 SQS、SNS 与 EventBridge，面向业务需求的 Amazon Connect 与 Amazon SES，面向开发者的 CodeBuild、CodePipeline 与 X-Ray，以及 WorkSpaces、Amplify 与 AWS IoT Core。"
---

## 场景

一家电商公司的订单服务每当仓库系统变慢时就会崩溃，因为每笔订单都必须等待仓库返回响应才能向客户确认。客服部门希望用云端呼叫中心替换老旧电话系统。营销团队需要大规模发送订单确认邮件。海外外包人员需要装有公司工具的 Windows 桌面，但公司不愿跨国寄送笔记本电脑。开发人员则希望实现自动化构建，并能定位结账流程中变慢的环节。平台团队在一次迭代规划会上同时收到了这五项需求。

## 核心知识

### 应用集成

解耦意味着各组件通过缓冲区或消息代理进行通信，而不是直接相互调用。如果其中某一部分变慢或故障，其他部分仍可照常运行。

| 服务 | 模式 | 工作方式 | 示例 |
|---|---|---|---|
| **Amazon SQS** | **队列（Queue）** | 生产者向队列发送消息；消费者按自身节奏拉取，处理完成后删除消息 | 订单在队列中等待，直到仓库系统取走处理 |
| **Amazon SNS** | **发布与订阅（Pub/Sub）** | 发布者向主题发送一条消息；SNS 将副本推送给所有订阅者（邮件、短信、HTTP、SQS、Lambda） | “订单已发货”同时推送给客户和分析系统 |
| **Amazon EventBridge** | **事件总线（Event bus）** | 来自 AWS 服务、自有应用和 SaaS 合作伙伴的事件按规则匹配并路由到目标 | 当支付失败时，触发一个 Lambda 函数 |

SQS 提供极高吞吐量的**标准队列（standard queues）**，以及保证顺序且仅处理一次的**FIFO 队列**。队列会在您设置的保留期内保存消息，因此慢速消费者稍后可以追赶进度，不会丢失任务。

### 业务应用

- **Amazon Connect** 是支持语音和聊天的云端联络中心。您按实际使用量付费，无需电话硬件，并可集成 Amazon Lex 机器人实现自助服务。
- **Amazon Simple Email Service (Amazon SES)** 可大规模发送事务性邮件和营销邮件，也支持接收邮件。

### 开发工具

| 服务 | 作用 |
|---|---|
| **AWS CodeBuild** | 编译源代码、运行测试并生成构建产物，无需管理构建服务器 |
| **AWS CodePipeline** | 自动化从源代码、构建、测试到部署的完整发布流程 |
| **AWS CodeDeploy** | 自动化部署到 EC2、本地服务器、Lambda 和 ECS |
| **AWS X-Ray** | 在分布式应用中跟踪请求，定位缓慢或失败的组件 |

### 终端用户计算

- **Amazon WorkSpaces** 提供 Windows 或 Linux 虚拟桌面，用户可从几乎任何设备访问。数据保留在 AWS 中，不会落在终端设备上。
- WorkSpaces 产品系列还包括应用流式传输（将单个桌面应用流式传输到浏览器）以及 **Amazon WorkSpaces Secure Browser**（用于在非托管设备上安全访问内部网站和 SaaS 应用的托管浏览器）。

### 前端、移动端与物联网

- **AWS Amplify** 用于构建、托管和扩展 Web 应用，内置与 AWS 服务集成的托管 Postgres 数据库和用户登录功能。
- **AWS AppSync** 为应用提供托管 GraphQL API。
- **AWS IoT Core** 将设备安全连接到云端，实现消息收发，并将设备数据路由到其他 AWS 服务。

### 客户支持赋能

考纲任务陈述还包含客户支持赋能，即 AWS Support，相关内容将在支持计划课程中详细讲解。

### 为何解耦对可靠性至关重要

在紧耦合设计中，每次调用都在等待下游组件响应。仓库变慢会拖慢订单服务，仓库崩溃则会拖垮订单服务。引入队列可以打断这条故障链。订单服务只需确认队列接收了消息即可，而 SQS 是高度可用的托管服务，因此即使仓库宕机，订单服务依然正常运行。这正是 Well-Architected Framework 中的“解耦组件”设计原则，且无需自研代码，直接由托管服务实现。

### 开发工具如何协同工作

典型的发布流程从开发人员合并代码开始。CodePipeline 检测到源仓库变更并启动流水线。CodeBuild 编译代码并运行单元测试。测试通过后，CodeDeploy 或其他部署操作会将新版本发布出去，通常先部署到测试阶段，经审批后再部署到生产环境。随后 X-Ray 展示新版本在真实流量下的表现。每个工具各司其职，共同取代手动发布检查清单。

## 实践运作方式

平台团队对五项需求逐一给出方案。

```text
Request                        Service                   Notes
Order service crashes          Amazon SQS queue          Order service sends, warehouse polls
Order notifications            Amazon SNS topic          Customer email plus analytics queue
Cloud call center              Amazon Connect            Lex bot for "where is my order"
Order confirmation emails      Amazon SES                Verified sending domain
Contractor desktops            Amazon WorkSpaces         Windows bundle, company tools image
Builds and slow checkout       CodePipeline, CodeBuild,  Pipeline on every merge;
                               AWS X-Ray                 traces of checkout requests
```

### 解耦订单服务

改造前，订单服务直接调用仓库 API 并等待响应。现在它只需向队列写入一条消息，即可立即向客户确认订单。

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

仓库工作进程轮询队列，处理每笔订单并删除消息：

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

即使仓库变慢，消息也会安全地留在队列中。订单服务不再崩溃，也没有任何订单丢失。

### 使用 SNS 实现扇出分发

订单发货时，仓库向一个 SNS 主题发布一条消息。该主题有两个订阅者：面向客户的邮件终端节点和面向分析系统的 SQS 队列。一次发布，两处送达；日后新增第三个订阅者时，仓库代码无需任何改动。

### 定位结账慢的环节

开发人员为结账 API 及其 Lambda 函数开启 X-Ray 跟踪。X-Ray 服务地图显示，结账耗时的 80% 花在等待税费计算调用上，团队随后对该结果做了缓存优化。

## 常见误区

- **当消费者需要按自身节奏处理每条消息时选择 SNS。** SNS 是推送模式；SQS 才会暂存消息直到消费者拉取。
- **用 SQS 将同一条消息发送给多个接收方。** 应使用 SNS 扇出到多个队列或端点。
- **混淆 EventBridge 与 SQS。** EventBridge 按规则将事件路由到目标；SQS 为消费者缓冲消息。
- **用户只需要单个应用或浏览器却选用完整 WorkSpaces。** 应用流式传输或 WorkSpaces Secure Browser 可能更合适。
- **以为 X-Ray 用于构建代码。** X-Ray 负责跟踪请求；CodeBuild 负责构建，CodePipeline 负责编排发布。

## 考试重点

- 为解耦、扇出分发或事件路由正确选择 SQS、SNS 或 EventBridge。
- 识别 Amazon Connect 用于联络中心，Amazon SES 用于电子邮件发送。
- 将 CodeBuild、CodePipeline、CodeDeploy 和 X-Ray 匹配到各自职责。
- 识别 WorkSpaces 和 WorkSpaces Secure Browser 属于终端用户计算服务。
- 掌握 AWS Amplify 用于托管和扩展 Web 应用（配备托管数据库和登录），AWS IoT Core 用于连接设备。

## 总结

- SQS 对消息排队使各组件按自身节奏工作；SNS 将一条消息推送给多个订阅者。
- EventBridge 按规则路由来自 AWS、自有应用和 SaaS 合作伙伴的事件。
- Amazon Connect 是云端联络中心；Amazon SES 大规模发送电子邮件。
- CodeBuild 负责构建，CodePipeline 自动化发布，X-Ray 跟踪请求。
- WorkSpaces 提供虚拟桌面；Amplify 构建并托管 Web 应用；IoT Core 连接设备。
