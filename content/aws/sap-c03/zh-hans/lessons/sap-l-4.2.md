---
id: sap-l-4.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.2
lang: zh-hans
title: 设计灾难恢复架构：RTO、RPO 与四种 DR 策略
summary: RTO 界定停机，RPO 界定数据丢失。 更便宜策略以更长恢复换更低运行成本。 Pilot light、warm standby 和 active active 组成成本光谱。 滞后测量设定诚实 RPO。 未测 DR 是假定 DR，等于没有 DR。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
一家支付平台只在一个 Region 运营。监管发现后管理层设定恢复目标：关键支付服务四小时内恢复、数据丢失至多十五分钟，报表系统可容忍一天。当前备份计划恢复数据库要九小时且从未测试。您需要逐工作负载匹配恢复时间和恢复点目标的 DR 策略，成本只在目标要求处上升。
:::

## 核心知识

### 恢复目标驱动策略选择

恢复时间目标（RTO）是灾难后恢复服务可接受的最大时间。恢复点目标（RPO）是自灾难时刻回溯衡量的最大可接受数据丢失。两数字缩小则策略成本上升。备份和恢复以最小运行基础设施保留数据副本，以备份频率和恢复时长定长 RTO 和 RPO。Pilot light 在恢复 Region 保持最小核心环境就绪，如缩尺数据库和网络，业务系统便可快速扩容。Warm standby 运行缩尺但功能完整的环境副本，以稳态成本缩短恢复时间。多站点活跃活跃在多 Region 并发服务生产，以最高成本和数据一致复杂性达最小 RTO 和 RPO。

四策略是逐工作负载应用的光谱，而非单一全域选择。四小时 RTO 十五分钟 RPO 的支付授权层可能适配带频繁复制的 warm standby。一天容忍报表适配备份和恢复。考试期待考生读题干 RTO 和 RPO 值，并选满足它们的的最便宜策略，抵抗处处 active active 的默认答案。基础设施即代码使 pilot light 和 warm standby 环境可部署可测试，缩小恢复时间而无需永久复制生产成本。

当所有者挑战恢复目标而非接受初始请求时，策略选择更锐利。无人定价的四小时 RTO 可悄然为业务影响容忍一天的系统要求 warm standby 支出，而随手接受的十五分钟 RPO 可为业务乐于以备份经济换的丢失窗口数据强制持续复制。因此架构研讨以其策略成本曲线呈现每目标，所有者签署资助的组合。数据引力复杂化最便宜路径，因为远方 Region warm standby 仍需应用层、机密、证书和集成端点部署于此，这些依赖常实际把 pilot light 设计推向 warm standby。测试节奏须匹配变更率，因为周部署环境中年演练待机只是历史工件。监管机构和客户沟通义务也进入恢复目标，因为技术恢复但状态沟通滞后的服务造第二事故。专业 DR 设计记录目标、资助策略、实测滞后和逐工作负载演练结果，使管理层把恢复当带证据的已购能力评审，而非带意图的图示。

### 每策略背后的数据复制选择

DR 策略背后的数据搬运必须匹配 RPO。带时间点恢复的 RDS 和 Aurora 自动备份支持以备份和事务日志保留定 RPO 的恢复策略。跨 Region 只读副本和 Aurora 全球数据库持续复制、滞后可测，按滞后支持分钟或秒级 RPO 的 pilot light 和 warm standby。S3 跨 Region 复制和备份保管库副本支持对象和文件恢复。DynamoDB 全球表跨 Region 复制条目变更，支撑逐条目一致性接受的多站点模式。负载下实测滞后而非厂商形容词设定诚实 RPO 数。

应用层就绪完成策略。无 Route 53 故障转移后可部署应用架构的 warm standby 数据库是半截设计。基础设施即代码模板、AMI、容器镜像和配置必须在恢复 Region 以与生产相同变更控制存在，并经 DR 演练实际故障转移测试。配健康检查和短 TTL 的 DNS 故障转移导向用户，数据层提升步骤是带计时门的自动手册。场景监管发现只有计时演练在四小时、十五分钟数据丢失内证明恢复才答。

### 成本、复杂性和测试纪律

