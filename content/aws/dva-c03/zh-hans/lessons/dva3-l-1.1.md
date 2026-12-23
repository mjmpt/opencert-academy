---
id: dva3-l-1.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: zh-hans
title: AWS 上的应用程序模式：耦合、状态以及同步与异步
summary: 如何在单体架构、微服务、事件驱动、编舞与编排之间做出选择，以及为什么无状态、松耦合与异步设计在面对故障时更具韧性。
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain1.html
  title: DVA-C03 exam guide, Domain 1 (AWS)
  checked: 2026-12-13
  expect:
  - tightly coupled
  - loosely coupled
  - AI-assisted development tools
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions (AWS Lambda)
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge?
  checked: 2026-12-13
  expect:
  - event bus
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is Step Functions?
  checked: 2026-12-13
  expect:
  - state machine
---

:::brief 同步下游耦合导致订单结账阻塞
一家小型商店在一台服务器上以单个大型应用程序的形式运行其网上商店。订单代码、发票 PDF 生成器和电子邮件发送器都位于同一个进程中。在黑色星期五期间，PDF 生成器变慢，Web 线程因此等待它处理，即使付款已经完成，客户在结账时仍会遇到超时。您的主管要求您提出一种设计方案，使缓慢的发票步骤不会阻塞订单处理。为此，您需要掌握开发者认证考试第一项任务的核心词汇：架构模式、状态、耦合，以及同步调用与异步调用。
:::

## 选择耦合度、状态与同步/异步边界

### 单体架构与微服务

**单体（Monolithic）**应用程序作为一个整体单元交付。一次部署包含所有内容。最初构建和测试很简单，但更改一个功能意味着必须重新部署整个应用，而且一个缓慢的组件可能会耗尽其余组件的资源。

**微服务（Microservices）**设计将应用程序拆分为小型服务，每个服务负责一项工作并拥有自己的数据，彼此之间通过 API 或消息通信。团队可以按自己的节奏部署服务。代价是移动部件更多：网络调用可能会失败，版本必须保持兼容，而且您需要链路追踪来跟踪跨多个服务的单个请求。在 AWS 上，微服务通常由 AWS Lambda 函数、Amazon ECS 或 Amazon EKS 上的容器，或两者的组合构建。

### 有状态与无状态

**有状态（Stateful）**组件在请求之间将客户端信息保存在自己的内存或磁盘中，例如存储在 Web 服务器 RAM 中的登录会话。如果该服务器宕机，或者负载均衡器将下一个请求发送到另一台服务器，状态就会丢失。

**无状态（Stateless）**组件在请求之间不保留任何信息。任何实例都可以服务任何请求，因为所需的一切都随请求一起到达，或存储在共享存储中。无状态组件通过添加副本来水平扩展，通过替换副本来恢复。AWS Lambda 正是基于这一理念构建的：每次调用都可能在不同的执行环境中运行，因此您决不能依赖本地内存或 `/tmp` 目录在调用之间保留数据。请将共享状态放入专门为此构建的服务中：用 Amazon DynamoDB 存储记录，用 Amazon ElastiCache 存储高速会话数据，用 Amazon S3 存储文件。

### 紧耦合与松耦合

当一个组件需要另一个组件处于运行状态、位于已知地址、使用精确格式并快速响应时，这两个组件就是**紧耦合（Tightly coupled）**的。如果订单代码直接调用发票生成器，订单代码就与它紧耦合。

当两个组件之间存在队列、主题或事件总线等中介时，它们就是**松耦合（Loosely coupled）**的。发送方交出消息后即可继续执行。接收方可以运行缓慢、离线几分钟、被替换或进行扩缩容，而发送方无需知晓。松耦合是在 AWS 上实现容错的主要手段。

### 同步与异步

在**同步（Synchronous）**调用中，调用方会等待响应。浏览器调用 API 并等待 JSON 响应就是同步调用。这种方式易于推理，但调用方会继承被调用方的延迟和故障。

在**异步（Asynchronous）**调用中，调用方发送请求后不等待结果。工作会被放入队列或交给稍后处理的服务。AWS Lambda 同时支持这两种模式：使用 `RequestResponse` 调用类型时调用方会等待；使用 `Event` 时，服务接收请求后快速返回并在后台运行函数，失败时会自动重试。

### 事件驱动设计、编舞与编排

在**事件驱动（Event-driven）**架构中，组件会对事件做出反应，事件是表明某事已发生的记录（例如“订单已创建”、“文件已上传”）。生产者不知道谁在消费这些事件。Amazon EventBridge 根据规则将事件从**事件总线（Event bus）**路由到目标，Amazon S3 可以在对象更改时发出事件，Amazon DynamoDB Streams 可以发出项目变更事件。

当多个服务参与同一个业务流程时，有两种协调方式：

- **编舞（Choreography）**：没有中央控制器。每个服务对事件做出反应并发出新事件。它高度解耦，但整个流程只能通过阅读所有规则才能看清，因此难以调试。
- **编排（Orchestration）**：由中央协调器按顺序调用每个步骤、处理错误并维护流程状态。AWS Step Functions 就是这样的编排器：您定义一个**状态机（State machine）**，由它负责运行、重试和分支。流程集中在一处清晰可见，但协调器本身也是需要设计的一部分。

**扇出（Fanout）**指一条消息发送给多个消费者。Amazon SNS 将一条消息发布到每个已订阅的队列、函数或终端节点。Amazon EventBridge 可以通过匹配规则将一个事件发送到多个目标。

### 对比

