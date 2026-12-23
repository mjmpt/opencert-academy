---
id: saa-l-2.1b
exam: saa-c03
lang: zh-hans
title: "无服务器架构：Lambda、Fargate、API Gateway 与 Step Functions"
summary: "判断何时使用无服务器计算，并使用 Lambda、API Gateway 和 Step Functions 设计 API 和工作流。"
---

## 场景

一家初创公司正在构建照片共享后端。流量起伏剧烈：夜间几乎没有流量，而在发送营销邮件后会出现大规模突发流量。四人团队没有专职运维人员。上传的照片必须经过调整大小、扫描和建立索引，而新用户注册流程包含多个可能失败且必须重试的步骤。他们希望无需给服务器打补丁、成本随使用量变化，并构建一个无需容量规划即可扩展的架构。

## 核心知识

### 无服务器的含义

无服务器服务意味着您无需预置或修补服务器，它能够随需求自动扩展，内置高可用性，并按实际使用量而非闲置容量收费。AWS 上的主要无服务器构建块包括 Lambda（计算）、Fargate（容器）、API Gateway（API）、Step Functions（工作流）、DynamoDB、S3、SQS、SNS、EventBridge 和 Aurora Serverless。

### AWS Lambda

Lambda 以函数形式响应事件并运行您的代码。核心特性如下：

- **触发器**：S3 事件、API Gateway、SQS、SNS、EventBridge、DynamoDB Streams、Kinesis 等。
- **配置**：内存从 128 MB 到 10,240 MB。CPU 按内存比例分配，因此对于受 CPU 限制的函数，分配更多内存通常运行更快，有时甚至更便宜。按需 Lambda Event Functions 每次调用最多运行 30 分钟。在 Lambda Managed Instances 上，符合条件的异步调用和事件源映射调用最多运行 90 分钟。`/tmp` 中的临时存储空间最大为 10,240 MB。
- **并发**：每个同时处理的请求都需要一个执行环境。账户具有默认的区域级并发配额（每个区域 1,000，可申请提高）。**预留并发**可保证并限制某个函数的并发份额。**预置并发**可保持环境处于已初始化状态，从而消除冷启动延迟。
- **冷启动**：新环境中的第一个请求会产生初始化延迟。可通过缩小代码包体积、使用更轻量的运行时、启用预置并发或在支持的运行时上使用 SnapStart 来减少延迟。
- **调用类型**：同步调用（API Gateway 会等待响应）、异步调用（S3 和 SNS，带有重试机制以及 DLQ 或失败目标）以及事件源映射（Lambda 轮询 SQS、Kinesis、DynamoDB Streams）。
- **VPC 访问**：函数可以附加到私有子网以访问 RDS 数据库。请使用 RDS Proxy 以避免耗尽数据库连接。
- **层与容器镜像**用于打包依赖项。Lambda 函数是无状态的，因此状态应存储在 DynamoDB、S3 或 ElastiCache 中。

Lambda 适合简短、事件驱动、具有突发性的工作负载。对于需要连续运行较长时间的作业，请比较调用模式的时限与 Fargate 任务所需的运行时间。

### AWS Fargate

Fargate 是面向 ECS 和 EKS 容器的无服务器计算引擎。您只需为每个任务或 Pod 定义 CPU 和内存，AWS 就会运行它，无需您管理 EC2 实例。它适合长时间运行的服务、超出 Lambda 限制的任务以及已经使用容器的团队。

### Amazon API Gateway

API Gateway 可以任意规模创建、发布和保护 API。

| 类型 | 用途 |
|---|---|
| REST API | 完整功能集：API 密钥、使用计划、请求验证、缓存、WAF、资源策略、私有 API |
| HTTP API | 成本和延迟更低、支持 JWT 授权方、功能较精简 |
| WebSocket API | 双向通信、聊天和实时仪表板 |

