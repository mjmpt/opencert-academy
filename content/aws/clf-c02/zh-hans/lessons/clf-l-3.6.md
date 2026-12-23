---
id: clf-l-3.6
exam: clf-c02
lang: zh-hans
title: "AWS 上的存储服务：S3 存储类、EBS、EFS、FSx 与备份"
summary: "对象存储、块存储与文件存储、S3 存储类与生命周期规则如何在成本与访问速度之间权衡，以及混合存储与集中备份选项。"
---

## 场景

一家律师事务所即将关闭自有服务器机房。该所存储了大量扫描合同，律师在第一个月内会频繁打开，之后很少访问，一年后几乎不再打开，但必须依法保留十年。其文档管理应用将运行在 EC2 上，需要一块高速磁盘存放数据库。Windows 用户希望拥有与现在相同的共享驱动器和文件夹权限。两家网络链路较慢的分支机构希望能本地快速访问近期文件。IT 负责人收到一张工单：“为每项需求指定一款存储服务，制定合同的成本控制方案，并建立覆盖全部资源的备份计划。”

## 核心知识

### 三类存储

| 类型 | 数据存储方式 | AWS 服务 | 访问方式 |
|---|---|---|---|
| **对象存储（Object）** | 扁平存储桶中带有元数据的完整对象 | **Amazon S3** | 只要有权限，随时通过 HTTP API 访问 |
| **块存储（Block）** | 卷上的固定大小数据块，类似硬盘 | **Amazon EBS**、实例存储 | 附加到 EC2 实例 |
| **文件存储（File）** | 共享文件系统中的文件与文件夹 | **Amazon EFS**、**Amazon FSx** | 多台服务器通过 NFS 或 SMB 挂载 |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** 将对象存储在**存储桶（buckets）**中。每个对象包含键（名称）、数据和元数据。S3 可自动扩展而无需您预先规划容量，并通过冗余存储提供极高的持久性。它广泛用于备份、数据湖、静态网站、媒体和应用文件。访问权限通过 IAM 策略、存储桶策略和 Block Public Access 设置进行控制。

### S3 存储类

| 存储类 | 最适用于 | 说明 |
|---|---|---|
| **S3 Standard** | 频繁访问的数据 | 无检索费用 |
| **S3 Intelligent-Tiering** | 访问模式未知或不断变化的数据 | 在访问层之间自动移动对象 |
| **S3 Standard-IA** | 不常访问但需要快速读取的数据 | 存储单价更低，收取检索费 |
| **S3 One Zone-IA** | 不常访问且可重新生成的数据 | 仅存储在单个 Availability Zone |
| **S3 Express One Zone** | 单 AZ 内对极低延迟有要求的高频访问数据 | 高性能存储类 |
| **S3 Glacier Instant Retrieval** | 每季度大约读取一次、需要毫秒级访问的归档数据 | 归档价格，即时访问 |
| **S3 Glacier Flexible Retrieval** | 极少读取、可接受数分钟至数小时检索的归档数据 | 成本更低 |
| **S3 Glacier Deep Archive** | 每年仅读取一两次、可接受数小时检索的长期留存数据 | 成本最低 |

### S3 生命周期

**S3 Lifecycle** 规则可根据对象存放天数将其自动迁移至更便宜的存储类（**转换操作，transition actions**），并在不再需要时将其删除（**过期操作，expiration actions**）。规则可应用于整个存储桶、特定前缀或带有指定标签的对象。合同存储计划正是借此实现全自动化，无需人工搬运文件。

### Amazon EBS 与实例存储

**Amazon Elastic Block Store (Amazon EBS)** 为 EC2 实例提供块存储卷。Single-AZ 卷附加到同一可用区内的 EC2 实例。EBS Multi-AZ 可以把符合条件的 gp3 和 io2 卷同步复制到同一区域内的第二个可用区。备用副本在故障转移之后才能处理读写。实例停止时，卷上的数据不会丢失。**快照（Snapshots）**是卷的时间点备份，由 AWS 存储，您也可以将其复制到其他 Region。卷类型在性能和价格上各有侧重，从通用型 SSD 到适用于高要求数据库的预置 IOPS SSD。

**实例存储（Instance store）** 是物理附加在宿主机上的临时磁盘。实例停止或终止时，其上的数据会丢失。请仅将其用于缓存和临时草稿数据。

