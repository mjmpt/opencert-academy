---
id: saa-l-2.2c
exam: saa-c03
lang: zh-hans
title: "弹性数据层：RDS Multi-AZ、Aurora、DynamoDB、S3 持久性与 RDS Proxy"
summary: "选择能够在故障期间保持数据可用性与持久性的数据库及存储选项，并在故障转移期间使用代理保护数据库。"
---

## 场景

一个电子商务平台拥有扩展良好的无状态应用层，但其订单数据库是一个单实例 RDS MySQL。在一次维护事件期间，数据库重启，应用程序打开了数千个新连接，导致数据库停机 20 分钟。订单历史存储在 S3 中，会话表存储在 DynamoDB 中。团队希望在大约一分钟内实现无需人工干预的故障转移，且不丢失已提交的订单。

## 核心知识

### 持久性与可用性

**持久性**是指存储的数据得以留存的概率。**可用性**是指您当前能否访问该数据。Amazon S3 通过将大多数存储类的数据冗余存储在多个设备以及至少三个 AZ 中，实现了 99.999999999%（11 个 9）的设计持久性（S3 One Zone-IA 使用一个 AZ）。不同存储类的可用性设计各不相同。EBS 卷仅在其所属 AZ 内进行复制，因此 AZ 故障仍可能导致卷无法访问。请使用快照（存储在 S3 中）和多 AZ 设计来提高弹性。

### RDS Multi-AZ

在 RDS **Multi-AZ 实例部署**中，主实例在另一个 AZ 中拥有一个**同步**备用实例。写入操作会在两个实例上同时提交，没有复制延迟；当发生实例故障、AZ 故障、操作系统打补丁或存储问题时，系统会自动执行故障转移。DNS 终端节点会切换至备用实例，通常在几分钟内完成。在该模式下，备用实例不处理读取请求，仅用于保障可用性。此外还有 **Multi-AZ DB 集群**部署（适用于 MySQL 和 PostgreSQL），包含一个写入实例和两个位于不同 AZ 的可读备用实例，可提供更快的故障转移和读取扩展能力。备份与时间点恢复可防止逻辑错误，这是 Multi-AZ 无法提供的保护。

### Amazon Aurora

Aurora 将数据存储在共享集群卷中，该卷在三个 AZ 之间进行六副本复制并支持自愈。实例（一个写入实例和最多多个 Aurora 副本）挂载到该卷上。如果写入实例发生故障，系统会提升一个 Aurora 副本，通常在一分钟内完成；如果没有副本，Aurora 会创建一个新实例，这会耗时更长。应用程序使用**集群终端节点**进行写入，使用**读取器终端节点**进行负载均衡的读取。**Aurora Global Database** 可复制到多个次要 Region，典型延迟低于一秒，支持跨 Region 故障转移以及在每个 Region 进行本地读取。**Aurora Serverless v2** 可针对变化的工作负载以精细步长扩展容量。**Backtrack**（适用于 Aurora MySQL）无需从备份恢复即可就地回退数据库。

### Amazon DynamoDB

DynamoDB 会自动在一个 Region 内的三个 AZ 之间复制数据，并提供高可用性 SLA。**时间点恢复**可将表恢复到过去 35 天内的任意一秒。**按需备份**则保留完整副本。**Global tables** 通过多活写入（最后写入者获胜）跨 Region 复制数据，提供低延迟的本地访问以及约一秒 RPO 的 Region 级弹性。**Streams** 用于捕获项目变更。如需缓存，可在前端部署 DAX。

### RDS Proxy 与连接管理

数据库的连接数有限，且每个连接都会占用内存。当大量应用实例或 Lambda 函数同时打开连接时，数据库可能会耗尽连接。**RDS Proxy** 是位于应用程序与 RDS 或 Aurora 之间的托管连接池。它维护一个已建立连接的池，并在这些连接上多路复用应用会话。在故障转移期间，代理会保持应用连接处于打开状态并重新连接到新的主实例，从而缩短故障转移时间并避免连接风暴。它集成了 Secrets Manager 和 IAM 身份验证，并可强制要求 TLS。它部署在同一个 VPC 中，应用程序连接到代理终端节点。建议将其用于 Lambda 以及具有大量短生命周期连接的应用程序。