它可以通过 VPC 链路与 Lambda、HTTP 后端、其他 AWS 服务以及 VPC 资源集成。需要了解的功能包括：节流（默认账户级限制，支持按阶段和按方法覆盖）、REST API 的响应**缓存**、阶段与金丝雀发布、授权方（IAM、Cognito、Lambda）以及请求和响应转换。触发节流时，API Gateway 会返回 HTTP 429。

### AWS Step Functions

Step Functions 将工作流编排为使用 Amazon States Language 定义的**状态机**。状态类型包括 Task、Choice、Parallel、Map、Wait、Pass、Succeed 和 Fail。内置的重试与捕获、错误处理以及可视化执行历史记录，消除了编写自定义协调代码的需要。存在两种工作流类型：

| 类型 | 持续时间 | 典型用途 |
|---|---|---|
| Standard | 最长一年，精确一次工作流执行 | 长时间运行的业务流程、人工审批 |
| Express | 最长五分钟，至少一次，极高并发速率 | 流式数据处理、IoT、高容量事件处理 |

Step Functions 可直接与超过 200 种 AWS 服务集成，因此许多步骤完全不需要 Lambda 代码。请使用它来代替互相直接调用的 Lambda 函数链，后者会造成耦合且隐藏故障。

### 其他托管构建块

AWS Transfer Family 提供由 S3 或 EFS 支撑的托管 SFTP、FTPS 和 FTP 端点，使传统合作伙伴集成无需服务器。Amazon Cognito 处理用户登录。AWS AppSync 提供托管 GraphQL。选择**专用托管服务**可以减少运维工作：使用 DynamoDB 而不是自建键值存储，使用 SQS 而不是自行运行消息代理。

## 实践运作方式

照片处理管道：

1. 移动应用使用预签名 URL 将照片上传到 S3。
2. S3 事件调用一个 Lambda 函数来创建缩略图（经测试后将内存设置为 1,024 MB）。
3. 运行一个 Step Functions Standard 工作流：使用 Amazon Rekognition 扫描图像，使用 Choice 状态根据结果分支，将元数据写入 DynamoDB，并通过 SNS 通知用户。每个任务都配置了带指数退避的重试，以及路由到故障处理器的 Catch。
4. API Gateway（带 Cognito JWT 授权方的 HTTP API）通过一个读取 DynamoDB 的 Lambda 函数公开照片列表。
5. 为缩略图函数设置 200 的预留并发，以保护数据库和其他函数免受流量洪峰冲击。

带重试机制的状态机片段如下：

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

通过 CLI 设置内存和超时时间：

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## 常见误区

- **将 Lambda 用于运行一小时的作业。** 分配长时作业之前，请检查所选调用模式的时限。如果作业需要超出该时限的运行时间，可以考虑 Fargate 或 Batch。
- **放任 Lambda 扩展并直接冲击数据库。** 数千个并发连接会压垮 RDS。请使用 RDS Proxy 或预留并发。
- **在函数中存储状态。** 执行环境会被随意重用或销毁。请使用 DynamoDB 或 S3。
- **使用直接调用串联函数。** 请改用 Step Functions 或队列。
- **将 API 密钥当作身份验证。** 请使用授权方。
- **忽视关键延迟路径上的冷启动。** 请使用预置并发或更换计算模型。

## 考试重点

- 判断何时适合无服务器架构，何时更适合容器或实例。
- 合理配置 Lambda 的内存、超时和并发，并熟知其限制。
- 选择 API Gateway 类型和授权方式。
- 选择 Step Functions 进行编排，并区分 Standard 与 Express。
- 使用 Transfer Family 和其他托管服务替代自建服务器。

## 总结

- 无服务器服务能够自动扩展、无需修补且按使用量收费。
- Lambda 运行简短的事件驱动代码：按需调用最长 30 分钟、最高 10,240 MB 内存、具备并发控制。
- Fargate 无需服务器即可运行容器，且没有短暂的时间限制。
- API Gateway 发布具有节流、缓存和授权方功能的 REST、HTTP 和 WebSocket API。
- Step Functions 协调带有重试和错误处理的工作步骤。
- 使用专用的托管服务以减少运维工作。
