---
id: dva3-l-4.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.2
lang: zh-hans
title: 为可观测性插桩代码：结构化日志、自定义指标、追踪和告警
summary: 为应用程序代码添加可观测性：JSON 日志记录、使用 PutMetricData 和 Embedded Metric Format 发布 CloudWatch 自定义指标、指标筛选器、X-Ray 批注和子分段，以及针对用户关心指标的告警。
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs (CloudWatch Embedded Metric Format)
  checked: 2026-12-13
  expect:
  - embedded metric format
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (CloudWatch)
  checked: 2026-12-13
  expect:
  - putmetricdata
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
  title: Amazon CloudWatch concepts
  checked: 2026-12-13
  expect:
  - namespace
  - dimension
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: 2026-12-13
  expect:
  - metric filter
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-api-segmentdocuments.html
  title: AWS X-Ray segment documents
  checked: 2026-12-13
  expect:
  - annotations
  - metadata
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-logging.html
  title: Log and monitor Python Lambda functions
  checked: 2026-12-13
  expect:
  - json
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms
  checked: 2026-12-13
  expect:
  - alarm
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Monitor workload health
  - liveness and readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-migration.html
  title: Migrating from X-Ray instrumentation to OpenTelemetry instrumentation
  checked: 2026-12-13
  expect:
  - maintenance mode
  - OpenTelemetry
- url: https://docs.aws.amazon.com/wellarchitected/latest/container-build-lens/operate.html
  title: Operate container workloads (AWS Well-Architected)
  checked: 2026-12-13
  expect:
  - liveness probes
  - readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
  title: X-Ray SDK and Daemon Support timeline
  checked: 2026-12-13
  expect:
  - Maintenance mode
  - February 25th, 2026
---

:::brief 非结构化文本日志拖慢故障排查查询
在上个月的结账故障复盘中，团队发现虽然能看到 Lambda 错误，却无法掌握业务影响：没人知道有多少笔订单失败、哪个支付提供商变慢，或者金牌客户是否受到影响。改进事项要求：“为结账服务添加插桩。按提供商发送下单成功和下单失败指标，记录包含请求 ID 的 JSON 日志，为提供商和客户等级添加追踪批注，并对失败率配置告警。”本课将展示如何编写这些代码，以及应该使用哪些 AWS 功能。
:::

## 插桩结构化日志、自定义指标、追踪与告警

### 日志、指标和追踪

- **日志（Logs）**记录包含详细信息的事件：单个请求发生了什么。
- **指标（Metrics）**是随时间变化的数值：有多少、有多快、有多满。指标存储成本低，且能快速触发告警。
- **追踪（Traces）**展示单个请求跨服务的路径与耗时。

良好的插桩会通过共享标识符（请求 ID、追踪 ID、订单 ID）同时输出这三者，使您能够从一条告警直接跳转到背后的日志和追踪。

### 结构化日志记录

将每条日志写为一个包含一致键名的 JSON 对象：`level`、`message`、`request_id`、`order_id`、`provider`、`duration_ms`。Lambda 支持 **JSON 日志格式**设置，可将运行时自身的日志行转为 JSON，并允许您在不修改代码的情况下调整应用程序和系统的**日志级别**。诸如 Powertools for AWS Lambda（支持 Python、TypeScript、Java、.NET）之类的库会自动为每行日志添加请求 ID 和冷启动标志。切勿记录密钥或完整的个人数据。

### CloudWatch 指标概念

指标存在于**命名空间（namespace）**（例如 `Checkout`）中，具有名称（`OrdersFailed`）和最多 30 个**维度（dimensions）**（如 `Provider=partner-a` 的键值对）。每个唯一的维度组合都是一个独立的指标，因此不要将高基数值（订单 ID、用户 ID）放入维度中。指标具有**分辨率（resolution）**：标准分辨率（1 分钟）或高分辨率（低至 1 秒）。**统计数据（Statistics）**（Sum、Average、Minimum、Maximum、SampleCount 以及 p99 等百分位数）用于汇总一个周期内的数据点。

