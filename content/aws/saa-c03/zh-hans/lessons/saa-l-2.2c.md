---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hans
title: "弹性数据层: RDS Multi-AZ、Aurora、DynamoDB、S3 持久性与 RDS Proxy"
summary: "选择数据保护与故障转移选项，并验证应用能够重连并保护已提交订单。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 数据库重启后订单服务持续离线
一家零售商拥有无状态 Web 层和单个 RDS for MySQL 数据库。维护期间数据库重启，Web 服务器同时打开大量连接，结账服务中断 20 分钟。团队需要在保护已提交订单的前提下缩短数据库实例故障恢复时间，并证明后续还原能从误执行的批量更新中恢复。
:::

## 为每个数据存储明确恢复要求

订单行代表必须在数据库主机故障后存活的事务。如果客户可以重新登录，会话可以有不同的恢复要求。发票对象需要持久保留，以及在运维人员覆盖后能检索旧版本。为每类数据分别定义丢失和恢复预期，便于将存储策略与业务预期对比。

持久性关注已存字节是否存活，可用性关注请求发出时是否成功。Amazon S3 Standard 设计为每年 99.999999999% 持久性和 99.99% 可用性，可承受整个 AZ 丢失。S3 One Zone-IA 仅在单个 AZ 内冗余存储，适合该 AZ 丢失后可重建的数据。对于发票历史，请选择满足 AZ 要求的存储类，若覆盖后需找回旧版本则启用 S3 Versioning。

挂载单 AZ EBS 卷的 EC2 实例受该卷所在 AZ 边界限制。快照提供用于创建新卷的恢复点，但不会重放该时间点之后的订单。受支持的 gp3 与 io2 Multi-AZ 卷可同步复制至备用 AZ。[EBS Multi-AZ 卷指南](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) 介绍了如何故障转移卷、挂载到备用实例并重启应用。故障转移前备用副本不可读写。若多台实例需跨 AZ 实时共享文件，请评估 Regional Amazon EFS 或与协议匹配的 Multi-AZ Amazon FSx 部署。

## 选择数据库布局与端点

RDS Multi-AZ 数据库实例部署在另一 AZ 拥有一个同步备用实例，RDS 可故障转移至该实例。由于备用实例仅用于故障转移，应用读取走主数据库。若需从备用实例提供读取，受支持引擎的 RDS Multi-AZ 数据库集群在三个 AZ 中提供一个写入节点和两个可读备用节点。选择前请检查引擎、版本与区域。异步只读副本是另一种读取卸载方式，具有自身的复制延迟与提升行为。

即使 Aurora 集群只有一个数据库实例，它也会跨多个 AZ 的存储节点复制集群卷。对于计算故障转移，请在与写入节点不同的 AZ 放置 Aurora Replica。Aurora 可直接提升现有副本；若无副本则需新建替换实例，耗时更长。订单写入请使用集群端点，它在提升后仍指向新写入节点。容忍延迟的报表请使用读取器端点。它将连接均衡至副本，因此保持单条持久连接的客户端不应期望每条查询都切到不同副本。

Aurora Global Database 为读取和灾难恢复添加次要区域。从主区域的复制是异步的。计划内切换（switchover）与非计划故障转移是不同操作。演练中请确定所选区域中最新恢复的事务和恢复写入所需时间。

## 测试故障转移前先检查连接配置

[Aurora 端点指南](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) 展示了如何使用 `describe-db-clusters` 获取端点属性。此只读版本仅检查一个沙盒集群并投影其端点与成员。请替换 `orders-training` 与区域。

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

演练前记录标记为写入节点的成员和端点。在沙盒完成经批准的故障转移后再次检查输出，确认所选成员已承担写入角色且应用仍使用集群端点或预期代理。记录各成员所在的实例与 AZ。仅凭成员列表无法证明实例位于不同 AZ 或客户结账已恢复。

RDS Proxy 可池化并复用数据库连接，防止大量短连接耗尽数据库，并在连接需切换至新写入节点时减少中断。某些应用行为会将客户端会话固定（pinning）到连接上。在假设小连接池足够之前，请使用真实驱动与查询模式测量连接数和 pinning 行为。中断的事务仍可能报错。结果不确定时，重试前先用稳定的客户端提交 ID 查询订单是否存在，并在数据库中加唯一约束防止重复订单。

若结账记录订单后在收到提交确认前丢失连接，使用同一提交 ID 重试即可核实订单是否已存在。检查结果时请使用写入节点端点，以免滞后的报表副本漏掉新订单。分别监控连接获取与事务执行错误，以区分延迟来自连接池、节点提升还是慢查询。

## 分离故障转移、复制与时间点恢复

对于需要多区域访问的 DynamoDB 会话，请在创建全局表时确定一致性模式。Multi-Region eventual consistency（MREC）异步复制并以最后写入者优先解决冲突。Multi-Region strong consistency（MRSC）是另一选项，对副本布局和区域有要求。核实支持区域及延迟预算是否匹配。单区域表仍可使用 1 至 35 天的 DynamoDB PITR。还原到新表时，先测试应用接入方式及所需设置再承载流量。

错误的 SQL 更新几乎会立即反映到冗余副本上。请在隔离数据库中演练恢复到故意错误更新前的已知时间点，并比对订单 ID 与总额样本。在独立的故障转移演练中，记录最后成功确认订单时间、首次重连时间、故障后首次成功写入时间及重复提交数。

:::exam-lens 为所描述的故障选择机制
自动故障转移用备用部署，读取流量用可读副本或读取器端点，逻辑数据丢失用恢复点。连接压力是故障一部分时添加 RDS Proxy。选择数据库模式前先确认所需弹性是跨 AZ 还是跨整个区域。
:::
