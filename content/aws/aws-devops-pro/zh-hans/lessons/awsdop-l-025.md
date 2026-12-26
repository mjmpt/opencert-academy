---
id: awsdop-l-025
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-1
lang: zh-hans
title: 汇总机群运维的自定义指标
summary: 发布有用的应用程序指标，保留维度，并将选定的信号流式传输以进行集中分析。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Configure the collection
  - aggregation
  - and storage of logs and metrics.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs
  checked: '2026-12-13'
  expect:
  - asynchronously in the form of logs written to CloudWatch Logs
  - automatically extracts the custom metrics
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch-Metric-Streams.html
  title: Use metric streams
  checked: '2026-12-13'
  expect:
  - continually stream CloudWatch metrics to a destination of your choice
  - Amazon Data Firehose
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
一家全国性配送公司在三个 AWS 区域和九个工作负载账户中运行结账 API。每个团队都会发送日志，但如果不复制文件并编写一次性脚本，管理层就无法比较各区域的配送失败情况。运维工单要求制定通用指标架构、支持账户感知的仪表板，以及连接公司数据湖的数据流。
:::

## 需要了解的内容

### 选择能支持决策的指标

指标应表示运维人员能够据此采取行动的量。请求数、被拒绝的配送数、队列等待时间，以及每分钟完成的作业数，在配有时间窗口和明确单位时都很有用。应在含义可靠的位置定义测量方式。例如，当应用程序达到最终重试策略时，才将配送计为失败，而不是将每次临时网络重试都算作客户可见的失败。

CloudWatch 接受标准服务指标和自定义指标。应用程序团队可以直接发布自定义测量值，也可以使用嵌入式指标格式（EMF），将指标元数据置于结构化日志事件中。CloudWatch Logs 会接收这些事件，并异步提取指标数据。同一事件还可以保留用于解释指标数据点的字段，例如路由、结果和发布版本。当图表显示峰值而响应人员需要查看原始事件上下文时，这种方式很有用。

### 维度会增加运维复杂性

指标命名空间可将某个工作负载的测量值与无关信号分开。维度用于区分有意义的时间序列，例如 `Region`、`Service` 或 `Result`。为每个唯一请求标识符创建一个时间序列，通常对警报或机群趋势分析没有帮助，还会造成不必要的指标量。应将详细标识符放入日志，以便通过查询查找单个请求；指标维度则应限于支持分组的有限类别。

部署前应先选择架构。各区域应统一名称、单位和维度拼写。名为 `DispatchFailures` 的计数器在每个账户中都应具有相同含义。如果一个服务发布 `region`，而另一个服务使用 `aws_region`，仪表板和查询就需要特殊处理。还应统一添加所有者和环境值，以便响应人员区分生产信号和测试信号。

### 聚合不等于原始事件存储

统计数据会汇总某一时段内的指标样本。如果每个样本代表一次增量，求和适合用于计数。平均值适用于许多测量，但可能掩盖少量严重异常值。如果指标包含适当的原始样本，百分位数可以揭示其分布。应选择与运维问题相符的统计周期。五分钟总量有助于分析短暂事件；每日平均值可能会平滑掉同一事件。

配置跨账户可观测性或仪表板共享后，CloudWatch 仪表板可以显示来自多个账户和区域的指标。集中视图不会抹去源身份，也不能替代授权。应在标签或查询中保留账户和区域信息。如需在 CloudWatch 之外进行更长期的分析，指标流可以持续将指标传送到 Amazon Data Firehose 等目标。指标流是一条导出路径，因此在依赖它之前，应验证目标权限、格式、传输运行状况和下游分区方式。

### 根据数据形态选择管道

如果应用程序已经写入结构化日志，而团队既需要提取指标又需要保留事件详情，那么 EMF 很有用。已经有指标客户端的服务可能适合直接发布指标。Metric Streams 适用于持续导出指标。日志订阅适用于将日志事件路由到处理器。这些机制可以共存，但每种机制都应有负责人和明确的故障信号。

| 需求 | 合适的方法 | 检查要点 |
|---|---|---|
| 从结构化应用程序事件中提取计数器 | 在 CloudWatch Logs 中使用 EMF | 确认事件结构有效且维度数量有限 |
| 使用指标客户端发布测量值 | CloudWatch 自定义指标 | 确认命名空间、单位、周期和权限 |
| 持续将指标传送到其他系统 | CloudWatch Metric Streams | 检查 Firehose 目标和传输状态 |
| 处理单条日志记录 | CloudWatch Logs 订阅 | 独立评估使用者的规模并进行监控 |