### 存储与文件弹性

- **EFS** 将数据存储在同一 Region 内的多个 AZ 中（若使用 One Zone 存储类则存储在单个 AZ 中），并可复制到另一个 Region。
- **FSx** 为 Windows File Server、ONTAP 和 OpenZFS 选项提供 Multi-AZ 文件系统。
- **EBS** 快照可跨 Region 复制。Multi-Attach（io1 和 io2 卷）允许同一 AZ 内的少数 Nitro 实例为集群应用程序共享一个卷。
- **S3**：版本控制、复制（CRR 和 SRR）以及 Object Lock 可增加防删除保护，而多 AZ 存储类则提供应对 AZ 丢失的弹性。

### 选型参考

| 需求 | 选项 |
|---|---|
| 关系型数据库、自动 AZ 故障转移、相同引擎 | RDS Multi-AZ |
| 更快故障转移、更高读取扩展性、云原生 | 带副本的 Aurora |
| 低 RPO 的跨 Region 关系型灾备 | Aurora Global Database 或跨 Region 只读副本 |
| 键值存储、多 Region 双活 | DynamoDB global tables |
| 大量短生命周期连接或 Lambda | RDS Proxy |
| 跨 AZ 共享文件系统 | EFS 或 FSx Multi-AZ |

## 实践运作方式

修复该电子商务数据库：

1. 将 MySQL 实例转换为 Aurora MySQL，在 AZ a 中部署一个写入实例，在 AZ b 中部署一个读取实例（可通过快照恢复，或创建 RDS 实例的 Aurora 只读副本并将其提升）。
2. 使用保存在 Secrets Manager 中的凭证为集群创建 RDS Proxy。应用程序通过 TLS 连接到代理终端节点。
3. 将只读报表请求指向读取器终端节点。
4. 启用 14 天的时间点备份保留期，并使用 AWS Backup 将快照复制到另一个 Region。
5. 在会话表上启用 DynamoDB 时间点恢复，如果会话必须在 Region 级故障中留存，则将其转换为 global table。
6. 在低峰期通过控制台或 CLI 测试故障转移，并测量恢复时间：

```bash
aws rds failover-db-cluster --db-cluster-identifier orders-cluster
aws dynamodb update-continuous-backups --table-name sessions \
  --point-in-time-recovery-specification PointInTimeRecoveryEnabled=true
```

应用程序应通过重试和指数退避机制重新连接，使故障转移仅表现为短暂暂停，而非服务中断。

## 常见误区

- **将 Multi-AZ 备用实例当作只读副本使用。** 在实例部署模式下，它不处理任何读取请求。
- **指望 Multi-AZ 应对误删除。** 请使用备份、时间点恢复和快照。
- **硬编码实例终端节点。** 请使用集群、读取器和代理终端节点，以使故障转移对应用透明。
- **让 Lambda 直接连接到小型数据库。** 请使用 RDS Proxy。
- **混淆持久性与可用性。** 11 个 9 的持久性并不意味着在服务中断期间数据仍可访问。
- **忽略跨 Region 设计中的复制延迟。** 该延迟决定了您的真实 RPO。

## 考试重点

- 根据声明的可用性和 RPO 需求选择 RDS Multi-AZ、Aurora 和 DynamoDB global tables。
- 区分 Multi-AZ（可用性）与只读副本（性能）。
- 使用 RDS Proxy 应对连接风暴并缩短故障转移影响。
- 了解 S3 持久性设计以及何时需要复制或版本控制。
- 掌握时间点恢复窗口期和备份功能。

## 总结

- RDS Multi-AZ 提供同步备用实例和自动故障转移。在实例模式下不提供读取服务。
- Aurora 采用六副本共享卷、快速副本提升，并通过 Global Database 实现 Region 级灾备。
- DynamoDB 默认采用多 AZ 架构，支持 35 天时间点恢复和多活 global tables。
- RDS Proxy 可池化连接并使故障转移更加平稳。
- S3 持久性为 11 个 9。版本控制与复制可防止逻辑数据丢失。
- 使用能够跟随故障转移切换的终端节点，并结合退避策略进行重试。