DR 成本由运行复制容量和持续复制数据主导。Pilot light 最小运行成本，接受恢复期扩容时间。Warm standby 持续付缩尺运行容量。多站点活跃活跃付近双倍生产成本加跨 Region 转移和一致性工程。备份和恢复付副本存储和恢复期取回时间。设计并列写每工作负载月 DR 成本与其 RTO 和 RPO，使管理层知晓资助目标而非在账单发现。

测试是策略组件而非可选附加。演习日和计划 DR 演练对 pilot light 环境故障转移，把备份恢复到隔离账户，测量达成 RTO 和 RPO，把缺口记为工程工单。未测 warm standby 随生产变更衰减，因为 AMI、模式和 DNS 漂移离开恢复副本。经 Systems Manager 手册自动化和流水线触发部署，保持恢复环境最新。考试反复奖励含已测恢复、已测目标和逐工作负载策略选择的答案，胜于整体设计。

## 实践运作方式

从目标逐工作负载指派策略，按每 RPO 匹配复制，并以演练证明恢复。命令块启动基于恢复层 AWS Backup 按需恢复点形态。

```bash
aws backup list-recovery-points-by-backup-vault --backup-vault-name payments-vault --region us-west-2
aws backup describe-recovery-point --recovery-point-arn arn:aws:backup:us-west-2:111122223333:recovery-point/0123456789abcdef0 --region us-west-2
```

步骤 1：与业务所有者记录逐工作负载 RTO 和 RPO。报表接受备份和恢复。支付服务要求 warm standby。多 Region 服务静态内容层经 CDN 和复制对象已达标。

步骤 2：向恢复 Region 持续复制支付数据，实测滞后告警与十五分钟 RPO 挂钩。从与生产相同基础设施模板部署 pilot 和待机应用容量。

步骤 3：发布 Route 53 健康检查加短 TTL 的支付端点 DNS 故障转移，并把待机提升步骤自动为带计时门和回滚标准的手册。

步骤 4：在维护窗口跑计时故障转移演练，测达成 RTO 和 RPO 对目标，修缺口，季度重复使漂移不能悄然让设计失效。

### 对比

| 策略 | 典型 RTO 和 RPO 形态 | 运行成本 |
| --- | --- | --- |
| 备份和恢复 | 数小时到一天，RPO 按备份频率 | 仅存储副本 |
| Pilot light | 数十分钟到数小时扩容 | 最小核心环境 |
| Warm standby | 数分钟到数十分钟 | 缩尺功能环境 |
| 多站点活跃活跃 | 近零停机，秒级数据丢失风险 | 处处近复制生产 |

:::predict 某支付服务要求 RTO 为 4 小时、RPO 为 15 分钟；最近一次恢复演练耗时 9 小时，而报表层可容忍一天的恢复时间。负责人应为每种工作负载资助哪种策略？
采用满足各工作负载目标的恢复策略。支付层需要比已测试的备份与还原方案更快的恢复路径，因此应评估温备和持续复制，并测量复制延迟是否低于 15 分钟。若报表层的还原时长和备份频率满足一天的目标，则继续使用备份与还原。记录每月成本，并通过限时演练验证支付层恢复路径。不要默认选择主动主动模式，因为它成本更高，也会增加一致性管理工作，而目前没有证据表明这些目标需要这种模式。
:::

:::warning 常见误区
- 不顾所述目标为每工作负载选 active active。
- 以复制营销引 RPO，而非生产负载下实测滞后。
- 保留无可部署应用层或 DNS 故障转移的待机数据库。
- 无计时恢复演练把备份存在当恢复证明。
- 让待机环境漂离生产 AMI、模式和配置。
:::

:::exam-lens 考试重点
- 从每工作负载 RTO 和 RPO 值推导策略。
- 数据复制滞后与 RPO 匹配并持续测量。
- 从与生产相同模板部署恢复环境。
- 以健康检查和短 TTL 把用户故障转移。
- 以计时演练证明目标并闭合发现缺口。
:::

## 总结

- RTO 界定停机，RPO 界定数据丢失。
- 更便宜策略以更长恢复换更低运行成本。
- Pilot light、warm standby 和 active active 组成成本光谱。
- 滞后测量设定诚实 RPO。
- 未测 DR 是假定 DR，等于没有 DR。