## 实际工作方式

配送公司在 `Delivery/Checkout` 命名空间中定义 `DispatchOutcome`。每个事件都包含有限的 `Region`、`Service` 和 `Outcome` 维度。应用程序不会将订单 ID 或客户 ID 放入指标维度。这些值会保留在访问受控的日志中，以供具体调查。示例 EMF 事件如下：

```json
{
  "_aws": {
    "Timestamp": 1797160800000,
    "CloudWatchMetrics": [{
      "Namespace": "Delivery/Checkout",
      "Dimensions": [["Region", "Service", "Outcome"]],
      "Metrics": [{"Name": "DispatchCount", "Unit": "Count"}]
    }]
  },
  "Region": "eu-west-1",
  "Service": "checkout",
  "Outcome": "failed",
  "DispatchCount": 1,
  "release": "2026.12.13"
}
```

应用程序通过获批的日志传送路径将记录发送到 CloudWatch Logs。CloudWatch 会异步提取指标。团队先在非生产日志组中测试格式，然后验证指标是否以预期的命名空间、维度、单位和时间戳出现。团队还会查询原始事件，确保 `release` 仍可用于诊断。如果提取延迟或未发生，团队会先检查原始日志事件和权限，再修改警报。

监控账户使用仪表板按区域和服务比较配送失败计数。仪表板会显示账户标签，因为多个账户中可能存在同名资源。阈值警报会关联响应操作手册和服务所有者。对于季节性流量，团队会比较配送失败率与配送总数，而不是针对在高峰时段会可预测地上升的固定原始计数发出警报。如果存在且时间对齐所需的时间序列，可以使用指标数学表达该比率。

对于数据科学用途，平台团队会创建单独的 Metric Stream，并将 Firehose 设置为传输目标。团队先测试有限的数据选择，并验证记录是否以预期格式到达目标。数据湖使用者会根据时间戳和源账户元数据对记录进行分区。该数据流与应用程序警报分开监控。应用程序指标运行正常并不能证明导出路径正在传输数据；导出路径运行正常也不能证明应用程序发出了所有预期事件。

扩展架构前，审核人员会将拟议维度与现有指标时间序列进行比较。新增维度可能会使时间序列数量倍增。变更工单会记录每个维度为何数量有限，以及导出的数据会在下游保留多久。这样既能让集中式仪表板保持实用，也能通过日志存储进行详细事件调查。

:::predict 一个新的 EMF 事件将唯一请求 ID 作为指标维度，仪表板现在显示数千条独立序列。团队应如何更改？
从指标维度中移除请求 ID，并将其保留为结构化日志字段。保留服务、区域和结果等有界维度，以便聚合。验证能否从新事件中提取预期指标，并且仍可在日志中进行请求级调查。
:::

:::warning 常见陷阱
- **将请求标识符放入维度。** 将单个请求的详细信息保留在日志中，并在指标中使用有限类别。
- **各区域的名称不一致。** 发布共享架构，并在机群范围部署前进行测试。
- **认为异步提取会立即完成。** 诊断数据点缺失时，先验证原始事件，并考虑提取路径所需的时间。
- **对突发故障使用平均值。** 检查与运维问题相符的总和、速率或百分位数。
- **将仪表板当作数据收集机制。** 确认每个源都已接入，并已获准发布或共享数据。
- **认为指标流是持久的事件档案。** 如果需要事件级历史记录，应单独选择日志存储和保留期限。
:::

:::exam-lens 考试重点
- 根据所需信号和目标，选择 EMF、自定义指标、指标流或日志订阅。
- 选择支持有效聚合且不会产生请求级基数的有限维度。
- 在集中视图中保留账户和区域上下文。
- 将指标提取和下游传输视为独立的运维路径，分别进行验证。
:::

## 总结

- 围绕运维决策定义指标，并在各账户中使用一致的架构。
- EMF 会从结构化日志事件中异步提取自定义指标。
- 将高基数标识符保留在日志中，不要放入指标维度。
- 聚合周期和统计方式会改变运维人员看到的信息。
- 跨账户仪表板需要配置源身份和访问权限。
- Metric Streams 持续传送指标数据，而日志管道处理事件记录。
