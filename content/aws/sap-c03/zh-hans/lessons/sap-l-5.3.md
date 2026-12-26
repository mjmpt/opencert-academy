---
id: sap-l-5.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.3
lang: zh-hans
title: 设计可观测性和监控方案：指标、日志、链路追踪与 SLO
summary: 症状胜基础设施体征作寻呼。 日志须在产生实例后存续。 链路追踪定位指标只怀疑的依赖。 错误预算把可靠性转为发布调节器。 可观测信号是定价架构，和任何工作负载一样。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is CloudWatch Logs (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch logs
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray (AWS)
  checked: 2026-12-10
  expect:
  - x-ray
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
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
结账服务缓慢失败四十分钟，仪表板却显示服务器全绿。CPU 正常，无人追踪哪下游变慢，应用日志坐在已被替换实例上，首个客户信号是社交媒体帖子。您需要跨指标、日志和链路追踪的可观测设计，带服务水平目标告诉运维用户实际体验什么。
:::

## 核心知识

### 绑定用户体验的指标和告警

Amazon CloudWatch 从 AWS 服务和应用收集指标，以保留层存储，并对阈值突破、异常检测和复合条件告警。负载均衡器请求数、目标响应时间和 5XX 率等服务指标，比主机 CPU 更好描述面向用户行为。应用自定义指标和 CloudWatch Embedded Metric Format 让代码把结账完成和支付延迟百分位等业务信号发出进同一告警系统。告警设计跟用户感受症状：错误率、延迟百分位和约束资源饱和，阈值从服务水平目标推导而非整圆数。

仪表板设计镜像事故中运维的提问。服务仪表板一视图显示请求率、错误率、延迟百分位、下游依赖健康和部署标记。Auto Scaling 活动和数据库连接等基础设施仪表板在症状告警响后支持诊断。复合告警在已知父条件解释时抑制子告警风暴。告警路由经 SNS 和事故工具达归属值班，附手册链接，因为无负责人和手册告警是无人通知。

### 日志在实例后存续并回答问题

发往 CloudWatch Logs 的应用日志在实例替换后存续，跨机队聚合可搜。带关联标识、服务、版本和租户字段的 JSON 结构化日志，使跨服务查询切实可行。日志摄取设计经保留期、从日志事件提取可计数信号的过滤指标，和流式选定事件到分析存储或安全工具的订阅过滤器控制成本。EC2 和本地代理发送、容器 FireLens 和 Lambda 日志交付模式覆盖主要源。高量调试日志采样或级别控制，因为日志成本和摄取滞后是架构结果。

CloudTrail 经记录安全和审计问 API 活动补足应用日志，VPC Flow Logs 记录网络对话。三类日志回答不同事故问题，属于与调查需要匹配的保留层。日志中敏感数据是设计缺陷，须以结构化字段纪律和掩码防住，因为日志广复制长保留。无自定义指标时，基于日志指标过滤可把特定错误字符串转为告警，这是构建正规仪表化期间的务实桥梁。

### 分布式追踪和服务地图

AWS X-Ray 收集链路追踪显示跨服务请求路径，段显示逐跳下游延迟和错误。服务地图可视化依赖和流量量，比主机指标更快识别场景中慢下游。采样规则平衡追踪完整性与成本和开销，头追踪保广可见，支持处尾采样保错误和慢请求。OpenTelemetry 仪表化同喂厂商和 X-Ray，追踪投资不锁一后端。日志中传播追踪标识在调查中跨服务日志、指标和追踪关联慢请求。

追踪检测指标隐藏失败模式，如一慢依赖消耗线程池而总量 CPU 正常，两服务间重试风暴无错误膨胀计数。追踪延迟和错误模式异常检测在阈值跳前浮现退化路径。设计记录逐服务采样率、追踪保留和关联标识约定作平台标准。可观测最终由服务团队拥有的服务水平目标和错误预算治理，仪表板和告警从 SLO 定义生成而非逐事故手工调。

### SLO、错误预算和运维学习

服务水平目标写明用户体验目标，如三十天内百分之九十九点九结账成功或 p95 延迟低于 400 ms。补集是错误预算，允许失败量在可靠性工作与功能速度间权衡。多窗口燃烧率告警检测事故中快速预算消耗和月目标失败前缓慢消耗趋势。仪表板部署标记和变更记录让运维数分钟内分离坏变更事故与基础设施事故。事故后评审把告警缺口转为服务团队拥有仪表化待办。

可观测成本像任何其他工作负载成本设计。指标分辨率和保留、日志摄取量、追踪采样和自定义指标基数，各带随粗心仪表化扩展的收费。基数纪律避免指标中逐用户或逐订单高基数维度，那些字段留日志和追踪。保留层匹配每信号类调查窗口。考试期待可观测答案合并 CloudWatch 指标和告警、中心日志、分布式追踪、基于 SLO 告警和成本意识信号保留为一运维模型，每告警附负责人和手册。

## 实践运作方式

以症状指标、结构化中心日志和 X-Ray 追踪仪表结账，然后按 SLO 燃烧告警。命令块创建延迟告警形态并列服务日志组。

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-p95-latency --namespace AWS/ApplicationELB --metric-name TargetResponseTime --statistic p95 --period 300 --threshold 0.4 --comparison-operator GreaterThanThreshold --evaluation-periods 2 --alarm-actions arn:aws:sns:us-east-1:111122223333:checkout-alerts --region us-east-1
aws logs describe-log-groups --log-group-name-prefix /checkout --region us-east-1
```

步骤 1：逐服务以部署版本维度发请求、错误和延迟指标，仪表板以结账 SLO 为键而非主机利用率。

步骤 2：结构化 JSON 日志带每记录关联标识发往 CloudWatch Logs，按日志类设保留，为前应用错误签名建指标过滤器。

步骤 3：X-Ray 或 OpenTelemetry 追踪仪表服务，配置保留错误和慢追踪的采样，日志中传播追踪标识以跨信号关联。

步骤 4：定义结账 SLO 和错误预算，多窗口燃烧率告警路由归属值班带手册链接，演练慢依赖以证明检测时间。

### 对比

| 信号 | 回答 | 成本注意点 |
| --- | --- | --- |
| CloudWatch 指标和告警 | 用户是否成功、多快 | 自定义指标基数和保留 |
| 中心日志 | 本请求确切发生什么 | 摄取量和保留窗口 |
| 分布式追踪 | 哪跳消耗时间 | 高量路径采样率 |
| CloudTrail 和流日志 | 谁调用什么、流量流向何处 | 数据事件范围和查询量 |
| SLO 燃烧率告警 | 是否危险花错误预算 | 无负责人仪表板蔓延 |

:::predict 结账延迟持续升高了 40 分钟，服务器 CPU 保持正常，而被替换的实例已不再保存相关应用日志。值班团队应使用什么来定位用户可见故障？
从结账错误率和延迟百分位数等症状信号入手，然后检查跟踪数据，找出耗时较长的下游环节。按跟踪标识符或关联标识符搜索集中式结构化日志，并将受影响请求与部署标记进行比较。主机 CPU 正常并不能排除依赖项阻塞、连接池饱和或重试放大。设置与 SLO 关联的消耗速率告警，并让日志保留时间超过实例生命周期，以便继续获取事件证据。在告警中附上服务负责人和运行手册。
:::

```oca-lab
{
  "id": "sap-c03-checkout-observability-triage",
  "type": "branch",
  "title": "通过多个信号追踪结账症状",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "结账延迟升高，但主机 CPU 保持正常。值班人员应首先检查哪些证据，以定位用户可见故障？",
      "choices": [
        {
          "label": "比较结账延迟和错误率信号，然后检查跟踪数据，找出耗时较长的下游环节。",
          "verdict": "best",
          "outcome": "调查从客户症状开始，沿请求路径追踪消耗时间的依赖项。",
          "explain": "主机 CPU 正常并不能排除依赖项缓慢或连接池饱和。与 SLO 关联的延迟和错误信号可以确认影响，跟踪数据则能找出耗时环节。",
          "next": "second"
        },
        {
          "label": "等 CPU 超过阈值后再打开应用遥测数据。",
          "verdict": "avoid",
          "outcome": "值班人员可能会漏掉未造成主机 CPU 饱和但影响用户的故障。",
          "explain": "基础设施利用率只能提供诊断背景，不能替代面向用户的延迟和错误信号。趁症状仍在时追踪受影响的请求路径。"
        }
      ]
    },
    "second": {
      "prompt": "受影响的实例已被替换，本地日志也已丢失。团队应如何调查超过延迟目标的请求？",
      "choices": [
        {
          "label": "重启其余实例，并依靠新采集的本地日志样本。",
          "verdict": "avoid",
          "outcome": "原始事件证据仍然无法获取，重启还可能抹去更多诊断线索。",
          "explain": "本地日志无法可靠地跨实例替换保留。应保留带关联标识符的集中式结构化日志，以便团队查找缓慢跟踪对应的记录。"
        },
        {
          "label": "按跟踪标识符或关联标识符查询集中式结构化日志，并将受影响请求与部署标记进行比较。",
          "verdict": "best",
          "outcome": "团队可以将保留的请求详情与缓慢的依赖项和近期变更关联起来。",
          "explain": "集中式日志保留可让证据在实例生命周期结束后仍然可用。关联标识符可将日志与跟踪数据连接起来，部署标记则有助于区分变更导致的事件和依赖项问题。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 主机 CPU 告警，而面向用户错误和延迟信号未测。
- 应用日志留在 Auto Scaling 事故中替换实例上。
- 逐用户或逐订单高基数自定义指标，无洞见爆成本。
- 每路径全采样追踪，不顾量和预算。
- 建告警无负责人、手册或服务团队路由。
:::

:::exam-lens 考试重点
- SLO 推导用户症状指标告警。
- 中心发结构化日志，关联标识和保留层。
- 跨服务追踪请求找慢跳。
- 每告警路由负责人，附手册链接。
- 为成本和洞见设计信号保留和基数。
:::

## 总结

- 症状胜基础设施体征作寻呼。
- 日志须在产生实例后存续。
- 链路追踪定位指标只怀疑的依赖。
- 错误预算把可靠性转为发布调节器。
- 可观测信号是定价架构，和任何工作负载一样。