### 发布自定义指标的三种方式

| 方法 | 方式 | 适用场景 | 注意事项 |
|---|---|---|---|
| `PutMetricData` API | 代码中调用 SDK | 长时间运行应用的简单计数器 | 每次发布会增加延迟和一次 API 调用；建议批量发送数值 |
| Embedded Metric Format (EMF) | 带有 `_aws` 元数据块的 JSON 日志行 | Lambda 和容器：从日志异步提取指标 | 必须严格遵循 EMF 模式 |
| 指标筛选器（Metric filter） | 在日志组上匹配日志行的模式 | 现有日志，无需改代码 | 仅从日志中计数或提取值；仅对新事件生效 |

对于 Lambda，EMF 通常是最佳方案：函数只需写入一行日志，CloudWatch 就会创建指标，请求路径上没有任何同步 API 调用。

### X-Ray 插桩

开启主动追踪后，Lambda 会创建函数分段。在代码中您可以添加：

- **子分段（Subsegments）**：环绕重要调用（X-Ray SDK 会自动修补 AWS SDK 和 HTTP 客户端，您也可以手动开启子分段）。
- **批注（Annotations）**：建立索引的键值对（字符串、数字、布尔值），用于筛选追踪，例如 `provider` 和 `customer_tier`。X-Ray 为每条追踪最多索引 50 个批注。
- **元数据（Metadata）**：任意额外对象，不建立索引，用于记录调试详情。

AWS Distro for OpenTelemetry (ADOT) 是另一种插桩方式，可将追踪发送到 X-Ray 并将指标发送到 CloudWatch。

### 告警

CloudWatch **告警（alarm）**监控单个指标或**指标数学（metric math）**表达式（例如失败数除以总数），并在 `OK`、`ALARM` 和 `INSUFFICIENT_DATA` 状态之间切换。配置项包括：周期、评估周期数、触发告警的数据点数（N 中之 M）、阈值以及缺失数据的处理方式。告警操作可以发送 SNS 通知、触发 Auto Scaling 或 EC2 操作，或者创建 OpsItem 或故障事件。**复合告警（Composite alarms）**通过 AND 和 OR 组合多个告警以减少噪音。应对用户能感知的症状（失败率、延迟百分位数）设置告警，而不仅仅是针对 CPU。

### 运行状况检查和当前跟踪方向

进程正在运行和应用程序已准备好接收请求是不同的信号。在 Amazon EKS 中，liveness 探针可以发现需要重启的卡住进程。readiness 探针用于控制 Pod 在启动或等待依赖项期间是否接收流量。startup 探针会为启动较慢的容器提供初始化时间，然后再应用 liveness 检查。在 ECS 中，容器运行状况检查和负载均衡器运行状况检查有助于判断任务是否能够处理请求。请配置检查来验证重要的应用行为，并避免依赖项短暂中断时将所有实例都标记为不健康的依赖检查。

AWS 宣布 X-Ray SDK 和守护程序于 2026 年 2 月 25 日进入维护模式，后续发布仅限安全修复。AWS 建议新旧应用程序采用 OpenTelemetry 进行检测。AWS Distro for OpenTelemetry 可以将跟踪导出到 X-Ray。维护旧代码时，请了解其 SDK 和守护程序如何收集跟踪上下文。对于新的检测或计划升级，请采用当前 OpenTelemetry 指南，并确认工作负载使用的收集器和端点。

## 输出带 request ID 的 JSON 日志与 CloudWatch EMF 指标

团队用 Python 为结账处理程序添加插桩：