### 文件存储：Amazon EFS 与 Amazon FSx

- **Amazon EFS** 是面向 Linux 工作负载的无服务器弹性文件系统，使用 NFS 协议。跨多个 Availability Zones 的多台实例可同时挂载，且容量自动扩缩。
- **Amazon FSx** 提供基于主流文件系统的完全托管服务：**FSx for Windows File Server**（SMB 协议、集成 Active Directory、保留 Windows 权限）、**FSx for Lustre**（高性能计算）、**FSx for NetApp ONTAP** 以及 **FSx for OpenZFS**。

### 混合存储：AWS Storage Gateway

**AWS Storage Gateway** 让本地应用程序能够访问云存储。**Amazon S3 File Gateway** 在办公室内将 S3 存储桶呈现为 NFS 或 SMB 文件共享，并为近期文件提供本地缓存。其他网关类型还支持卷存储和虚拟磁带备份。

### 备份：AWS Backup

**AWS Backup** 跨 EBS、EFS、FSx、RDS、DynamoDB 和 S3 等服务集中自动化管理备份。**备份计划（backup plan）**定义调度、保留期和复制规则，您可以按标签关联资源。备份库（Backup vaults）保存恢复点，并支持复制到其他 Region 或账户。

## 实践运作方式

IT 负责人编写了如下存储方案。

```text
Need                          Service                         Setting
Scanned contracts             Amazon S3 bucket contracts-prod Lifecycle rule below
Database disk for the app     Amazon EBS gp3 volume           Encrypted, daily snapshots
Windows shared drive          FSx for Windows File Server     Joined to the firm's AD,
                                                              Multi-AZ deployment
Branch offices                Amazon S3 File Gateway          SMB share, local cache
Backups                       AWS Backup                      Plan by tag backup=daily
```

### 合同生命周期规则

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

新扫描的合同在律师高频查阅期间存放在 S3 Standard。30 天后转入 Standard-IA，仍支持毫秒级读取。一年后转入成本最低的 Glacier Deep Archive，恢复需要数小时。十年后自动过期删除。事务所同步告知律师，查阅满一年的合同需要提交恢复请求。

### 备份计划

AWS Backup 计划每天 01:00 运行，每日备份保留 35 天，每月备份保留七年，并将月度恢复点复制到第二个 Region。每个 EBS 卷和 FSx 文件系统都带有标签 `backup=daily`，因此新资源会自动纳入备份范围。

## 常见误区

- **用实例存储存放需要持久保存的数据。** 实例一旦停止，数据就会丢失。
- **指望单个 EBS 卷同时挂载到多台实例或跨 AZ 使用。** 共享文件应使用 EFS 或 FSx；跨 AZ 移动卷应使用快照。
- **为 Windows 文件共享选择 EFS。** EFS 是面向 Linux 的 NFS；Windows SMB 共享应使用 FSx for Windows File Server。
- **把几分钟内就需要恢复的数据归档进 Deep Archive。** Deep Archive 恢复耗时数小时；应使用 Glacier Instant Retrieval 或 Standard-IA。
- **把重要数据的唯一副本存放在 One Zone-IA。** 它只保存在单个 AZ 中，仅适合可重新生成的数据。

## 考试重点

- 区分对象存储、块存储和文件存储，并分别映射到 S3、EBS 与 EFS/FSx。
- 根据访问频率和检索时间选择合适的 S3 存储类。
- 解释 S3 Lifecycle 规则如何自动转换和过期删除对象。
- 掌握实例存储是临时的，而 EBS 的数据独立于实例持久存在。
- 识别 Storage Gateway 用于混合存储访问，AWS Backup 用于集中备份管理。

## 总结

- S3 是基于存储桶的对象存储；EBS 是面向单实例的块存储；EFS 和 FSx 是共享文件系统。
- S3 存储类覆盖从高频访问的 Standard 到最低成本的 Glacier Deep Archive。
- 生命周期规则按对象年龄、前缀或标签自动转换存储类并清理过期对象。
- FSx for Windows File Server 提供带 Windows 权限的 SMB 共享；EFS 通过 NFS 服务 Linux。
- Storage Gateway 连接本地站点与云存储；AWS Backup 集中管理备份计划。
