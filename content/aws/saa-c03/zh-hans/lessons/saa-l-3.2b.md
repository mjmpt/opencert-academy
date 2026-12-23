---
id: saa-l-3.2b
exam: saa-c03
lang: zh-hans
title: "批处理、大数据与事件驱动计算：Lambda 规格配置、AWS Batch、EMR 与 Fargate"
summary: "为批处理、分析与事件驱动工作负载选择合适的托管计算服务，并合理配置 Lambda 与容器规格以满足性能目标。"
---

## 场景

一家营销分析公司有四类工作负载：每天夜间使用自定义容器处理 40,000 个图像文件、对数 TB 的点击流数据运行 Spark 作业、在上传时于一秒内完成图像缩放的函数，以及一个长期运行的 API 服务。团队目前为所有这些任务全天 24 小时运行一个大型 EC2 集群，为空闲时间支付了高额费用。您必须为每项工作负载匹配合适的托管计算服务并确定其规格。

## 核心知识

### 选择计算模型

| 工作负载形态 | 服务 | 原因 |
|---|---|---|
| 短时、事件触发、突发、按需 Event Functions 最长 30 分钟 | AWS Lambda | 无需管理服务器，按请求扩展 |
| 长期运行的容器服务 | 基于 Fargate 的 ECS 或 EKS | 无需管理节点，无运行时长限制 |
| 由大量独立作业、容器或脚本组成的队列，需批处理调度 | AWS Batch | 提供作业队列、调度与容量管理 |
| 大数据框架（Spark、Hive、Presto、Hadoop） | Amazon EMR | 托管集群、EMR Serverless、EMR on EKS |
| 负载稳定、需完全控制权、专用硬件 | EC2 | 提供最大灵活性 |
| 跨服务步骤编排 | Step Functions | 具备重试能力的状态机 |

### 配置 AWS Lambda 规格

Lambda 拥有一个核心性能调节参数：**内存**（范围为 128 MB 至 10,240 MB）。CPU 算力、网络带宽以及（超过特定阈值后的）vCPU 数量均随内存等比例扩展。CPU 受限的函数在更高内存配置下往往运行得更快，并且由于计费公式为内存乘以持续时间，总成本可能保持不变甚至下降。您可以通过测试多种配置或使用 AWS Lambda Power Tuning 与 Compute Optimizer for Lambda 来找到最佳平衡点。其他调节手段包括：

- **预置并发**保留已初始化的运行环境，从而为延迟敏感路径消除冷启动。
- **保留并发**为函数预留容量并设置上限，用于保护下游系统。
- **SnapStart** 通过从快照恢复来加快受支持运行时的冷启动速度。
- **处理器架构**：arm64（Graviton）通常成本更低且速度更快。
- **在处理程序外初始化**：在每个运行环境中仅创建一次 SDK 客户端与数据库连接。
- **超时与重试**：将超时时间设置为略高于预期执行时间。对于异步调用，请配置重试次数以及 DLQ 或失败目标。
- **事件源映射批处理大小**：对于 SQS 和 Kinesis，更大的批次规模有助于提升吞吐量。

### Fargate 与高性能容器

Fargate 任务规格将 vCPU 与内存配对组合（例如 1 vCPU 搭配 2 至 8 GB）。请选择满足实测需求的最小规格。基于 CPU、内存或 ALB 请求数配置服务自动扩展。Fargate Spot 可为可中断任务提供更低的价格。若需使用 GPU 或特定实例类型，请改用基于 EC2 容量的 ECS。

### AWS Batch

Batch 在托管 EC2、Spot 或 Fargate 容量上以容器形式运行批处理计算作业。您需要定义**作业定义**（容器镜像、vCPU、内存、命令）、带优先级的**作业队列**以及**计算环境**。Batch 会启动适当数量的实例来处理队列中的作业，并在完成后缩容至零。**数组作业**可通过索引运行数千个作业副本。结合作业依赖关系与 Step Functions 集成即可构建流水线。这非常适合夜间的图像处理任务：将 40,000 个项目作为数组作业提交，并利用 Spot 实例节省成本。

### Amazon EMR

