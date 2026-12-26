---
id: aip-l-2.2b
exam: aip-c01
exam_version: exam guide AIP-C01 (no version number or date shown on the guide pages read)
objective_ids:
- aip-2.2
lang: zh-hans
title: 批量、无服务器与异步推理模式
summary: 根据批量大小、延迟容忍度和流量模式，在 Amazon Bedrock 批量推理、Amazon SageMaker Serverless Inference 与 SageMaker Asynchronous Inference 之间做出选择。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/batch-inference.html
  title: Process multiple prompts with batch inference
  checked: 2026-12-06
  expect:
  - generate responses asynchronously
  - Amazon S3 bucket
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
  title: Deploy models with Amazon SageMaker Serverless Inference
  checked: 2026-12-06
  expect:
  - Serverless Inference
  - Provisioned Concurrency
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
  title: Asynchronous inference
  checked: 2026-12-06
  expect:
  - Asynchronous inference
  - AsyncInferenceConfig object
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/monitoring-eventbridge.html
  title: Monitor Amazon Bedrock job state changes using Amazon EventBridge
  checked: 2026-12-06
  expect:
  - GetModelInvocationJob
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
一个法律分析团队每周运行三类非交互式工作负载：每晚对 150 万条合同条款使用基础模型进行抽取；一个自定义 PyTorch 文档分类器容器，在短暂的突发之间会空闲数小时；以及一个多模态文档解析器，接收 450 MB 的 PDF 文件包，每个作业最长耗时 25 分钟。若让实时实例全天候运行，会在空闲时段浪费资金；而同步 API 网关则会在 25 分钟的作业上超时。您必须在 Amazon Bedrock 批量推理、Amazon SageMaker Serverless Inference 和 Amazon SageMaker Asynchronous Inference 之间做出选择。
:::

## 核心知识

### Amazon Bedrock 批量推理

Amazon Bedrock 批量推理允许您将大量提示词存放在 **Amazon S3 存储桶** 的文件中提交，并将响应**异步生成**回 S3。您无需发起数百万次在线调用，也无需管理客户端的速率限制，只需以 `InvokeModel` 或 `Converse` API 格式打包记录，提交一个批量作业，并在完成后从 S3 检索输出文件。

请特别注意 Bedrock 批量推理的三条已记载规则：

- **不支持预置模型。** 批量推理不支持预置吞吐量模型。
- **Converse 格式下的工具调用限制。** 以 `Converse` 调用类型配置的批量作业不支持工具调用；任何包含 `toolConfig` 的记录都会以 400 错误失败。如果您需要在批量作业中使用工具调用，请以 `InvokeModel` 调用类型创建作业，并以模型的原生格式提供每个 `modelInput`。结构化输出适用于两种调用类型。
- **事件驱动的监控。** 与其循环轮询 `GetModelInvocationJob`（这会浪费计算资源，并有触发 API 速率限制的风险），不如使用 Amazon EventBridge 规则近乎实时地响应**批量推理作业**的状态变化。

（课程 `aip-l-4.1` 详细介绍了批量推理的定价折扣。）

### Amazon SageMaker Serverless Inference 与冷启动

**Amazon SageMaker Serverless Inference** 用于托管自定义 ML 模型，无需您选择 EC2 实例类型或编写扩缩策略。当流量停止时，端点会缩减到 0，您只需为计算时长和处理的数据量付费，因此对于不频繁或不可预测的流量突发来说很划算。

关键的架构规格和限制决定了某个模型是否适合使用 Serverless Inference：

