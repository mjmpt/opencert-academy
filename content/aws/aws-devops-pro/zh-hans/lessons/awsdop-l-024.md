---
id: awsdop-l-024
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-4-2
lang: zh-hans
title: 分析遥测数据以定位运营问题
summary: 关联指标、日志、审计记录和配置证据，以检测并调查服务问题。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain4.html
  title: DOP-C02 Domain 4 task statements
  checked: '2026-12-13'
  expect:
  - Audit, monitor, and analyze logs and metrics to detect issues.
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch?
  checked: '2026-12-13'
  expect:
  - alarms that continuously monitor CloudWatch metrics
  - CloudWatch Logs Insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: '2026-12-13'
  expect:
  - turn log data into numerical CloudWatch metrics
  - Filters do not retroactively filter data
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is Amazon CloudWatch Logs?
  checked: '2026-12-13'
  expect:
  - querying your logs with a powerful query language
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
一家软件公司在发布后不久发现结账失败次数激增。其仪表板显示 CPU 利用率正常，但客户报告错误，团队无法判断问题是仅发生在一个 Region，还是与近期 API 更改有关。运营负责人需要一种可重复的方法来关联指标、日志和审计事件，然后区分真实的服务回归与不完整的遥测信号。
:::

## 需要了解的内容

### 先提出问题，再选择证据

监控用于检测值得关注的状况；分析用于解释发生了什么以及应采取什么行动。有效的调查始于具体问题：错误率是否上升、哪个操作失败、发生了什么变化，以及哪个部署或账户受到影响？CloudWatch 指标提供已知测量值的时间序列。日志保留事件详情。CloudTrail 记录 AWS API 活动。AWS Config 根据规则评估资源配置。这些来源回答的是相关但不同的问题，不应将它们视为可以互换。

指标警报会根据已配置的周期评估某个指标或表达式，并将结果与阈值或异常模型进行比较。当存在明确的运营边界时，静态阈值很合适，例如服务错误数应保持在已知上限以下。当正常行为会随时间变化时，异常检测可以对预期范围建模。这两种方法都不能证明根本原因。警报的实用性取决于其指标、周期、缺失数据处理方式和通知路由。检查指标是否有足够的数据，以及警报状态转换是否到达预期的响应人员。

### 日志和查询可揭示事件上下文

CloudWatch Logs Insights 支持对日志数据进行交互式搜索和分析。与脆弱的文本匹配相比，结构化字段可使查询更清晰。查询可以筛选时间范围、选择相关字段、按状态或路由聚合，并按数量排序。将时间窗口缩小到报告的事件期间，并与已知正常的时段进行比较。查询结果是关于已摄取事件的证据；没有匹配项可能意味着没有事件发生，但也可能意味着采集失败、解析方式发生变化，或选择了错误的日志组。

指标筛选器可以将匹配的日志事件汇总为 CloudWatch 指标，用于仪表板和警报。它们适用于重复计数，但其值不能替代底层事件详情的保留。指标筛选器只会针对创建后到达的事件发布数据，并且可能发生重复传递。如果调查依赖指标设计中未捕获的维度或事件字段，请使用 Logs Insights 或分析目标。

### 审计和配置证据回答不同的问题

CloudTrail 事件历史记录和跟踪有助于识别 API 活动，包括谁或什么对象在何时调用了 AWS API。CloudTrail 记录不一定能解释应用程序行为。AWS Config 规则评估受支持的资源配置，并可显示资源是否符合期望状态。Inspector 根据其支持的评估提供安全调查结果。这些系统都能为运营审查提供证据，但各自的范围和数据模型不同。例如，Config 规则可以指出资源违反了配置要求，而应用程序日志可以显示请求失败。

在安全的前提下，使用时间戳、账户、Region、资源标识符、部署版本和请求标识符来关联证据。在绘制时间线之前，检查时钟和解析方面的假设。跨账户仪表板可以在监控账户中显示已关联源账户的指标和日志。这可以减少切换上下文的次数，但仍需有意配置访问权限、源账户接入和账户身份。仪表板只是展示层；它不会收集缺失的遥测数据，也不会自行授予权限。

### 响应前先解读遥测限制

CPU 指标正常并不能排除数据库瓶颈、下游超时、连接池耗尽或应用程序缺陷。队列增长可能表示生产者的速度超过了消费者，但必须结合处理速率和消息年龄来解读。Application Load Balancer 的 5xx 错误增加可能反映目标故障或路由行为。选择与服务路径相匹配的指标，并使用日志或跟踪检查失败请求。

使用包含四个节点的时间线：症状开始、相关指标变化、部署或基础设施变化以及恢复。只有在流量和采样具有可比性时，才比较不同 Region 和版本。如果数据流存在缺口，在断定工作负载处于空闲状态之前，先检查代理状态、权限、限流和日志传递。根据保留规则保存原始证据，并记录事件报告中使用的查询、时间范围和仪表板状态。

## 实际工作方式

结账团队收到一张工单，其中注明故障在五分钟内开始，并影响两个 Region。响应人员首先检查负载均衡器的请求数、5xx 错误数和目标响应时间，然后将这些数据与部署标记进行比较。错误指标只在某个 Region 于发布后上升。CPU 和内存保持正常，这缩小了假设范围，但不能确定原因。响应人员会在同一时间段检查目标运行状况和应用程序日志。

Logs Insights 查询按路由和状态对近期 JSON 事件进行分组。以下示例查询适用于应用程序实际发出的字段。字段名称必须与日志架构一致；如果不验证架构就复制查询，可能会得到空结果。

