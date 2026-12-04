---
id: saa-l-4.1
exam: saa-c03
lang: zh-hans
title: "成本优化的存储：S3 存储类别、生命周期策略与合理配置 EBS"
summary: "通过将 S3 存储类别与访问模式相匹配、利用生命周期规则自动转换、选择合适的 EBS 卷类型以及控制备份和快照增长，降低 AWS 上的存储成本。"
---

## 场景

一家媒体公司的 AWS 账单显示，存储费用现已超过计算费用。该公司在 S3 Standard 中保存了 900 TB 的视频，尽管分析表明 80% 的对象已超过六个月未被读取。每台 EC2 实例都因为“速度快”而使用了 io1 卷，但其中大多数实际消耗不到预置 IOPS 的 10%，而且每晚的 EBS 快照都被永久保留。财务总监要求架构师制定一套方案，在不丢失数据且不破坏剪辑工作流的前提下削减存储支出。

## 核心知识

### S3 存储类别

Amazon S3 提供多种存储类别，在存储单价、检索费和最短存储期限上各不相同。为每种访问模式选择正确的类别是节省存储成本的最大途径。

| 类别 | 典型访问模式 | 说明 |
|---|---|---|
| S3 Standard | 频繁访问 | 低延迟，无检索费 |
| S3 Intelligent-Tiering | 未知或不断变化 | 自动在不同访问层之间移动对象，仅收取少量监控费；无检索费 |
| S3 Standard-IA | 不频繁访问，但需要时能快速读取 | 较低的存储价格，有检索费、最短存储期限和最小对象大小计费限制 |
| S3 One Zone-IA | 不频繁访问、可重新生成的数据 | 存储在单个可用区中；成本更低，容灾能力较弱 |
| S3 Glacier Instant Retrieval | 极少访问，但需要毫秒级读取 | 归档级别的价格，同时支持即时读取 |
| S3 Glacier Flexible Retrieval | 归档；分钟到小时级恢复 | 更低的存储成本；提供不同速度的检索选项 |
| S3 Glacier Deep Archive | 长期归档；小时级恢复 | 最低的存储成本 |
| S3 Express One Zone | 极低延迟，单 AZ | 高性能类别，而非节省成本的类别 |

不频繁访问和归档类别会收取检索费，并设有**最短存储期限**。将小对象或短期存活的对象迁移到这些类别，成本可能反而高于保留在 Standard 中。Intelligent-Tiering 适合无法预测访问模式的数据。

### 生命周期策略

**S3 Lifecycle** 规则可根据对象年龄、前缀或标签自动执行操作：

- **转换操作**：在指定天数后将对象移动到成本更低的存储类别。
- **过期操作**：删除对象、旧版本或未完成的分段上传。

启用**版本控制**后，旧版本会持续累积成本；请添加规则在设定时间后使**非当前版本**过期。同时，务必删除**未完成的分段上传**，它们在常规列表中不可见但仍会计费。**S3 Storage Lens** 和 **Storage Class Analysis** 可展示访问模式，帮助您决定何时执行转换。

### 块存储：EBS 卷类型

| 类型 | 用途 | 成本说明 |
|---|---|---|
| gp3 (General Purpose SSD) | 大多数工作负载 | 包含基准性能；IOPS 和吞吐量可独立于容量提升 |
| gp2 | 较早的通用型 SSD | 性能与容量绑定；gp3 通常更便宜 |
| io2 / io1 (Provisioned IOPS SSD) | 需要高且稳定 IOPS 的数据库 | 无论是否使用，均按预置 IOPS 计费 |
| st1 (Throughput Optimized HDD) | 日志等大型顺序读写工作负载 | 每 GB 成本低 |
| sc1 (Cold HDD) | 极少访问的数据 | 最低的 EBS 成本 |