- **内存、CPU 与存储。** 可选择的内存范围为 1024 MB（1 GB）、2048 MB、3072 MB、4096 MB、5120 MB 或 6144 MB（6 GB），通常应至少与模型大小相当；vCPU 数量与内存成比例扩展，且每个无服务器端点都提供 5 GB 的临时磁盘存储。
- **容器设计。** 容器镜像上限为 10 GB。与可能为每个 vCPU 生成一个工作进程的实时端点不同，AWS 建议每个无服务器容器只运行一个工作进程，并且只加载一份模型副本。在引用该镜像的所有端点被删除之前，SageMaker 会使用 SageMaker 拥有的 AWS KMS 密钥对镜像的托管副本进行加密。
- **并发配额。** 每个区域最多可以托管 50 个无服务器端点，单个端点的并发调用上限最高可设为 200（超出该上限的调用将被限流）。在美国东部（弗吉尼亚北部）、美国东部（俄亥俄）、美国西部（俄勒冈）、欧洲（爱尔兰）、欧洲（法兰克福）、亚太地区（东京）、新加坡和悉尼等主要区域，账户范围内共享的无服务器并发为 1,000；在其他受支持的区域则为 500。
- **冷启动与预置并发。** 当空闲端点接收到流量，或并发请求超出预热容量时，启动计算资源会产生冷启动延迟，延迟长短取决于模型大小、下载时间和容器启动时间。请使用 CloudWatch 的 `OverheadLatency` 指标监控冷启动时长。若要消除可预测流量突发带来的冷启动，请启用**预置并发**（其值必须始终小于或等于端点的最大并发数），使资源保持初始化状态，从而在毫秒级内做出响应。您可以借助 Application Auto Scaling 扩缩预置并发，但 AWS 指出，在 AWS CloudFormation 中不支持对采用预置并发的 Serverless Inference 使用 Application Auto Scaling。
- **功能排除与迁移规则。** Serverless Inference 不支持 GPU、AWS Marketplace 模型包、私有 Docker 注册表、多模型端点、VPC 配置、网络隔离、数据捕获、多个生产变体、Model Monitor 或推理管道。您可以将无服务器端点更新为实时端点，但一旦转换，就无法回滚到无服务器；将实时端点转换为无服务器会以 `ValidationError` 失败。

### Amazon SageMaker Asynchronous Inference

**Amazon SageMaker Asynchronous Inference** 会将传入的请求排队并异步处理，因此它适用于**大负载（最大 1 GB）**、**长处理时间（最长 1 小时）**，以及可接受近实时延迟的场景。与 Serverless Inference 不同，它运行在 SageMaker 端点实例上（支持 GPU 实例和 VPC 配置，除非受到已记载的排除项限制），同时在请求队列为空时仍可自动扩缩至零个实例。

在调用 `CreateEndpointConfig` 时，将一个 **`AsyncInferenceConfig` 对象** 添加到 `EndpointConfig` 中，即可启用异步模式。一旦附加了 `AsyncInferenceConfig`，该端点就只能接受异步调用。要调用它，请先将请求负载上传到 Amazon S3，然后将 S3 指针传递给 **`InvokeEndpointAsync`**。SageMaker 会立即返回一个请求标识符和输出 S3 位置，将工作排入队列，把预测结果写入 S3，并可选择将成功或错误通知发布到 Amazon SNS。

### 按延迟、负载和数据量进行选择

将工作负载特征直接与服务的边界进行匹配：

- 当您拥有大量离线的提示词数据集，面向托管的 Bedrock 基础模型，不需要交互式响应，并希望以 S3 输入、S3 输出的方式执行且无需管理端点时，请选择 **Bedrock 批量推理**。
- 当您的自定义 CPU 模型内存需求低于 6 GB RAM、容器大小低于 10 GB，且流量存在空闲期、推理时间较短时，请选择 **SageMaker Serverless Inference**；只有当可预测的突发无法容忍 `OverheadLatency` 冷启动时，才添加预置并发。
- 当负载超出实时或无服务器的限制（最大 1 GB）、处理需要数分钟直至 1 小时，或模型需要 GPU 计算，同时又希望在作业之间缩减至零时，请选择 **SageMaker Asynchronous Inference**。

## 实践运作方式

对于 Amazon Bedrock 上每晚进行的合同抽取批量作业，S3 输入文件中的每一行都提供一个 `modelInput` JSON 对象。由于抽取流水线还会传递工具定义，团队以 `InvokeModel` 调用类型配置该批量作业（因为 `Converse` 批量作业会以 400 错误拒绝 `toolConfig`）：

```json
{
  "modelInput": {
    "messages": [
      {
        "role": "user",
        "content": "Extract the governing law and termination notice days from clause 14."
      }
    ],
    "max_tokens": 1024
  }
}
```

法律分析团队通过以下架构执行其三个工作负载：

1. **每晚处理 150 万条条款的抽取：** 使用 `modelInput` 将 JSONL 输入文件上传到 Amazon S3，启动 Bedrock 批量推理作业，并附加一个 Amazon EventBridge 规则，以捕获作业完成事件，而不是轮询 `GetModelInvocationJob`。
2. **间歇性运行的 PyTorch 分类器：** 在 SageMaker Serverless Inference 上部署单工作进程的 CPU 容器（镜像小于 10 GB，内存最高 6144 MB），使用 CloudWatch 的 `OverheadLatency` 跟踪冷启动情况，并且仅当早高峰的突发超出延迟目标时，才添加预置并发。
3. **450 MB 多模态解析器（运行时长 25 分钟）：** 将每个文件包上传到 Amazon S3，在 `CreateEndpointConfig` 中为端点配置 `AsyncInferenceConfig`，调用 `InvokeEndpointAsync`，订阅 Amazon SNS 以接收完成提醒，并在队列清空时将实例自动扩缩至 0。

