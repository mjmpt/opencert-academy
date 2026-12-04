---
id: saa-l-3.3b
exam: saa-c03
lang: zh-hans
title: "数据库性能：只读副本、缓存、连接管理与迁移"
summary: "利用只读副本、ElastiCache 与 DAX、RDS Proxy、经过调优的存储以及通过 DMS 实施正确迁移路径来提升数据库性能。"
---

## 场景

一家旅游预订网站每次在假日促销开始时都会发现其关系型数据库变慢。监控显示，85% 的查询是对每隔几分钟才变化一次的票价表的读取操作，应用程序为每个请求都打开一个新连接，同时另一个团队希望以最小停机时间将本地 Oracle 报表数据库迁移到 AWS。您必须消除读取压力、控制连接数并规划迁移方案。

## 核心知识

### 判读症状表现

在选择工具之前先找出瓶颈。CloudWatch 与 Performance Insights 会展示 CPU、内存、IOPS、延迟、连接数、等待事件和热点 SQL。如果因重复的相同读取导致 CPU 过高，缓存会有所帮助。如果读取量很大但查询各不相同，只读副本会有所帮助。如果连接数成为问题，代理会有所帮助。如果单条慢查询占据主导，优先创建索引或重写查询最为有效。纵向升级实例规格（更大的实例类）是最直接的垂直扩展方式，但存在上限。

### 只读副本

只读副本从主实例异步复制的副本上处理只读查询。在 RDS 中，您可以为 MySQL、MariaDB、PostgreSQL、Oracle 和 SQL Server 创建同 Region 或跨 Region 只读副本。每个副本都有各自的终端节点，由应用程序决定将查询发送到何处，或使用读取器代理终端节点。只读副本可以提升为独立数据库。在 Aurora 中，副本共享集群卷，因此延迟通常为毫秒级，并且**读取器终端节点**会在副本之间执行负载均衡。Aurora Auto Scaling 可根据 CPU 或连接数增减副本。

将只读副本用于：读密集型工作负载、会拖慢主实例的报表与分析查询、为另一 Region 的用户提供服务，以及作为灾难恢复计划的一部分。不要指望只读副本扩展写入能力，并应针对**复制延迟**设计应用程序：刚刚保存预订的用户绝不能读到旧副本的数据。对于刚刚写入的数据，应在几秒内从主实例读取，或将该会话路由至写入实例。

### 使用 ElastiCache 与 DAX 进行缓存

缓存直接从内存提供高频读取服务。**ElastiCache**（Redis OSS 或 Valkey、Memcached）部署在 RDS 或 Aurora 旁：应用程序先查询缓存（延迟加载），更新时穿透写入或使缓存失效，并设置 TTL。Redis 支持复制、Multi-AZ 故障转移、持久化以及有序集合和流等丰富数据结构。Memcached 采用多线程且结构简单。无服务器选项可自动扩展。

**DynamoDB Accelerator (DAX)** 是专为 DynamoDB 构建的直写式内存缓存。它将读取延迟从毫秒级降至微秒级，并且与 API 兼容：应用程序只需将 DynamoDB 客户端替换为 DAX 客户端即可。它适合对相同项目进行高频重复读取的读密集型场景，但不适用于绕过缓存的强一致性读取或写密集型负载。

| 问题 | 使用 |
|---|---|
| 对极少变化的关系型数据进行重复读取 | 在 RDS 或 Aurora 前端部署 ElastiCache |
| 对 DynamoDB 项目进行重复读取 | DAX |
| 大量不同的读取查询，可容忍数秒延迟 | 只读副本 |
| 会话存储、排行榜 | ElastiCache for Redis 或 MemoryDB |
| HTTP 响应、静态资源 | CloudFront |

### 使用 RDS Proxy 进行连接管理