```python
import json, time
from aws_xray_sdk.core import xray_recorder, patch_all

patch_all()  # traces boto3 and requests calls as subsegments

def emit_order_metric(provider, ok, duration_ms):
    print(json.dumps({
        "_aws": {
            "Timestamp": int(time.time() * 1000),
            "CloudWatchMetrics": [{
                "Namespace": "Checkout",
                "Dimensions": [["Provider"]],
                "Metrics": [
                    {"Name": "OrdersPlaced", "Unit": "Count"},
                    {"Name": "OrdersFailed", "Unit": "Count"},
                    {"Name": "PaymentLatency", "Unit": "Milliseconds"}
                ]
            }]
        },
        "Provider": provider,
        "OrdersPlaced": 1 if ok else 0,
        "OrdersFailed": 0 if ok else 1,
        "PaymentLatency": duration_ms
    }))

def handler(event, context):
    order = json.loads(event["body"])
    provider = choose_provider(order)
    xray_recorder.put_annotation("provider", provider)
    xray_recorder.put_annotation("customer_tier", order.get("tier", "standard"))
    start = time.time()
    ok = charge(order, provider)
    duration = int((time.time() - start) * 1000)
    emit_order_metric(provider, ok, duration)
    print(json.dumps({"level": "INFO", "message": "order processed",
                      "request_id": context.aws_request_id,
                      "order_id": order["id"], "provider": provider, "ok": ok}))
    return {"statusCode": 200 if ok else 502, "body": json.dumps({"ok": ok})}
```

`choose_provider` 和 `charge` 是应用自身的函数。请注意，`Provider` 是一个维度（取值较少），而 `order_id` 只出现在日志行中。

使用指标数学配置失败率告警：

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-failure-rate \
  --evaluation-periods 3 --datapoints-to-alarm 2 --threshold 5 \
  --comparison-operator GreaterThanThreshold --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:oncall \
  --metrics '[
    {"Id":"f","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersFailed"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"p","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersPlaced"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"rate","Expression":"100*f/(f+p)","Label":"Failure %","ReturnData":true}
  ]'
```

对于无法修改代码的遗留应用，可以使用指标筛选器统计其日志组中的 `"level":"ERROR"` 日志行，并设置告警监控该计数。随后将该告警关联到 CodeDeploy 部署组，这样一旦发布导致失败率上升就会自动回滚。

:::predict 为何在日志中输出 CloudWatch EMF JSON，而非在每个请求中同步调用 PutMetricData？
EMF 可从结构化日志异步提取自定义指标，避免给请求路径增加延迟或限流风险。
:::

:::warning 避免在应用输出中记录密钥、令牌或原始 PII
- **高基数维度。** 每个用户 ID 都会变成一个独立指标，导致账单激增。请将 ID 放在日志和追踪批注中，而不要放入维度。
- **在 Lambda 中对每个请求调用 `PutMetricData`。** 这会增加延迟和 API 调用次数。请改用 EMF。
- **混淆批注与元数据。** 只有批注会为筛选表达式建立索引。请将可搜索的键放在批注中。
- **只针对基础设施指标设置告警。** 用户直接感受到的是错误和延迟。请对错误率和百分位数设置告警。
- **由单个数据点触发的噪音告警。** 请使用 N 中之 M 个数据点以及复合告警。
- **记录密钥或完整卡号。** 在写入前进行脱敏，并启用日志数据保护功能。
:::

:::exam-lens 优先使用结构化日志和 EMF 而非同步 PutMetricData 循环
- 在 `PutMetricData`、Embedded Metric Format 和指标筛选器之间做出选择。
- 了解命名空间、维度、分辨率和统计数据，并避免使用高基数维度。
- 添加 X-Ray 批注、元数据和子分段，并明确哪些内容支持搜索。
- 编写包含请求 ID 的结构化 JSON 日志并设置日志级别。
- 配置包含指标数学、触发告警的数据点数、缺失数据处理以及操作的告警。

核心要点：

- 使用通过共享 ID 关联起来的日志、指标和追踪进行插桩。
- 包含请求 ID 的 JSON 日志使查询和关联分析变得轻松。
- EMF 无需调用 API 即可将日志行转换为自定义指标；指标筛选器适用于现有日志。
- X-Ray 批注会建立索引以供搜索；元数据用于保存额外详情。
- 配合合理评估设置的面向用户指标告警能够及时发现问题并可触发部署回滚。
:::
