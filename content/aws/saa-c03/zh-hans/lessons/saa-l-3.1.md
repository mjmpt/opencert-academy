---
id: saa-l-3.1
exam: saa-c03
lang: zh-hans
title: "高性能块存储与文件存储：EBS、实例存储、EFS 与 FSx"
summary: "根据性能需求匹配块存储与文件存储：EBS 卷类型、实例存储、EFS 吞吐量模式及 FSx 系列。"
---

## 场景

一家交易分析公司在 EC2 上运行着一个 PostgreSQL 数据库，需要稳定且极低延迟的磁盘 I/O。其批处理作业按顺序写入大型日志文件。分布于三个 AZ 的 20 台应用服务器需要一个用于存放报表的共享目录，而一个 Windows 团队需要支持 Active Directory 权限的 SMB 文件共享。单一的“快速磁盘”方案无法满足全部四项需求，您必须为每项需求选择合适的存储类型。

## 核心知识

### 决定选型的性能特征

存储性能包含多个维度：**IOPS**（每秒操作数，对数据库等小型随机读写至关重要）、**吞吐量**（MB/s，对日志和分析等大型顺序传输至关重要）、**延迟**（每次操作的耗时）以及**可扩展性**（容量大小及支持的客户端数量）。访问类型同样关键：块存储（单一主机、原始卷）、文件存储（共享、POSIX 或 SMB 语义）和对象存储（HTTP，下一课介绍）。

### Amazon EBS

单 AZ EBS 卷在该 AZ 内复制数据。受支持的 gp3 和 io2 Multi-AZ 卷会将数据同步复制到备用 AZ。备用副本在故障转移后才能读写。

| 类型 | 介质 | 优势 | 适用场景 |
|---|---|---|---|
| gp3 | SSD | 基准 3,000 IOPS 和 125 MiB/s，IOPS 与吞吐量可独立于容量进行配置。 在 AWS 区域，满足卷容量和预置要求时最高为 80,000 IOPS 和 2,000 MiB/s。Outposts 另有限制。 | 大多数工作负载的默认选项、启动卷 |
| gp2 | SSD | IOPS 与容量挂钩（突发积分），较旧类型 | 遗留系统，建议迁移至 gp3 |
| io2 Block Express | SSD | 在兼容的 Nitro 实例上可根据配置达到 256,000 IOPS 和 4,000 MiB/s | 需要持续高 IOPS 的关键数据库 |
| io1 | SSD | 预置 IOPS，较旧类型 | 遗留系统 |
| st1 | HDD | 低成本吞吐量优化型 | 大数据、日志处理、顺序读写 |
| sc1 | HDD | 成本最低的冷数据 HDD | 不常访问的数据、大型顺序读写 |

经验法则：除非您能证明需要超过 gp3 上限的 IOPS 或需要 Multi-Attach，否则优先选择 gp3，若有上述需求则选 io2。对于流式顺序工作负载选择 st1，仅对冷数据选择 sc1。HDD 卷不能用作启动卷。性能同样受限于**实例**本身：EC2 实例拥有自身的 EBS 带宽和 IOPS 上限，因此在小型实例上挂载高速卷会造成浪费。**EBS 优化**实例可提供专用带宽。您可以在线修改卷类型、大小和 IOPS（Elastic Volumes）。io1 和 io2 上的 **Multi-Attach** 允许同一 AZ 内的多个 Nitro 实例为集群应用程序挂载同一个卷。快照采用增量方式，而 **Fast Snapshot Restore** 可消除从快照创建卷时的首次访问延迟。

### EC2 实例存储

实例存储是物理连接在宿主机上的磁盘。它无需额外费用即可提供极高的 IOPS 和吞吐量（在存储优化型实例上为 NVMe SSD），但数据具有**临时性**：如果实例停止、休眠或硬件发生故障，数据将会丢失。请将其用于缓存、缓冲区、临时演算空间，以及 Cassandra 或 Kafka 等能够容忍节点丢失的复制数据存储。切勿将其作为重要数据的唯一副本。

### Amazon EFS

Amazon EFS 是一种面向 Linux 的托管弹性 NFS 文件系统，可由跨多个 AZ 的数千个客户端共享。它会自动扩展和收缩。主要选项如下：

- **吞吐量模式**：**Elastic**（随工作负载自动扩展吞吐量，针对突发或不可预测模式的推荐默认选项）、**Provisioned**（独立于容量设置吞吐量）以及 **Bursting**（吞吐量随存储数据量扩展）。
- **性能模式**：General Purpose（最低延迟，推荐）和面向高度并行工作负载的 Max I/O（见于较旧配置）。
- **存储类**：Standard、Standard-IA、Archive 和 One Zone 变体，支持通过生命周期管理迁移冷文件。
- 使用 `efs` 挂载辅助工具通过 TLS 进行挂载，并在每个 AZ 中配置挂载目标和安全组。

