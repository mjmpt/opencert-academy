---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: zh-hans
title: "成本优化的数据库：容量模式、无服务器选项与定价承诺"
summary: "比较按需容量、无服务器暂停、缓存和定价承诺前，先测量数据库利用率和应用延迟。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三个数据库都在付费，但只有一个持续繁忙
一家软件公司运行生产用 RDS PostgreSQL 数据库、DynamoDB session 表和开发用 Aurora 集群。生产数据库月平均 CPU 看起来很低，但财务报表会在月末造成峰值。Session 表在工作日有高峰，之后长时间空闲。开发人员每天只使用 Aurora 几小时。工单要求在不增加客户超时、也不影响月结的前提下降低成本。
:::

## 比较各工作负载的成本驱动因素

检查计算、请求、存储、I/O、数据移动和保留备份。将额外副本或缓存的预期成本计入，再判断主库缩小是否真正节省。对有代表性的活跃负载，为报表和故障转移保留容量预算。例如，数据库平均 CPU 为 20%，但在关键报告时段接近饱和，或真正瓶颈是内存压力，仍可能说明规格合适。用 CloudWatch Database Insights 和应用指标识别峰值期间的工作。扩大主库前，先比较索引查询或迁移报表的效果。

| 工作负载行为 | 候选方案 | 比较内容 |
|---|---|---|
| 资源用量可预测且持续的事务工作负载 | 调整规格的预置 RDS 或 Aurora，以及符合条件的定价选项 | CPU、等待、存储 I/O 和报告峰值后的利用率 |
| DynamoDB 表的读写用量不确定或间歇性出现 | 按需容量 | 实际请求组合成本、历史峰值和实测限流 |
| DynamoDB 基线可预测但每天有峰值 | 预置容量配合 Auto Scaling 或适当计划 | 预置单位、已用单位和峰值前几分钟的容量 |
| 开发集群每次空闲数小时 | 受支持的 Aurora Serverless v2 暂停和恢复 | 实际容量、空闲时长和重新连接延迟 |
| 忙碌主库上的重复且容忍少量过期的读取 | 实测缓存试点 | 缓存额外支出、延迟、命中率和冷启动影响 |

如果月结报告及其截止点可容忍异步更新，部分报表可以对副本运行。其他报表可以迁往单独分析路径，例如数仓或整理后的 S3 导出。在月结演练中，同时验证报告总额和应用响应时间。只读实例会增加计算及其他费用，因此要与原方案比较合计开支。对 Aurora 集群，应将相同工作负载下的 Aurora Standard I/O 费用，与 Aurora I/O-Optimized 的实例和存储总成本比较。

## 根据请求历史规划会话容量

DynamoDB 按读写请求单位对按需容量计费。应根据实际表类、项目大小和区域范围检查当前资格和价格。如果 session 项目变大或索引增加写入，即使事件速率相同，应用消耗的请求单位也会不同。预置模式按配置的吞吐容量收费。Auto Scaling 可以跟随目标利用率，但无法即时预知每个工作日整点开始的突发。用流量历史设计所需容量窗口，并与实测限流和延迟比较。按需模式会随流量调整，但仍存在扩展行为和服务限制。

对可过期的 session 启用 DynamoDB Time To Live（TTL）。将过期时间存为包含 Unix epoch 秒数的 DynamoDB Number。到期与物理删除是两个事件。TTL 删除可能在几天内发生，因此应用读取时必须自行执行过期检查。清理完成前仍要估算保留存储。如果表复制到其他 Region，应检查所选 global table 模式对 TTL 的支持和复制删除费用。

## 检查开发集群的自动暂停配置

AWS 文档说明了符合引擎配置要求的 [Aurora 自动扩展到零 ACU](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html)。当工作负载可接受恢复时间时，可在符合资格的集群上将最小容量设为零。最小容量 0.5 ACU 会保留非零底限。部分连接或配置会阻止自动暂停，包括关联的 RDS Proxy 持续保持开放连接。应检查实际集群设置和观察到的活动，而不是假定开发用途就会暂停计算。

[AWS CLI describe-db-clusters 参考](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) 说明这些值位于 `ServerlessV2ScalingConfiguration` 下。下面的只读命令假设训练集群已经存在。请将示例集群名称和 Region 换成 sandbox 中的值。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

若支持的最小值为零，且已配置空闲间隔，应测试实例实际何时暂停。检查 Database Insights 和集群容量指标，并记录从首次连接到恢复后成功查询所花时间。将存储、备份和其他持续费用纳入比较。如果探测程序每分钟重新连接一次，可能改变原本空闲的开发数据库行为。确定节省了多少闲置计算前，应使用与生产等效的连接模式进行测试。

## 工作负载稳定后再审查承诺

Reserved DB Instances 会根据条款为匹配的符合条件 RDS 用量提供账单折扣。AWS 还针对列出的数据库服务和当前实例代际的合格用量提供 Database Savings Plans。应将计划费率覆盖和符合条件的用量与组织计划中的变更进行比较。承诺不会消除数据库账单的其他部分。验证当前用量资格，不要把对象存储、snapshot 或传输费用纳入承诺基线。将预测和假设与批准记录一并保存。

试点后审查月结查询响应、最终用户延迟、DynamoDB 用量和开发容量。对可比负载和保留周期比较成本。某个项目成本下降，但如果处理被转移到其他服务，总费用仍可能上升。标记节省前，应加上缓存、数据传输、分析扫描和保留 snapshot 的费用。确认计划仍能从保留的备份中恢复。

:::exam-lens 识别未充分利用的资源以降低费用
根据实测请求需求选择 DynamoDB 容量模式。在工作负载和集群支持时使用 Aurora Serverless v2 扩展和暂停。让缓存和只读副本匹配实际查询模式。验证所需容量后，才考虑价格承诺。
:::

## 将维护窗口和恢复演练费用纳入评估

比较下月数据库费用前，按工作负载标记训练集群，并记录重放、snapshot 恢复、模式迁移或副本测试等计费周期。验证期间的读取量可能远高于普通夜间。预测月成本时，应将此活动与正常流量合并。另保留一份基于预期用户增长的预测。

针对开发集群，测量空闲时段后从第一次连接尝试到成功查询的时间，并设置独立的应用响应时间验收条件。暂停可以减少计算消耗，但重试可能延迟第一个请求。如果开发工作流能够容忍此延迟，可在该环境保留配置，并定期确认空闲时段仍然存在。
