---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: zh-hans
title: "AWS 存储服务：S3 存储类、EBS、EFS、FSx 与备份"
summary: "对象、块与文件存储，S3 存储类和生命周期规则如何权衡成本与访问速度，以及混合存储与备份选项。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 律所机房撤场与十年留存计划
一家即将撤除机房的律师事务所需要四类存储模式以及集中备份：（1）扫描合同在前 30 天频繁查阅、第 2 至 12 个月很少打开、随后归档保存 10 年；（2）供 EC2 文档数据库使用的持久低延迟磁盘；（3）保留 Active Directory SMB 权限的 Windows 共享盘；（4）在慢速 WAN 链路上提供本地分支机构缓存。合理映射对象、块、文件、混合与备份服务，即可让存储兼顾持久性与经济性。
:::

## AWS 上的对象、块与文件存储

| 存储类别 | AWS 服务 | 协议 / 挂载方式 | 持久性与 Multi-AZ 范围 | 律所匹配场景 |
|---|---|---|---|---|
| **对象（Object）** | **Amazon S3** | HTTPS API（扁平存储桶 + 对象键） | 跨多 AZ 超高持久性（One Zone 类除外） | 扫描合同、备份、数据湖、静态站点 |
| **块（持久）** | **Amazon EBS** | 单 AZ 卷挂载至同 AZ 的 EC2 | 跨 EC2 启停持久保留；快照可复制到其他 Region | EC2 文档数据库磁盘（`gp3` SSD） |
| **块（临时）** | **EC2 Instance Store** | 物理附着宿主机 NVMe/SSD | **临时**：停止或终止即丢失数据 | 仅用于临时工作空间与可丢弃缓存 |
| **文件（Linux NFS）** | **Amazon EFS** | 无服务器弹性 **NFS** 文件系统 | 可被跨多 AZ 的大量 Linux 实例同时挂载 | 共享 Linux Web/应用内容 |
| **文件（Windows / 专用）** | **Amazon FSx** | **FSx for Windows File Server（SMB + AD）**、FSx for Lustre（HPC）、NetApp ONTAP、OpenZFS | 托管 Multi-AZ 文件系统 | 保留原生 AD NTFS 权限的 Windows 共享盘 |
| **混合缓存** | **AWS Storage Gateway** | **Amazon S3 File Gateway** 将 S3 暴露为本地 SMB/NFS 共享并缓存热点文件 | 连接本地办公点与 S3 | 低带宽分支机构 |
| **集中备份** | **AWS Backup** | 覆盖 EBS、EFS、FSx、RDS、DynamoDB 与 S3 的标签驱动**备份计划**和保管库 | 自动跨 Region / 跨账号恢复点 | 按 `backup=daily` 标签每日自动备份 |

评估故障转移时，请区分单 AZ EBS 与 [EBS Multi-AZ 卷](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html)。受支持的 `gp3` 与 `io2` Multi-AZ 卷会同步复制到同一 Region 第二个可用区的备用副本，故障转移前备用副本不承载读写。

## 选择合适的 Amazon S3 存储类

| S3 存储类 | 访问模式 | 检索速度 | 核心考试区分点 |
|---|---|---|---|
| **S3 Standard** | 频繁访问的活跃数据 | 毫秒级（无检索费） | 热门扫描件默认选项（0 至 30 天） |
| **S3 Intelligent-Tiering** | **未知或变化**的访问模式 | 毫秒级（自动迁移层级） | 小额监控费；零检索费；自动优化成本 |
| **S3 Standard-IA** | 低频访问但需即时读取 | 毫秒级（按 GB 收检索费） | 多 AZ 低频数据（30 至 365 天） |
| **S3 One Zone-IA** | 低频且**可重新生成**的数据 | 毫秒级 | 仅存放在**单个 AZ**（成本更低，AZ 故障会丢失） |
| **S3 Express One Zone** | 单 AZ 超低延迟热点数据 | 个位数毫秒 | 最高性能的 S3 存储类 |
| **S3 Glacier Instant Retrieval** | 约每季度读取一次但需**即时**取回的归档 | 毫秒级 | 归档价格兼顾即时访问 |
| **S3 Glacier Flexible Retrieval** | 很少读取的归档 | **分钟至小时** | 均衡的低成本归档 |
| **S3 Glacier Deep Archive** | 7 至 10 年长期合规归档 | **小时级**（标准约 12 小时） | **成本最低的 S3 存储类** |

## 用 S3 Lifecycle 规则自动化合同归档

