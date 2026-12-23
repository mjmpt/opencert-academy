---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: zh-hans
title: "数据保护、治理与恢复: S3 控制、Object Lock、Backup 与合规性"
summary: "应用数据访问、保留、分类、备份和复制控制以满足合规与恢复要求。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## 场景

一家区域性银行必须将贷款记录原封不动地保留七年，证明包括管理员在内的任何人都未篡改，在误更新后能将数据库恢复到过去 35 天内的任意时间点，并在第二个区域保留关键数据副本。它还需要 AWS 发布的关于自身控制的合规报告以供银行审计员审查。设计必须将保留规则、访问控制和恢复连接起来。

## 核心知识

### 数据分类与治理

治理始于了解您持有的数据。按敏感度（公开、内部、机密、受监管）分类数据，并用标签标注以便策略跟随标签生效。Amazon Macie 可发现 S3 中的敏感数据。基于标签的访问控制（ABAC）允许 IAM 策略将主体标签与资源标签进行比较。AWS Lake Formation 为数据湖提供列级和行级权限。AWS Organizations 标签策略保持标签一致。AWS Config 与 Security Hub 检查存储桶和卷是否已加密且非公开。

### 控制对 S3 数据的访问

S3 提供多层一起评估的控制：

- 账户与存储桶级的 **Block Public Access** 会覆盖公开 ACL 和策略。除非存储桶必须公开，否则应在所有账户启用。
- 用于跨账户和条件访问的**存储桶策略**（`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:SecureTransport`）。
- 将 **Object Ownership** 设为 "bucket owner enforced" 可禁用 ACL，使策略成为唯一访问控制手段。
- **Access points** 为共享存储桶上的每个应用提供独立名称和策略。
- **预签名 URL** 为单个对象提供限时访问。
- **MFA Delete**（配合版本控制）要求删除版本或更改版本控制时使用 MFA。

### 保留与不可变性

**S3 Versioning** 保留对象的每个版本，因此可以撤销覆盖或删除。删除会添加删除标记而不是真正移除数据。**S3 Object Lock** 在启用版本控制的存储桶上提供 WORM（一次写入多次读取）保护，具有两种保留模式：

| 模式 | 谁能在结束前移除保护 | 典型用途 |
|---|---|---|
| Governance | 拥有特殊权限（`s3:BypassGovernanceRetention`）的用户 | 允许例外的内部保留规则 |
| Compliance | 包括根用户在内的任何人都不能。保留期不可缩短。 | 要求不可变性的法规 |

**合法保留（legal hold）**独立于保留期。它在被移除前会阻止删除，且没有过期日期。**S3 Glacier Vault Lock** 为 S3 Glacier 文件库提供类似锁定。S3 **生命周期规则**可转换对象并使符合条件的版本过期。使当前版本过期可能创建删除标记。受保护版本在保留期和任何合法保留允许删除前，仍可通过版本 ID 恢复。

### 备份与复制

**AWS Backup** 是跨多项服务的集中备份策略服务：EC2 与 EBS、RDS 与 Aurora、DynamoDB、EFS、FSx、S3、DocumentDB、Neptune、Storage Gateway 等。**备份计划**定义调度、窗口、生命周期（转换到冷存储与过期）和复制规则。备份进入**备份文件库（backup vault）**，可用 **Vault Lock**（WORM）锁定并跨区域和跨账户复制。通过 **Backup Audit Manager** 支持全组织策略与审计框架。

服务原生选项同样重要：

- **RDS 自动备份**在保留期（1 至 35 天）内提供时间点恢复，**手动快照**则会保留至被删除。
- **EBS 快照**为增量快照并在后台存放在 S3 中。Amazon Data Lifecycle Manager 可自动管理它们。
- **DynamoDB** 提供按需备份和可配置的 1 至 35 天时间点恢复。
- **S3 复制**：CRR（Cross-Region Replication）与 SRR（Same-Region Replication）异步复制新对象，要求两个存储桶均启用版本控制。现有对象需使用 Batch Replication 复制。Replication Time Control 为大多数对象提供 15 分钟复制目标。