EMR 提供诸如 Apache Spark、Hive、Presto/Trino、Flink 和 HBase 等托管大数据框架。部署选项包括：基于 EC2 集群的 EMR（长期运行或瞬态）、**EMR Serverless**（提交作业即可，无需管理集群）以及 EMR on EKS。数据通常保存在 S3（EMR 文件系统，即 EMRFS）中，因此集群可以是瞬态的：启动、处理、写出结果并终止。建议对任务节点使用 Spot 实例。与 AWS Glue 相比：Glue 是带有数据目录的无服务器 ETL 服务，而 EMR 提供对框架和集群的更高控制权。

### 边缘分布式计算

CloudFront Functions 与 Lambda@Edge 在边缘站点运行代码，以极低延迟完成请求头重写、重定向与授权检查。**AWS Local Zones**、**Wavelength** 与 **Outposts** 将计算资源部署到更靠近用户或本地数据的位置。AWS IoT Greengrass 则在设备上运行函数。当面向用户的延迟或数据本地性成为核心需求时，请选择这些方案。

### 解耦以实现独立扩展

在生产者与这些计算服务之间放置队列，使双方可以各自独立扩展。以 Lambda 作为消费者的 SQS 队列会根据积压量自动扩展函数并发。以 Auto Scaling 组作为消费者的 SQS 队列则根据每个实例承担的积压量来扩展 EC2。

## 实践运作方式

针对该分析公司：

1. 图像批处理：将图像处理器构建为容器，注册一个 Batch 作业定义（2 vCPU、4 GB），创建基于 Spot 的计算环境，并提交包含 40,000 个子任务的数组作业。
2. 点击流分析：运行一个瞬态 EMR 集群（或 EMR Serverless），从 S3 读取数据、运行 Spark 并将 Parquet 文件写回 S3。
3. 上传时图像缩放：通过 S3 事件触发配置为 1,024 MB、arm64 架构的 Lambda 函数，并设置保留并发以保护下游 API。
4. API 服务：在 Fargate 上运行 ECS 服务，前端配置 ALB 并基于请求数设置目标跟踪扩展。

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

分别在 512、1,024、2,048 和 3,008 MB 规格下测量该 Lambda 函数的表现。如果 2,048 MB 下的耗时不到 1,024 MB 下耗时的一半，那么更高的内存配置不仅速度更快，而且成本更低。

## 常见误区

- **在 Lambda 上运行长时作业。** 按需 Lambda Event Functions 每次调用最多运行 30 分钟。在 Lambda Managed Instances 上，符合条件的异步调用和事件源映射调用最多运行 90 分钟。对于需要更长时间连续运行的作业，可以比较 Batch、Fargate 和 EMR。
- **沿用默认的 128 MB 内存。** 这同时会限制 CPU 性能。请测试更大的内存规格。
- **为夜间作业维持常驻 EMR 集群。** 请使用瞬态集群或 EMR Serverless。
- **忽略并发限制。** 事件突发可能会耗尽账户级并发配额并导致其他函数遭到限流。
- **忽略 Spot 中断处理。** Batch 会自动重试，但作业本身应当具备幂等性。
- **每次调用都新建数据库连接。** 请复用连接或使用 RDS Proxy。

## 考试重点

- 根据描述的工作负载在 Lambda、Fargate、Batch、EMR 和 EC2 之间做出选择。
- 合理配置 Lambda 内存以满足性能目标，并理解内存与 CPU 的关系。
- 正确使用预置并发与保留并发。
- 面向 Spark 和 Hadoop 选择 EMR，面向无服务器 ETL 选择 Glue。
- 使用队列解耦生产者与消费者，使双方能够独立扩展。

## 总结

- Lambda 适用于短时事件驱动型任务。内存决定 CPU 性能，更高的内存配置可能使单次作业成本更低。
- Fargate 无需管理服务器即可运行长生命周期容器。
- Batch 在托管或 Spot 容量上排队并运行容器化作业。
- EMR 运行大数据框架，理想方式是采用瞬态集群或无服务器形态。
- 边缘计算可降低用户访问与本地数据处理的延迟。
- 队列使生产者与计算层得以各自独立扩展。