```text
fields @timestamp, requestId, route, status, release
| filter status >= 500
| stats count(*) as failures by route, release
| sort failures desc
```

查询显示，一个结账路由和一个版本导致了大多数失败。响应人员检查有代表性的事件，从事件记录中删除任何敏感值，并比较成功请求与失败请求。随后，CloudTrail 显示部署角色在大致相同的时间更新了安全组。这只是调查线索，并非证明：团队会检查更改集和目标可达性，然后再将失败归因于该更改。

接下来，操作人员打开 AWS Config 中受影响资源的时间线，并检查安全组更改是否符合已批准的配置。团队使用 CloudTrail 获取操作者和 API 证据，使用 Config 获取配置历史和合规性评估，使用应用程序日志了解请求行为。异常检测警报可以突出显示偏离基线的异常情况，而静态阈值可以针对已知的不可接受错误级别发出警报。事件路由会通过已配置的通知目标，将警报发送给该服务的值班人员。

对于多账户分析，运营账户使用 CloudWatch 跨账户可观测性，查看已关联源账户中的指标、日志和跟踪。仪表板包含账户和 Region 标签，以及指向相关 Logs Insights 查询的链接。事件指挥官记录确切的时间范围、查询、部署 ID 和更改事件。确认恢复后，团队会检查警报是否恢复正常，以及缓解期间遥测是否持续采集。后续行动是改进缺失的信号或控制措施，而不是在没有负责人的情况下增加仪表板面板。

| 证据来源 | 最适合回答的问题 | 单独使用时无法确定的内容 |
|---|---|---|
| CloudWatch 指标和警报 | 测量信号何时越过其条件？ | 服务发生变化的原因 |
| CloudWatch Logs Insights | 哪些已记录事件符合事件模式？ | 是否存在未采集的事件 |
| AWS CloudTrail | 哪个身份在何时调用了 AWS API？ | 该调用是否造成用户影响 |
| AWS Config | 资源配置是否符合规则或记录的状态？ | 应用程序请求经历了什么 |
| AWS X-Ray 跟踪 | 哪个已检测服务段导致了延迟或错误？ | 未被跟踪的请求行为 |

:::predict 发布 8.4 版后，预订服务的 5xx 响应翻倍，而 CPU 保持平稳；Logs Insights 在一个账户中没有返回匹配记录。下一步应检查什么证据？
首先验证该账户的查询时间范围、账户和区域、日志组、字段名称、摄取状态及权限。然后将发布时间戳与请求错误和依赖项遥测相关联。CPU 平稳并不能排除应用程序或下游故障。
:::

```oca-lab
{
  "id": "awsdop-024-branch",
  "type": "branch",
  "title": "遥测分诊",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "发布后 5xx 告警上升。CPU 稳定，但一个账户的查询没有返回记录。首先应检查什么？",
      "choices": [
        {
          "label": "因为 CPU 稳定，所以宣布服务健康。",
          "verdict": "avoid",
          "outcome": "面向客户的错误原因仍未解释。",
          "explain": "CPU 使用正常不能排除依赖项故障或日志采集缺失。"
        },
        {
          "label": "验证账户、区域、日志组、查询窗口、摄取状态、架构和访问权限，然后与发布和依赖信号进行关联。",
          "verdict": "best",
          "outcome": "响应人员可以区分记录缺失和查询结果为空。",
          "explain": "在将日志事件缺失视为健康证据之前，先验证查询和摄取路径。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "查询现在返回记录，确认错误在发布 8.4 版后开始。哪些证据应指导升级处理？",
      "choices": [
        {
          "label": "在指出原因前，将错误记录与依赖项和发布证据进行关联。",
          "verdict": "best",
          "outcome": "依据相互印证的证据进行升级处理。",
          "explain": "将错误时间戳和请求标识与依赖项指标匹配，可以缩小故障路径范围。"
        },
        {
          "label": "仅凭发布时间就呼叫存储团队。",
          "verdict": "avoid",
          "outcome": "仅凭时间先后无法确定根本原因。",
          "explain": "时间上同时发生的变化并不能证明存储故障。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- **将 CPU 图表正常视为健康的证明。** 检查服务级错误、延迟、依赖项和日志。
- **认为查询为空就表示没有发生故障。** 验证日志组、时间范围、架构、摄取情况和权限。
- **将 CloudTrail 当作应用程序日志。** 使用它记录 AWS API 活动，并将其与应用程序证据关联。
- **将警报视为根本原因。** 警报用于识别状况；应使用关联证据解释原因。
- **比较不可比的时段或 Region。** 解读差异之前，考虑流量、发布版本和采样情况。
- **在未验证访问权限的情况下构建中央仪表板。** 确认监控账户已关联，并获准查看源遥测数据。
:::

:::exam-lens 考试重点
- 将 CloudWatch 指标和警报与运营阈值或变化的基线相匹配。
- 使用 Logs Insights 或分析服务分析事件级证据。
- 区分 CloudTrail API 审计、AWS Config 合规性评估和应用程序日志。
- 关联账户、Region、资源和部署证据，以定位运营问题。
:::

## 总结

- 指标显示测量趋势，日志显示事件详情，审计服务回答身份和配置相关问题。
- 警报状态用于识别状况，而非根本原因。
- Logs Insights 查询依赖正确的日志组、时间范围、权限和字段架构。
- CloudTrail 和 Config 提供互补且用途不同的证据。
- 配置好源身份和访问权限后，跨账户视图有助于关联遥测数据。
- 保存所用的查询和时间线，以便其他响应人员重现分析。