### 满足合规要求

AWS 采用责任共担模型：AWS 认证基础设施，您负责配置工作负载。**AWS Artifact** 是获取 AWS 合规报告（SOC、PCI、ISO）与协议的门户。**AWS Audit Manager** 为您自身的控制收集证据。**Config 一致性包**与 Security Hub 标准用于检查配置。区域选择和限制区域的 SCP 有助于满足数据驻留要求。

## 实践操作

面向该银行的设计：

1. 在新的通用存储桶上启用版本控制和 Object Lock，或针对现有存储桶评估文档化步骤。在 Compliance 模式下设置七年默认保留期。
2. 启用 Block Public Access、bucket-owner-enforced 所有权以及使用客户托管密钥的 SSE-KMS。
3. 配置前往第二个区域存储桶的 CRR，并在该区域准备副本密钥。
4. 配置 90 天后的生命周期转换，并单独定义非当前版本过期规则。验证保留版本与合法保留能在生命周期策略后继续保留。
5. 对受支持的源数据库使用保留 35 天的持续备份。添加每日快照备份规则并将其复制到恢复区域的已锁定文件库。将该副本视为独立恢复点。
6. 为审计员从 AWS Artifact 下载 AWS SOC 与 PCI 报告，并在 Audit Manager 中映射银行自身的控制。

以下示例改编自 AWS CLI `get-object-lock-configuration` 示例。请使用已启用 Object Lock 且启用版本控制的通用培训存储桶，并提供真实账户 ID。该命令仅显示存储桶默认值，不更改保留期或访问单个对象。

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

对于银行配置，预期输出为 `Enabled`、`COMPLIANCE` 和 `7`。如果缺少默认字段，审查者必须调查存储桶规则。由于显式版本级设置可能优先，请单独检查单个对象版本。仅在核实法规、用短期数据完成测试并确认整个保留期内谁控制副本加密密钥后，才批准强制变更。

在恢复演练中，记录所选时间戳、实际完成时间和第一条已知正常事务。如果复制的快照来自 01:00 而误更新发生在 14:00，当源可用时使用源持续备份恢复至 14:00 前的有效时间点。如果源区域不可用，01:00 的副本对应不同的恢复点。请测试两条恢复路径并分别记录实测结果。

## 常见误区

- **法规要求不可变性时却选择了 Governance 模式。** 无人可绕过的是 Compliance 模式。
- **在未规划的情况下于存储桶创建后启用 Object Lock。** 它需要版本控制，应在加载数据前规划。
- **指望复制会自动复制删除操作或现有对象。** 现有对象需要 Batch Replication，且删除标记默认不会复制。
- **只在相同账户和区域保存备份。** 账户受损或区域事件也会波及备份。请执行跨账户和跨区域复制。
- **混淆 Artifact 与 Audit Manager。** Artifact 提供 AWS 的报告，Audit Manager 收集您的证据。
- **依赖 ACL。** 使用 bucket owner enforced 禁用它们并改用策略。

## 考试重点

- 根据保留要求选择 Object Lock 模式、合法保留与 Vault Lock。
- 结合版本控制、MFA Delete 和复制防止删除。
- 集中策略备份选 AWS Backup，时间点恢复选原生功能。
- AWS 合规文档用 Artifact，治理用 Macie、Config 和 Lake Formation。
- 为恢复设计跨区域和跨账户副本。

## 总结

- 对数据分类和打标签，然后通过策略、Block Public Access 和标签强制访问控制。
- 版本控制防止覆盖和删除，Object Lock 在 Governance 或 Compliance 模式下提供 WORM 保留。
- AWS Backup 集中管理备份计划、文件库、跨区域复制与 Vault Lock。
- S3 复制需要版本控制，默认仅覆盖新对象。
- RDS 和 DynamoDB 提供最长 35 天的时间点恢复。
- Artifact 提供 AWS 合规报告，Audit Manager 收集您自身控制的证据。