**S3 Lifecycle** 规则可根据过滤器与对象年龄自动转换存储类或执行过期删除。如需强制防删除保护，请评估 [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html)。

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## 在不修改存储桶的情况下读取存储控制

以下两步本地练习使用 AWS CLI v2 只读命令核查版本控制与生命周期规则。存储桶名称与输出均为模拟训练 fixture，不会发送任何 AWS 请求。

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "检查版本控制与生命周期证据",
  "prompt": "先检查训练归档存储桶的版本控制状态，再检查其生命周期转换规则。切勿写入、删除或更改存储桶配置。",
  "trademark": "基于 AWS CLI 文档的本地说明性 AWS CLI fixture。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell 只读存储检查",
  "envBadge": "本地模拟 fixture",
  "welcome": "训练归档 fixture。存储桶：oca-training-archive-example。此模拟不发送 AWS 请求且不修改存储桶状态。",
  "helpText": "里程碑 1 读取版本控制状态；里程碑 2 读取生命周期规则。转换规则不能证明备份或恢复已通过测试。",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "里程碑 1：获取该准确训练存储桶的版本控制 Status。",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "模拟响应显示版本控制已启用。这可以在覆盖时保留旧对象版本，但不能证明已测试恢复或存在独立备份。",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "本工单要求只读证据，请勿修改存储桶的版本控制配置。"
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "请保持提示中准确的训练存储桶、状态投影与 Region。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "版本控制是当前第一个里程碑，请先读取其状态再检查生命周期规则。"
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "里程碑 2：核对版本控制后，列出同一存储桶已配置的生命周期规则 ID、状态、前缀及转换详情。",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "模拟规则作用于 logs/ 前缀并在 90 天后转换匹配对象。变更前请确认前缀与周期与获批留存政策一致。",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "版本控制读取已完成，请继续执行同一存储桶的生命周期读取。"
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "本练习是检查而非配置变更，请使用 get 操作读取当前规则。"
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "请保持准确的存储桶、前缀投影与输出格式以对照工单核验规则。"
        }
      ]
    }
  ]
}
```

请记住：已启用的 `GLACIER` 转换规则不等同于完成的备份作业。Lifecycle 管理存储类转换与过期；AWS Backup 管理集中备份计划与恢复点。生产环境启用过期删除前务必确认 legal hold 与前缀范围，并只在隔离位置开展恢复演练。

:::predict 先预测再查看：团队需要一套可供 15 台 **Windows** EC2 实例通过 **SMB** 与 **Active Directory 权限**同时挂载的共享文件系统，以及一个适用于访问模式**完全不可预测**数据的 S3 存储类。请写出两项准确的 AWS 服务名。
**1. Amazon FSx for Windows File Server**（具备原生 Active Directory 集成的托管 SMB 文件共享；**Amazon EFS** 仅面向 Linux NFS）。**2. Amazon S3 Intelligent-Tiering**（随访问模式变化自动在层级间迁移对象）。
:::

:::warning AWS 存储常见考试陷阱
- **将持久数据存入 EC2 Instance Store**：Instance Store 为临时存储，停机或终止即丢失；持久块盘请用 **Amazon EBS**。
- **为 Windows SMB 共享选择 EFS**：EFS 仅支持 Linux NFS；Windows SMB/AD 共享请用 **Amazon FSx for Windows File Server**。
- **把不可替代的数据放进 S3 One Zone-IA**：One Zone-IA 仅位于单个可用区，仅适合易重新生成的数据。
- **期待 Glacier Deep Archive 毫秒级读取**：Deep Archive 恢复需数小时；需要即时读取的归档请选 **S3 Glacier Instant Retrieval**。
:::

:::exam-lens CLF-C02 第 3 域（clf-3.6）检查点
- 区分 S3 对象存储、EBS 持久块存储、EC2 Instance Store 临时存储以及 Amazon EFS 与 Amazon FSx for Windows File Server 共享文件系统。
- 熟记 **S3 存储类**：**Intelligent-Tiering**（未知/变化）、**One Zone-IA**（可重建）、**Glacier Instant**（毫秒归档）、**Glacier Flexible**（分钟至小时）和 **Glacier Deep Archive**（最低成本，小时级）。
- 掌握 **S3 Lifecycle**（转换 + 过期）、**AWS Storage Gateway / S3 File Gateway**（本地到 S3 的混合缓存）和 **AWS Backup**（跨服务集中备份计划）。
:::