数据库能处理的并发连接数有限。Lambda 函数和大型容器集群可能会打开数千个连接。**RDS Proxy** 负责池化并共享连接、保持连接预热、减少建立和关闭连接消耗的 CPU，并支持 IAM 身份验证与 Secrets Manager。它还能带来更快、更平稳的故障转移。它支持 RDS 和 Aurora 上的 MySQL、PostgreSQL、MariaDB 与 SQL Server。当 Lambda 需要连接到 VPC 内的数据库时，请将其与 RDS Proxy 配对使用。

### 存储与实例调优

使存储匹配 I/O 特征：通用场景采用可调节 IOPS 的 gp3，持续高 IOPS 场景采用 io2。Aurora 存储可自动扩展，其 I/O-Optimized 配置可为高负载工作负载免除按 I/O 计费的开销。选择内存足够大的实例类，使工作集能够放入缓冲池中。启用 **Performance Insights** 与增强监控以获取可见性。参数组用于保存引擎设置。对于 DynamoDB，性能优化意味着良好的键设计、充足的容量（或按需模式）、避免热点分区以及合理使用索引。

### 使用 AWS DMS 与 SCT 进行迁移

**AWS Database Migration Service (DMS)** 通过复制实例（或 DMS Serverless）将数据从源端迁移到目标端。它先执行**全量加载**，然后进行持续的**变更数据捕获（CDC）**，从而使源数据库在切换前始终保持在线，将停机时间降至最低。对于**同构**迁移，DMS 可直接迁移数据，原生工具（例如 `pg_dump` 或 Oracle Data Pump）也可提供协助。对于**异构**迁移，**AWS Schema Conversion Tool (SCT)** 或 DMS Schema Conversion 会转换模式、代码与存储过程，并报告需要人工重写的对象。DMS 还可将数据加载到 S3、Redshift、DynamoDB 和数据流中。

## 实践运作方式

修复该预订网站：

1. 开启 Performance Insights，确认票价查询占用了 70% 的负载。
2. 添加一个启用 Multi-AZ 的 ElastiCache for Redis 集群。使用延迟加载将票价结果缓存 120 秒。
3. 创建两个 Aurora 副本，并将搜索与报表流量发送至读取器终端节点。将预订确认读取保留在写入实例上。
4. 在集群前端部署 RDS Proxy。应用程序和 Lambda 价格提醒函数均连接到代理终端节点。
5. 对于 Oracle 报表数据库：运行 SCT 评估向 Aurora PostgreSQL 的转换工作量，转换模式，执行带 CDC 的 DMS 全量加载，并在短暂的维护窗口内完成切换。

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

应用代码中的缓存检查与回退逻辑示例：

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## 常见误区

- **为解决写入问题而添加只读副本。** 只读副本只能分担读取压力。
- **从只读副本读取刚刚写入的数据。** 复制延迟会返回旧数据。必要时请从写入实例读取。
- **缓存未设置 TTL 或失效机制。** 票价与库存数据会变得过时。
- **每次调用 Lambda 都打开新连接。** 请使用 RDS Proxy。
- **跨引擎迁移时只用 DMS 而不转换模式。** DMS 负责迁移数据，SCT 负责转换结构。
- **先优化基础设施而忽略查询本身。** 补充缺失的索引往往比换用更大实例更有效。

## 考试重点

- 根据症状（普通读取、重复读取、连接数）选择只读副本、缓存或代理。
- 为 DynamoDB 选择 DAX，为关系型数据库缓存选择 ElastiCache。
- 配置 Aurora 读取实例与读取器终端节点，并理解复制延迟。
- 使用 DMS 和 SCT 规划同构与异构迁移，结合 CDC 实现最小停机时间。
- 使存储与实例设置匹配 I/O 模式。

## 总结

- 先行诊断：Performance Insights 与 CloudWatch 能揭示耗时所在。
- 只读副本可异步扩展读取能力。Aurora 副本共享存储且延迟极低。
- ElastiCache 与 DAX 从内存响应重复读取。
- RDS Proxy 为 Lambda 和大型集群池化连接。
- 启用 CDC 的 DMS 可实现极低停机时间迁移。SCT 负责跨引擎转换模式。
- 在升级硬件之前先调优查询与索引。
