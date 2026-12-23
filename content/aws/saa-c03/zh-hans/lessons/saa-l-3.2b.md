---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: zh-hans
title: "批处理、大数据与事件驱动计算：Lambda 规格、AWS Batch、EMR 和 Fargate"
summary: "为事件处理、批量调度或分布式分析选择 AWS 计算模型，并测量截止时间和吞吐量。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三种媒体工作负载共享一个截止时间
一家媒体公司全天接收视频片段，并每天早晨发布质量报告。每个新片段需要轻量级元数据检查。完整转码每个输入可能耗时一小时以上，必须在发布前完成。报告团队使用 Spark 汇总数日的事件记录。团队希望减少基础设施运维，能够报告失败文件，并重现交付承诺背后的容量假设。
:::

## 选择计算方式前先衡量工作形态

| 需求 | 计算选项 | 主要容量考量 |
|---|---|---|
| 事件到达时验证单个上传的元数据 | AWS Lambda Event Functions | 调用时长、内存、并发及事件源行为 |
| 使用重试和队列策略调度许多相关容器作业 | AWS Batch | 队列顺序、计算环境容量、每项作业的 vCPU 和内存，以及截止时间 |
| 独立运行较长的容器任务 | Amazon ECS on AWS Fargate | 任务 CPU、内存、启动耗时、应用状态和外部调度器需求 |
| 执行现有的分布式 Spark 汇总 | Amazon EMR Serverless | Worker、并行任务、数据位置以及启动和 spill 成本 |

元数据检查可使用配有适当事件源的小型 Lambda 函数。将输入对象 key 和 version 作为标识记录，使消费者能够识别先前结果。文件格式错误时，作业状态应指出具体文件。上传量突然激增仍可能积压事件。异步流程应监控队列或事件路径的年龄与错误，不要仅用已成功确认的上传数衡量处理进度。

按需 Lambda Event Function 每次调用最多运行 30 分钟。Lambda Managed Instances 对同步调用支持最多 30 分钟，对符合条件的异步和事件源映射调用支持最多 90 分钟。其指南说明 Amazon MQ 和 Amazon DocumentDB 事件源映射存在例外。同步调用方可能有更短的等待上限，因此函数 timeout 并不决定完整请求的 timeout。对持续运行 100 分钟的转码任务，应选择容器方案。对于少于 90 分钟且符合条件的工作，应结合任务时长、运行时和事件处理要求，比较 Managed Instances 的费用与运维方式。

## 调整内存前检查已部署版本

[AWS CLI get-function-configuration 示例](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) 通过将版本号附加到函数名来检查已发布版本。下面的只读改编针对媒体元数据函数，仅选择运行时、内存和 timeout。使用已配置的 sandbox profile，替换为训练函数的已发布版本和 Region。投影不会显示函数环境设置。

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

版本很重要，因为候选设置可能已发布到新版本，而生产事件源仍调用旧版本或指向 alias。演练中记录事件源目标和实际运行版本。配置的 timeout 是上限；应使用观测时长评估内存规格的效果。

按需 Lambda 的 CPU 与内存成比例分配。假设相同输入集在 512 MB 下耗时 1.2 秒，在 1,024 MB 下耗时 0.5 秒。按简化的内存乘时长单位计算，前者约为 0.6 GB 秒，后者约为 0.5 GB 秒。实际费用还可能包含其他因素。对有代表性的文件比较配置内存和计费时长，并测试最大输入及慢依赖错误。等待下游 API 的工作负载，增加内存带来的加速可能不如 CPU 密集型转换明显。

使用并发量计算初始估算。如果函数每秒收到 200 个请求，平均每个运行半秒，在这些假设下稳定负载约需 100 个并发执行。为波动留出余量，并确认下游元数据存储能够承受流量。如果 reserved concurrency 将函数限制为 80，部分工作可能被限流或缓冲，具体取决于调用和队列配置。除了并发量，也要测量队列年龄和完成率。

## 定义批处理队列和完成证据

AWS Batch 负责调度作业。Job definition 描述容器映像和资源等要求。Job queue 将提交的作业送到关联的计算环境。根据作业类型、运营预算和实例选项控制需求，选择 EC2 或 Fargate 等兼容容量。若发布任务和低优先级重处理的调度优先级不同，可使用独立队列。检查最大容量，确保资源要求特殊的作业也能放入可用计算资源。

将等待容量的时间与处理时间分开测量。即使计算运行正常，如果启动或排队耗尽大部分窗口，作业仍可能错过截止时间。假设最后一次上传在 03:00 到达，06:00 发布。等待 15 分钟、处理 100 分钟、验证 20 分钟，共用 135 分钟，只剩 45 分钟恢复。完整重跑可能错过期限。若编码器支持，应保存可恢复检查点或拆分工作。成功重试也必须避免发布不完整或重复资源。

若每个编码器需要 4 个 vCPU，队列要同时运行 12 个编码器，则计划至少需要 48 个可用 vCPU。该估算还假设选定 Worker 能满足每项作业的内存需求，输出存储也能承受并发写入。监控排队和运行中的编码器数量，以及最老作业的等待时间。这些数据有助于区分容量不足与单个异常大文件处理缓慢。

根据文档行为配置作业 timeout 和重试。[AWS Batch timeout 指南](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) 区分策略允许重试的失败 attempt 与 AWS Batch 因超时而终止的作业；后者不会重试。不要预期 Fargate 上的作业运行超过 14 天。媒体作业更短，但团队仍需明确测量取消、重试和中间输出清理。

## 独立验证 Spark 结果，不要只看计算状态

EMR Serverless 为 Spark 和 Hive 等受支持框架提供运行时，团队无需运维集群。质量报告要为 Spark 应用指定 S3 输入、执行权限和输出格式。按日期分区可以减少仅读取最近几天时的工作量，但性能仍取决于数据布局和倾斜。作业状态成功只说明查询无错误退出。应使用小型受控数据集核对行数及参考聚合。

团队随后可记录元数据检查的时长分布、Batch 最长和最老作业，以及 Spark 输出和结束时间。进行一次包含迟到输入和容量压力的演练，确认设计能否赶上发布，或是否应采用已同意的截止点。每种计算选项都要根据实测限制因素评估。

:::exam-lens 匹配执行时长、打包方式和调度
Lambda 适用于符合调用和调用方限制的事件处理。Fargate 提供容器计算，Batch 增加作业调度和队列。EMR Serverless 适用于受支持的分布式分析框架。通过队列等待、启动、处理和验证时间核实截止时间。
:::