| 选择 | 适用场景 | 注意事项 |
|---|---|---|
| 单体架构 | 小型团队、早期产品、部署简单 | 一个缓慢的部分会影响整体 |
| 微服务 | 独立团队、不同的扩展需求 | 网络故障、版本控制、链路追踪 |
| 同步调用 | 调用方需要立即获得结果（登录、价格查询） | 延迟和故障会传播给调用方 |
| 异步调用 | 工作可以稍后完成（电子邮件、PDF、缩略图） | 必须处理重试、重复消息和状态查询 |
| 编舞（Choreography） | 服务较少、反应简单 | 流程隐蔽、难以追踪 |
| 编排（Orchestration） | 带有错误处理和补偿的多步骤流程 | 需要维护集中的状态机定义 |

## 在不丢失请求可见性的前提下解耦慢任务

回到商店的场景。目标是：订单必须快速保存并确认，发票生成紧随其后且不阻塞结账。

1. 订单服务将订单写入 DynamoDB，并发布一个 `OrderCreated` 事件，然后立即向客户返回 `201`。
2. 一条 EventBridge 规则匹配该事件，并将其发送到名为 `invoice-jobs` 的 Amazon SQS 队列。
3. 一个 Lambda 函数从队列读取消息，生成 PDF 并将其存储到 S3。
4. 如果函数失败，消息会返回队列并重试。达到设定的失败次数后，消息会移至死信队列，供人工排查。

可以使用 AWS CLI v2 创建执行第 2 步的 EventBridge 规则：

```bash
aws events put-rule \
  --name order-created-to-invoice \
  --event-pattern '{"source":["shop.orders"],"detail-type":["OrderCreated"]}'

aws events put-targets \
  --rule order-created-to-invoice \
  --targets 'Id=invoice-queue,Arn=arn:aws:sqs:eu-west-1:111122223333:invoice-jobs'
```

生产者代码使用 SDK 发布事件。以下 Python（boto3）示例展示了这种异步交接：

```python
import json
import boto3

events = boto3.client("events")

def publish_order_created(order_id: str, total: str) -> None:
    events.put_events(
        Entries=[{
            "Source": "shop.orders",
            "DetailType": "OrderCreated",
            "Detail": json.dumps({"orderId": order_id, "total": total}),
            "EventBusName": "default",
        }]
    )
```

现在黑色星期五的流量峰值已不再造成威胁：队列可以缓冲积压，发票消费者可以扩容或稍后追赶处理，结账延迟不再受制于 PDF 步骤。该设计也变成了无状态的：由于订单保存在 DynamoDB 而不是内存中，订单服务的任何副本都可以处理任何请求。

如果流程增加了更多步骤（预留库存、扣款、发送发票，并在某一步失败时撤销前面的步骤），像 Step Functions 这样的编排器会比一连串事件更合适，因为失败路径（“退款并释放库存”）可以明确写进同一个状态机中。

:::predict 结账 API 在回复浏览器前等待生成发票 PDF。如何在不丢失任务的情况下提升响应速度？
使用 SQS 等方式将发票请求异步入队，并立即向浏览器返回已受理的订单引用。
:::

:::warning 避免在不稳定服务之间串联同步调用
- **将会话状态存储在实例中。** 用户在一台服务器上登录，下一个请求落到另一台服务器上，会话就会丢失。请将会话保存在 ElastiCache 或 DynamoDB 中，或使用客户端携带的签名令牌。
- **同步调用所有依赖项。** 一个缓慢的下游服务会占满您的所有线程或 Lambda 并发配额。对于用户不需要立即获得结果的操作，请使用队列或事件。
- **假设严格一次交付（Exactly-once delivery）。** 队列和事件总线可能会多次投递同一条消息。消费者必须具备幂等性，即处理同一条消息两次与处理一次具有相同的效果。
- **缺乏可观测性的编舞。** 当许多服务相互响应彼此的事件时，没有人能看清完整流程。请添加链路追踪和关联 ID，或将流程迁移到编排器。
- **将 Lambda `/tmp` 或全局变量视为持久存储。** 它们在预热的执行环境中可能会在调用之间保留，但并不保证如此。切勿依赖它们来保证业务正确性。
- **混淆这两个概念。** 松耦合关注的是组件之间的依赖关系，异步关注的是是否等待结果。通过 API 进行的同步调用仍然可以是松耦合的，而对硬编码终端节点的异步调用仍然可能是紧耦合的。
:::

:::exam-lens 根据需求选择同步或异步集成方式
- 在简短的场景题中选择能消除故障或扩展瓶颈的模式：在生产者与消费者之间放置队列，对需要补偿的多步骤流程使用编排。
- 识别无状态设计，并能够指出在水平扩展时共享状态应存放在何处。
- 区分扇出（SNS、EventBridge 规则）与点对点队列（SQS）。
- 根据调用方是否需要立即获得结果来决定使用同步还是异步调用。
- 明确 Step Functions 负责编排、EventBridge 负责路由事件，且异步设计需要幂等消费者。

核心要点：

- 单体架构简单，微服务可独立扩展和部署，但会引入网络故障模式。
- 无状态组件在请求之间不保留任何状态，因此任何副本都可以服务任何请求。
- 通过队列、主题和事件总线实现的松耦合能够隔离故障并吸收流量峰值。
- 同步调用会等待响应，异步调用则将工作交出后继续执行。
- 编舞对事件做出反应，编排（Step Functions）则控制一个清晰可见的工作流。
- 默认假设至少一次交付（At-least-once delivery），并编写幂等的消费者。
:::
