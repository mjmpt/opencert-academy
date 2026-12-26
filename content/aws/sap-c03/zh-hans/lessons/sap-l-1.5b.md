---
id: sap-l-1.5b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: zh-hans
title: 数据架构模式：复制、分区与数据存储恢复
summary: Multi AZ 保护可用区，副本扩展读取。 异步复制总带有数据丢失窗口。 键设计决定分布式存储是否均匀扩缩。 备份应对逻辑错误，复制则忠实复制它们。 恢复目标只有在恢复经过计时后才真实。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.html
  title: 'Amazon DynamoDB: How it works (AWS)'
  checked: 2026-12-10
  expect:
  - amazon dynamodb
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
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
一个成长中的服务把订单存在关系数据库中。月末报表拖慢结账，营销轰炸饱和主库，灾难恢复测试表明备份存在却无人计时过完整恢复到干净账户。管理层想要读扩展、抗区故障保护，以及有明确数据丢失和停机界限的、经过测试的恢复故事。您需要带确切保证的复制和恢复模式。
:::

## 核心知识

### 可用性复制不是读扩展

Multi AZ 部署在另一可用区保持同步待机副本，自动故障转移到它，在主库接受写入的同时保护 Region 内可用性。数据同步复制程度足以使待机以极小丢失接管，代价是一些写入延迟。只读副本是优化读取的异步复制副本。它扩展读取吞吐并卸载报表，但滞后意味读取可能陈旧，同 Region 副本除非经应用变更有意提升，否则不提供相同的自动故障转移语义。跨 Region 只读副本把同一异步模式跨 Region 扩展，用于灾难恢复和区域读取，滞后须实测。

混淆三者机制会产生错误考试答案和错误生产事故。Region 内零数据丢失容忍的停机容忍指向 Multi AZ。报表要读取吞吐指向副本。另一 Region 恢复指向跨 Region 复制或备份加恢复流程，各有停机和数据丢失含义。Aurora 跨区复制存储，并可添加 Aurora 副本和跨 Region 复制的全球数据库，各有自身滞后和故障转移行为。DynamoDB 全球表在 Region 间异步复制条目变更，支撑多 Region 活跃设计。设计按机制写明什么故障、丢失什么、流量如何移动。

### 数据存储内部的分区与扩缩

DynamoDB 按主键哈希把条目分布到分区。分布良好的键摊开负载，基于时间戳或少量值的键把流量集中到少数分区，造成节流暴露的热点。复合键和排序行为决定哪些查询是高效的单条目或范围操作，哪些迫使扫描。二级索引在写入成本下支持替代查询模式。当单个表形态无法干净服务冲突模式时，按查询模式分表往往是专业答案，该模式有时称作单表设计的反向。要点是键设计即查询设计。

关系扩展走不同道路。垂直扩缩和存储优化服务许多工作负载，只读副本扩展读取，按租户分区或分片服务极端情形，代价是跨分片连接。Aurora 存储分离使计算扩缩大体独立于存储增长。ElastiCache 集群模式把键分片到节点，内存和吞吐随节点数扩展。每种情形，设计都必须写明分布单位、请求到该单位的路由，以及一单位热点或故障时的行为。宣称无限规模却没有分布单位，经不起专业审查。

### 作为恢复设计的备份、恢复和保留

备份保护逻辑丢失，例如误删和损坏，复制会忠实复制它们。AWS Backup 等托管备份服务把计划跨服务和账户集中，带保管库、保留规则和到另一保管库或 Region 的复制动作。RDS、Aurora 和 DynamoDB 的时间点恢复选项允许恢复到服务保留窗口内、损害事件之前的时刻。S3 版本管理保留旧对象版本，Object Lock 支持不可变要求，生命周期规则按策略把老数据移到更便宜的类或到期删除。

