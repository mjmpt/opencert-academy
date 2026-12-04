---
id: saa-l-1.3c
exam: saa-c03
lang: zh-hans
title: "数据保护、治理与恢复：S3 控制、Object Lock、Backup 与合规性"
summary: "应用数据访问、保留、分类、备份和复制控制，以满足合规性与恢复要求。"
---

## 场景

一家区域性银行必须将贷款记录原封不动地保留七年，证明包括管理员在内的任何人都未曾篡改，能够在发生错误更新后将数据库恢复到过去 35 天内的任意时间点，并在第二个区域保留一份关键数据副本。该银行还需要向自己的审计人员提供 AWS 发布的关于其自身控制措施的合规报告。该架构设计必须将保留规则、访问控制与恢复能力结合起来。

## 核心知识

### 数据分类与治理

治理始于了解您所持有的数据。按敏感度（公开、内部、机密、受监管）对数据进行分类，并使用标签进行标注，以便策略能够随标签生效。Amazon Macie 可在 S3 中发现敏感数据。基于标签的访问控制 (ABAC) 允许 IAM 策略将主体标签与资源标签进行比较。AWS Lake Formation 为数据湖增加了列级和行级权限。AWS Organizations 标签策略可保持标签的一致性。AWS Config 和 Security Hub 会检查存储桶和卷是否已加密且未公开。

### 控制对 S3 数据的访问

S3 提供了多层共同评估的控制机制：

- 账户级和存储桶级的 **Block Public Access** 会覆盖公开 ACL 和策略。除非某个存储桶必须公开，否则请在所有账户中启用它。
- **存储桶策略**用于跨账户访问和条件访问（`aws:SourceVpce`、`aws:PrincipalOrgID`、`aws:SecureTransport`）。
- 将**对象所有权**设为“强制实施存储桶拥有者”会禁用 ACL，从而使策略成为唯一的访问控制方式。
- **接入点**为共享存储桶上的每个应用程序提供各自的名称和策略。
- **预签名 URL** 提供对单个对象的限时访问权限。
- **MFA Delete**（配合版本控制）要求使用 MFA 才能删除版本或更改版本控制状态。

### 保留与不可变性

**S3 Versioning** 会保留对象的每个版本，因此可以撤消覆盖或删除操作。删除操作会添加一个删除标记，而不是移除数据。**S3 Object Lock** 提供一次写入多次读取 (WORM) 保护，并在启用版本控制的存储桶上运行。它有两种保留模式：

| 模式 | 谁可以在到期前移除保护 | 典型用途 |
|---|---|---|
| 合规治理模式 (Governance) | 拥有特殊权限 (`s3:BypassGovernanceRetention`) 的用户 | 允许在必要时绕过的内部保留规则 |
| 合规模式 (Compliance) | 任何人都不能，包括根用户。保留期限不能缩短。 | 要求不可变性的法规 |

**合法保留**独立于保留期限。在被移除之前，它会阻止对象被删除，且没有到期日期。**S3 Glacier Vault Lock** 为 S3 Glacier 文件库提供类似的锁定功能。S3 **生命周期规则**用于移动和过期对象，以便在保留期结束时删除数据。

### 备份与复制

**AWS Backup** 是一项集中式服务，用于管理跨多种服务的备份策略：EC2 与 EBS、RDS 与 Aurora、DynamoDB、EFS、FSx、S3、DocumentDB、Neptune、Storage Gateway 等。**备份计划**定义调度、备份窗口、生命周期（向冷存储转换及过期）和复制规则。备份会存入**备份库**，备份库可以使用 **Vault Lock** (WORM) 进行锁定，并且可以跨区域和跨账户复制。AWS Backup 还通过 **Backup Audit Manager** 支持组织级策略与审计框架。

服务原生选项同样重要：

- **RDS 自动备份**在保留期（1 至 35 天）内提供时间点恢复，而**手动快照**会一直保留到被删除为止。
- **EBS 快照**是增量的，并在后台存储在 S3 中。Amazon Data Lifecycle Manager 可对其进行自动化管理。
- **DynamoDB** 提供按需备份以及针对过去 35 天的时间点恢复。
- **S3 复制**：跨区域复制 (CRR) 和同区域复制 (SRR) 会异步复制新对象，且要求源存储桶和目标存储桶都启用版本控制。现有对象可通过 Batch Replication 进行复制。Replication Time Control 为大多数对象的复制提供 15 分钟的目标。

### 满足合规性要求

AWS 采用责任共担模式：AWS 负责认证基础设施，而您必须配置自己的工作负载。**AWS Artifact** 是获取 AWS 合规报告（SOC、PCI、ISO）和协议的门户。**AWS Audit Manager** 用于为您的自身控制措施收集证据。**Config 合规包**与 Security Hub 标准用于检查配置情况。区域选择以及限制可用区域的服务控制策略有助于满足数据驻留要求。

## 实践运作方式

面向该银行的设计方案：

1. 在创建存储桶时即启用版本控制和 Object Lock。在合规模式下设置七年的默认保留期。
2. 开启 Block Public Access、强制实施存储桶拥有者所有权，以及使用客户托管密钥的 SSE-KMS 加密。
3. 配置向第二个区域中存储桶的 CRR，并在该区域使用副本密钥。
4. 添加生命周期规则，在 90 天后将对象移至 S3 Glacier Flexible Retrieval，并在保留期结束后使当前版本过期。
5. 为 RDS 数据库创建 AWS Backup 计划：每日备份并保留 35 天，复制到另一个区域的备份库，并锁定该备份库。
6. 从 AWS Artifact 下载 AWS SOC 和 PCI 报告以提供给审计人员，并在 Audit Manager 中映射银行自身的控制措施。

可以通过 CLI 设置默认保留期：

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

针对错误更新的时间点恢复：

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## 常见误区

- **当监管机构要求不可变性时却选择了治理模式。** 只有合规模式才是任何人都无法绕过的模式。
- **未经规划就在存储桶创建后启用 Object Lock。** 它需要版本控制，您应当在加载数据之前就进行规划。
- **指望复制功能会自动复制删除操作或现有对象。** 现有对象需要 Batch Replication，且默认情况下不会复制删除标记。
- **仅将备份保留在同一账户和同一区域中。** 账户遭到入侵或发生区域性事件时，备份也会一并受损。请跨账户和跨区域复制备份。
- **混淆 Artifact 与 Audit Manager。** Artifact 提供的是 AWS 的报告，而 Audit Manager 收集的是您自己的证据。
- **依赖 ACL。** 请通过“强制实施存储桶拥有者”禁用 ACL，并改用策略。

## 考试重点

- 根据保留要求选择 Object Lock 模式、合法保留和 Vault Lock。
- 结合使用版本控制、MFA Delete 和复制来防止数据被删除。
- 需要集中式、基于策略的备份时选择 AWS Backup，需要时间点恢复时使用服务原生功能。
- 使用 Artifact 获取 AWS 合规文档，使用 Macie、Config 和 Lake Formation 进行治理。
- 设计跨区域和跨账户副本以实现恢复。

## 总结

- 对数据进行分类并添加标签，然后通过策略、Block Public Access 和标签强制执行访问控制。
- 版本控制可防止覆盖和删除。Object Lock 在治理模式或合规模式下提供 WORM 保留。
- AWS Backup 可集中管理备份计划、备份库、跨区域复制以及 Vault Lock。
- S3 复制需要启用版本控制，默认仅覆盖新对象。
- RDS 和 DynamoDB 提供最长 35 天的时间点恢复。
- Artifact 提供 AWS 合规报告，Audit Manager 为您的控制措施收集证据。
