---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: zh-hans
title: "高性能块与文件存储: EBS、instance store、EFS 与 FSx"
summary: "在选择块存储或文件存储之前，先拆分 IOPS、吞吐量、延迟、共享和故障要求。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 团队提出了四项不同的存储需求
一家分析公司在 EC2 上运行 PostgreSQL 数据库，其小随机写入要求在高峰期保持稳定延迟。批处理工作进程需要针对大顺序文件的高吞吐量。多个 AZ 中的 Linux 应用服务器需要并发挂载一个报告目录。Windows 团队需要由 Active Directory 控制的 SMB 访问。采购单将四者统称为高速存储，但变更工单需要为每项工作负载定义独立的性能与访问目标。
:::

## 定义性能单位与共享模型

IOPS 统计每秒操作数，吞吐量衡量每秒字节数，延迟衡量单次操作耗时。若应用以平均 16 KiB 大小发出每秒 18,000 次操作，在该简化负载下带宽约为 281 MiB/s。触及任一上限都可能导致完成操作数低于预期，因此需同时核对两者。请求大小不同时，相同操作数搬运的数据量也不同。请测量读写比例、队列深度与分位延迟。

块设备向操作系统呈现一个卷，文件服务则通过 NFS 或 SMB 等协议暴露共享路径。请判断不同机器上的进程是否需要对同一目录进行并发读写。挂载块卷并不会产生共享文件语义；即使支持共享块设备的集群系统也需要相应的协调机制。

| 工作负载 | 候选方案 | 团队应测试的内容 |
|---|---|---|
| EC2 启动盘或通用块负载 | EBS gp3 | 卷和实例的 IOPS 与吞吐量上限 |
| 对延迟要求严格的持续事务 I/O | 兼容实例上的 EBS io2 Block Express | 测试队列深度下的写入延迟与吞吐量 |
| EBS 上的大顺序文件 | 吞吐特征符合时的 EBS st1 | 包含突发余额在内的全程性能 |
| 可重新生成的临时工作空间 | EC2 instance store | 重建时间及节点消失时的行为 |
| 跨 AZ 并发访问 Linux 报告目录 | Regional Amazon EFS | NFS 挂载、操作延迟与吞吐模式 |
| 使用目录身份共享文件的 Windows 用户 | Amazon FSx for Windows File Server | SMB 路径、Active Directory 权限与可用性 |
| 带 Lustre 接口与 S3 集成的分布式计算 | Amazon FSx for Lustre | 并行处理吞吐量及输出持久化方式 |

## 将 EBS 配置与真实实例上限对比

[EBS gp3 参考](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) 列出 3,000 基准 IOPS 与 125 MiB/s 基准吞吐量。在卷大小充足且满足配置比例时，当前 AWS 区域上限可达 80,000 IOPS 和 2,000 MiB/s。AWS Outposts 适用单独上限。提高配置性能独立于扩大逻辑磁盘（受上述上限约束）。例如按每 GiB 500 IOPS 计算，要达到 80,000 IOPS 上限至少需要 160 GiB 容量。

AWS 文档说明所有 io2 卷（包括较早创建的卷）均使用 Block Express 架构。在兼容的 Nitro 实例上，io2 在文档条件下最高可支持 256,000 IOPS 和 4,000 MiB/s。[EBS 卷类型表](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) 也区分了较旧的 gp2 和 io1 上限。设计时请纳入实例带宽与 IOPS 天花板，仅提高卷配置无法让小实例突破其 EBS 上限。

单 AZ 卷在其 AZ 内冗余存储。在受支持处，gp3 和 io2 Multi-AZ 卷可同步复制至独立的备用 AZ。故障转移前备用副本不可读写。请在备用 AZ 预置并演练应用与实例恢复路径，同时测量跨 AZ 复制带来的写入延迟。

## 检查测试所用的 EBS 配置

参照 [AWS CLI describe-volumes 示例](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples)，此只读命令直接使用卷 ID 查看配置的 IOPS、吞吐量与挂载可用区。请替换为沙盒资源 ID 与区域。

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

以下模拟 gp3 配置展示了一个刻意配置不足的例子：若应用需要 18,000 IOPS 与约 281 MiB/s，实际负载已同时超出两项配置值。

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

为 io2 付费前，请用相同代表性测试对比合理规格的 gp3 与 io2。在临时卷上使用真实读写比例测试，记录分位延迟、操作数、带宽与 EC2 实例类型，并同时启用其他挂载卷以观察实例级争用。

对于流式读写大块的批处理，请记录整个输入的持续吞吐而非峰值那一分钟。一小时读取 1,024 GiB 仅读取就需平均约 291 MiB/s。若读写共用同一路径，还需叠加写入量并为应用处理留出时间。同时对比预热文件缓存后以及数据规模足够大时暴露出的较慢存储表现。

## 验证文件路径与故障行为

对于 Linux 报告目录，请在每个有客户端的 AZ 放置 Regional Amazon EFS 挂载目标。活动波动且希望吞吐随需求变化时选择 Elastic 吞吐模式，或按运维模型评估 Provisioned 或 Bursting。从两个不同子网挂载目录，使用应用身份验证读写。若客户端为 Windows 且使用 Active Directory，请通过 FSx for Windows File Server 测试预期 SMB 访问。

记录打开报告与读取内容的时间。大文件传输衡量吞吐量，而列出并打开大量小报告同样考验元数据操作。

instance store 是挂接在主机上的临时块设备。当应用能从持久输入重建输出时适合用作临时空间；若节点可能提前消失且业务需要中间状态，仅在任务结束时定时复制并不够，请使用持久存储上的应用级检查点。对于需要高吞吐并行文件系统并关联 S3 数据的分布式作业，请按预期客户端数量评估 FSx for Lustre。

:::exam-lens 将 I/O 与访问需求匹配到存储类型
分别核对卷和实例上的 IOPS、吞吐量与延迟。块设备选块存储，客户端需并发访问共享文件时选 EFS 或合适的 FSx 服务。将 AZ 弹性与并发访问及时间点恢复分开验证。
:::