恢复设计由恢复点目标（以时间衡量的最大数据丢失）和恢复时间目标（最大恢复停机）量化。备份计划设定恢复点下限。复制可高成本并以更高复杂性缩小两个数字。恢复到带自有相关方和计时的隔离账户的程序，经测试，把数字从断言转为测量。数据驻留和删除要求也塑造副本：跨 Region 备份可能违反驻留规则，保留须满足法定保留，同时仍到期删除策略要求删除的数据。考试期待考生把每种保护机制与它实际覆盖的故障配对。

## 实践运作方式

把订单数据库配置为 Multi AZ 可用性，添加报表副本，并启动经测试的备份例程。命令块把 RDS 实例切到 Multi AZ，并为报表创建只读副本。

```bash
aws rds modify-db-instance --db-instance-identifier orders-primary --multi-az true --region us-east-1
aws rds create-db-instance-read-replica --db-instance-identifier orders-reporting --source-db-instance-identifier orders-primary --region us-east-1
```

步骤 1：为主库启用 Multi AZ 以防区故障，并在受控故障转移测试中确认应用连接处理经受端点 DNS 变更。

步骤 2：为月末报表创建只读副本，把报表任务指向它。在营销轰炸期间测量副本滞后，并以此测量设定报表新鲜度预期。

步骤 3：把 RDS 自动备份和 DynamoDB 时间点恢复置于保管库账户的 AWS Backup 计划下，复制规则尊重数据驻留。记录每数据类的保留期。

步骤 4：演练恢复。把数据库和 DynamoDB 表恢复到隔离账户，恢复到模拟删除之前的时间点，计时操作，按管理层设定目标记录达成的恢复点和恢复时间。

### 对比

| 机制 | 覆盖 | 不覆盖 |
| --- | --- | --- |
| Multi AZ 部署 | 丢失一个可用区 | 复制到待机的误删数据 |
| 只读副本 | 读取吞吐和报表卸载 | 读写一致流的强一致性 |
| 跨 Region 副本或全球表 | 持续复制下丢失 Region | 零数据丢失，因为复制是异步的 |
| 时间点恢复 | 选定时刻之前的逻辑损坏 | 即时恢复，恢复需要时间完成 |
| S3 版本管理和 Object Lock | 对象覆写和篡改抵抗 | 应用层本身的可用性 |

:::predict 营销流量激增期间，报表副本出现 14 分钟延迟，而管理层想知道昨晚的备份能否证明已做好恢复准备。分别用什么证据回答这两个问题？
延迟测量反映报表工作负载的数据新鲜度，因此团队应确认报表能否容忍这段延迟；如果不能，就调整读取路径或容量。这不能证明恢复准备就绪。应在隔离账户中进行计时恢复，并对照恢复点目标和恢复时间目标进行测量，以此提供证据。复制可能会同步意外删除，因此备份恢复测试必须包含模拟错误发生前的时间点。记录观测到的延迟、恢复耗时、恢复出的时间戳，以及重新连接所需的应用程序更改。这些测量能揭示仅凭备份作业状态无法显示的限制。
:::

:::warning 常见误区
- 称只读副本为写入高可用方案，而主库仍单独接受所有写入。
- Region 突发故障时期待异步跨 Region 副本零数据丢失。
- 按时间戳设计 DynamoDB 键，把所有写入集中到热点分区。
- 备份只留在与生产数据相同的账户和 Region，无隔离恢复测试。
- 复制逻辑删除的数据，又惊讶于复制不防错误。
:::

:::exam-lens 考试重点
- 区分 Multi AZ 可用性、扩展吞吐的只读副本、灾难恢复的跨 Region 副本。
- 为每个异步机制说明数据丢失和滞后行为。
- 按查询模式设计分布键，避免热点分区。
- 用备份和时间点恢复应对逻辑丢失，以计时恢复测试。
- 为每种数据存储量化恢复点和恢复时间。
:::

## 总结

- Multi AZ 保护可用区，副本扩展读取。
- 异步复制总带有数据丢失窗口。
- 键设计决定分布式存储是否均匀扩缩。
- 备份应对逻辑错误，复制则忠实复制它们。
- 恢复目标只有在恢复经过计时后才真实。