合理配置（right-sizing）意味着根据实测需求选择卷类型和大小。`VolumeReadOps`、`VolumeWriteOps` 和吞吐量等 CloudWatch 指标可以反映真实使用情况。在 IOPS 需求适中的场景下将 io1 迁移到 gp3，通常能大幅降低成本。**弹性卷（Elastic Volumes）**支持在不分离卷的情况下更改类型和大小。

### 文件存储

**Amazon EFS** 提供 Standard、Infrequent Access（以及 Archive）存储类别，并支持生命周期管理，可自动迁移在设定时间内未被访问的文件。**Amazon FSx** 提供多种托管文件系统（Windows File Server、Lustre、NetApp ONTAP、OpenZFS），各有其专属的成本优化选项，例如重复数据删除和容量池。

### 备份与快照成本

EBS 快照是增量的，但永久保留每日快照仍会不断累积费用。请使用 **Amazon Data Lifecycle Manager** 或 **AWS Backup** 计划设置保留期，并在恢复时间允许的情况下将长期快照迁移到 **EBS Snapshots Archive** 层。删除不再使用的已删卷快照和 AMI。

## 实践运作方式

该媒体公司的优化方案：

```text
1. 分析：在视频存储桶上启用 S3 Storage Class Analysis 和 Storage Lens
   -> 80% 的对象在 180 天内未被读取；剪辑工作主要使用最近 60 天的数据
2. 针对前缀 raw/ 的生命周期规则：
   - 第 60 天：转换到 S3 Standard-IA
   - 第 180 天：转换到 S3 Glacier Flexible Retrieval
   - 非当前版本：30 天后过期
   - 未完成的分段上传：7 天后中止
3. 访问模式未知的存储桶（营销素材）：使用 S3 Intelligent-Tiering
4. EBS：查看 CloudWatch IOPS；将低于 3,000 IOPS 的 io1 卷转换为 gp3
5. 快照：配置 AWS Backup 计划，每日快照保留 35 天，每月副本归档
6. 衡量效果：在一个月和三个月后对比 Cost Explorer 中的存储支出
```

生命周期配置片段示例：

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

使用 AWS CLI 更改卷类型：

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

在归档之前，请与剪辑师确认需要多快找回旧素材。Glacier Flexible Retrieval 恢复需要数分钟到数小时；如果剪辑师偶尔需要即时访问，尽管存储单价较高，Glacier Instant Retrieval 仍是更合适的选择。

### 从总成本角度思考

存储单价最低的类别未必是总成本最低的选择。请将存储单价、检索费用、请求费用、最短存储期限和提前删除费用加在一起，并与预期访问模式对比。一个平时很少使用但在年度审计期间会被大量读取的类别，其总成本可能高于 Standard-IA。在变更大型数据集之前，请在 AWS Pricing Calculator 中模拟几种情景。

## 常见误区

- **将小对象转换到 IA 或 Glacier 类别**：最小对象计费大小和按对象收费可能会抵消节省的费用。
- **忘记处理版本化存储桶中的非当前版本**：它们会悄无声息地推高账单。
- **忽略未完成的分段上传**。
- **为未使用的预置 IOPS 付费**：请先测量实际负载，再合理调整为 gp3。
- **永久保留快照**而不设置保留策略。
- **归档了需要快速访问的数据**，导致后续不得不为加急检索付费。

## 考试重点

- 根据访问模式和持久性需求选择合适的 S3 存储类别。
- 设计涵盖转换、过期、非当前版本和分段上传的生命周期规则。
- 根据监控指标选择并合理配置 EBS 卷类型。
- 通过保留策略和归档层控制备份与快照成本。

## 总结

- 使 S3 存储类别与访问模式匹配；不确定时使用 Intelligent-Tiering。
- 生命周期规则可自动执行转换和删除，包括清理旧版本。
- gp3 是高性价比的默认 EBS 类型；仅在真正需要时才为预置 IOPS 付费。
- 为快照和备份设置保留期，并将长期副本归档。
- 比较包含检索费和最短存储期限在内的总成本。