### 批量、无服务器与异步推理对比

| 模式 | 最大负载 / 运行时长 | 冷启动 / 空闲扩缩 | 计算与托管 | 主要限制 |
|---|---|---|---|---|
| Bedrock 批量推理 | 较大的 S3 提示词文件；离线异步作业 | 无服务器托管作业；无空闲实例 | 托管的 Bedrock 基础模型 | 不支持预置吞吐量；批量 Converse 不支持 `toolConfig` |
| SageMaker Serverless Inference | 同步请求；内存最高 6144 MB | 缩减至 0；冷启动（`OverheadLatency`），除非使用预置并发 | 仅 CPU 的托管容器（镜像最大 10 GB） | 不支持 GPU、VPC 配置、私有注册表，不能从实时端点回滚 |
| SageMaker Asynchronous Inference | 最大 1 GB 的 S3 负载；运行时长最长 1 小时 | 请求排队；实例数量可自动扩缩至 0 | 完整的 SageMaker 实例（CPU 或 GPU） | 一旦设置 `AsyncInferenceConfig`，端点只接受 `InvokeEndpointAsync` |

:::predict 索赔团队每晚提交大型归档，分析人员需要在次日早晨前拿到结果。另一个客户聊天功能必须在每次交互期间响应。这两种工作负载分别适合哪种推理模式？
如果完成时限可以接受，则对排队等待处理的归档使用批量推理；聊天则使用同步实时路径。如果交互式请求可以耗时更长并容忍排队响应，可根据负载和延迟要求评估异步推理。应根据工作负载时间安排和响应约定来选择，而不是一味偏好某一种端点。
:::

:::warning 常见误区
- **在 Bedrock 批量推理中对 `Converse` 格式使用 `toolConfig`。** 在 `Converse` 批量模式下，包含 `toolConfig` 的记录会以 400 错误失败；当批量作业需要工具定义时，请切换为 `InvokeModel` 调用类型。
- **尝试将 SageMaker 实时端点转换为无服务器。** 将基于实例的实时端点更新为无服务器会抛出 `ValidationError`，而且将无服务器转换为实时是单向的。
- **在 SageMaker Serverless Inference 上部署 GPU 或 VPC 隔离的模型。** GPU 和 VPC 配置都不被 Serverless Inference 支持；应改用实时端点或异步端点。
- **在无服务器容器内生成多个工作进程。** 与实时容器不同，无服务器容器应只运行一个工作进程并加载一份模型副本，以保持在 6 GB 内存上限之内。
- **持续轮询 `GetModelInvocationJob` 以等待批量作业完成。** 频繁轮询会消耗计算资源并有触发 API 限流的风险；应由 Amazon EventBridge 事件触发后续步骤。
:::

:::exam-lens 考试重点
- 了解 Bedrock 批量推理会读写 Amazon S3，拒绝在 `Converse` 作业上使用 `toolConfig`（需改用 `InvokeModel`），不在预置模型上运行，并与 EventBridge 集成以获取状态变化。
- 了解 SageMaker Serverless Inference 的限制（1024 至 6144 MB 内存、5 GB 临时存储、10 GB 容器上限、每端点 200 的最大并发、500 或 1,000 的区域账户并发、`OverheadLatency`、预置并发，以及 GPU 和 VPC 等被排除的功能）。
- 了解 SageMaker Asynchronous Inference 的规格（通过 S3 传递最大 1 GB 的负载、最长 1 小时的处理时间、`CreateEndpointConfig` 中的 `AsyncInferenceConfig`、`InvokeEndpointAsync`、SNS 通知，以及可自动扩缩至零）。
:::

## 总结

- Bedrock 批量推理从 S3 到 S3 异步处理海量提示词数据集，无需管理端点，并与 EventBridge 配合以消除轮询。
- SageMaker Serverless Inference 可在空闲期将 CPU 模型缩减至零，使用 `OverheadLatency` 衡量冷启动，并使用预置并发为可预测的突发预热。
- SageMaker Asynchronous Inference 可处理最大 1 GB 的负载和 1 小时的运行时长，其排队实例在空闲时仍可缩减至零。
- 根据负载大小、执行时间、GPU/VPC 需求和延迟容忍度进行匹配，可以避免实时超时，也能减少空闲计算资源的浪费。