EFS 可与 EC2、ECS 和 EKS 上的容器以及 Lambda 配合使用。它的单次操作延迟高于 EBS，因此通常不应在 EFS 上运行数据库引擎。

### Amazon FSx

FSx 基于流行技术提供完全托管的文件系统：

| 服务 | 协议与特性 | 适用场景 |
|---|---|---|
| FSx for Windows File Server | SMB、Active Directory、DFS、Windows ACL、Multi-AZ | Windows 应用程序、用户共享、SQL Server 共享存储 |
| FSx for Lustre | 并行文件系统、亚毫秒级延迟、每秒数百 GB 吞吐量、关联至 S3 | HPC、机器学习、媒体渲染 |
| FSx for NetApp ONTAP | NFS、SMB、iSCSI、快照、克隆、分层 | 迁移 NetApp 工作负载、多协议场景 |
| FSx for OpenZFS | NFS、快照、克隆、低延迟 | 迁移 ZFS 或 Linux 文件服务器 |

### 选型参考

| 需求 | 选择 |
|---|---|
| 启动卷、通用数据库 | EBS gp3 |
| 最高持续 IOPS、核心关键数据库 | EBS io2 |
| 低成本大吞吐顺序读写 | EBS st1 |
| 极速临时暂存空间 | 实例存储 |
| 跨 AZ 共享 Linux 文件系统 | EFS |
| 集成 AD 的 Windows SMB | FSx for Windows File Server |
| 与 S3 关联的 HPC 暂存空间 | FSx for Lustre |
| 来自 NetApp 的混合 NFS、SMB 和 iSCSI | FSx for ONTAP |

## 实践运作方式

针对该分析公司：

1. 将 PostgreSQL 数据放在按工作集大小配置的 io2 卷上，预置 20,000 IOPS，并运行在 EBS 上限高于该数值的 EBS 优化型实例上。将 WAL 放在独立的 gp3 卷上。
2. 将批处理日志放在挂载到批处理实例的 st1 卷上，因为写入操作规模大且呈顺序特征。
3. 创建一个采用 Elastic 吞吐量的 EFS 文件系统，并在三个 AZ 中设置挂载目标。将其挂载到全部 20 台服务器以共享报表。
4. 创建一个加入公司 Active Directory 的 FSx for Windows File Server Multi-AZ 文件系统，用于提供 SMB 共享。
5. 在缓存节点上使用实例存储存放临时查询结果，并在发生故障时从数据库重建。

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

使用符合应用程序块大小和队列深度的工具（例如 `fio`）进行基准测试，并观察 CloudWatch 指标 `VolumeQueueLength` 和 `BurstBalance`（gp2 和 HDD）以排查饱和情况。

## 常见误区

- **购买超出实例承载能力的 IOPS。** 请检查实例的 EBS 性能上限。
- **使用 EFS 运行事务型数据库。** 其单次操作延迟过高。
- **将重要数据存放在实例存储中。** 数据会随实例消失。
- **使用 HDD 处理随机 I/O。** st1 和 sc1 专为顺序吞吐量而设计。
- **出于习惯继续使用 gp2。** gp3 通常更便宜且性能更可预测。
- **单 AZ 思维。** 单 AZ EBS 卷在该 AZ 内复制数据。受支持的 gp3 和 io2 Multi-AZ 卷会将数据同步复制到备用 AZ。备用副本在故障转移后才能读写。 需要跨 AZ 并发共享文件时，请评估 EFS 或 FSx。

## 考试重点

- 根据 IOPS、吞吐量、延迟和成本需求选择 EBS 卷类型。
- 识别实例存储、EFS、FSx for Windows 或 FSx for Lustre 的适用场景。
- 了解 EBS 仅限单个 AZ 挂载以及实例性能上限的限制。
- 为突发工作负载选择 EFS 吞吐量模式（Elastic）。
- 识别能够扩展以满足未来需求的存储方案。

## 总结

- gp3 是默认 SSD，io2 适用于持续高 IOPS，st1 和 sc1 适用于顺序与冷数据。
- 实例存储速度极快但具有临时性。
- EFS 是共享弹性 NFS 系统。FSx 覆盖 Windows、Lustre、ONTAP 和 OpenZFS 需求。
- 实例限制会封顶 EBS 的实际性能。
- 需要跨 AZ 并发共享文件时，请评估 EFS 或 FSx。
- 根据访问模式匹配存储类型，随后进行测量验证。
