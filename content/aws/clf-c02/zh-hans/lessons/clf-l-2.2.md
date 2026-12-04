---
id: clf-l-2.2
exam: clf-c02
lang: zh-hans
title: "安全、治理与合规：Artifact、加密、CloudTrail 与 Config"
summary: "从何处获取 AWS 合规报告、如何使用 AWS KMS 对传输中与静态数据加密，以及哪些服务用于记录活动、配置与审计证据。"
---

## 场景

一家支付公司正在准备年度 PCI DSS 评估。评估员发来一份包含三项内容的清单。第一，证明 AWS 自身针对公司所使用的基础设施符合 PCI DSS 要求。第二，证明存储的银行卡数据已加密且密钥由公司掌控。第三，提供上个月 14 日是谁修改了支付 API 前端安全组的记录，以及修改前后该安全组的配置。合规经理将清单转发给云团队并附言：“告诉我哪项 AWS 服务能提供每项答案，并把它配置好，让明年只需一个下午就能完成准备。”

## 核心知识

### 合规文档：AWS Artifact

**AWS Artifact** 提供 AWS 安全与合规文档的按需下载，例如 ISO 认证、PCI DSS 证明和 SOC 报告。这些是由独立审计机构出具的关于 AWS 运行控制措施的报告。您也可以在 Artifact 中为账户或组织查看并接受与 AWS 的协议，例如面向医疗数据的业务伙伴协议附录。Artifact 通过控制台访问，且免费使用。

Artifact 证明的是 **AWS** 负责的部分，不能证明您自己的配置符合合规要求。您仍需用自己的证据来证明客户侧合规，这再次体现了责任共担模型。

### 合规计划因服务而异

AWS 参与了许多合规计划，每个计划都会列出适用范围内的服务。在将受监管数据放入某项服务之前，请确认该服务是否列在该计划的适用范围内。适用于普通数据的服务在您所在的 Region 中可能尚未纳入特定合规框架。

### 传输中加密与静态加密

- **传输中加密**：客户端与 AWS 终端节点之间传输的数据使用 TLS。您在自身组件之间（例如从应用到数据库）也应使用 TLS。
- **静态加密**：大多数 AWS 存储和数据库服务都支持对磁盘上的数据进行加密，许多服务现已默认启用。例如，Amazon S3 会默认加密新上传的对象。

### AWS Key Management Service

**AWS KMS** 允许您创建和控制用于加密和签名数据的密钥。密钥由硬件安全模块保护，绝不会以明文形式离开 KMS。Amazon S3、Amazon EBS 和 Amazon RDS 等其他服务会调用 KMS 来保护其数据密钥。

| 密钥类型 | 管理方 | 典型用途 |
|---|---|---|
| **AWS owned keys** | AWS，跨多个账户共享使用 | 默认加密，您无需查看或管理密钥 |
| **AWS managed keys** | AWS，位于您的账户中，面向单项服务 | 您可在账户中查看和审计密钥的加密场景 |
| **Customer managed keys** | 您自己 | 自定义密钥策略、轮换设置以及随时禁用密钥 |

**密钥策略**决定谁可以使用和管理每个密钥。对评估员而言，Customer managed keys 证明公司掌控着银行卡数据密钥的访问权，且密钥的每次使用都会记录在 CloudTrail 中。

### 记录活动、配置与证据

多项服务分别回答不同的审计问题，应将它们作为一套组合来掌握。

| 服务 | 回答的问题 | 示例 |
|---|---|---|
| **AWS CloudTrail** | 谁在何时从何处执行了什么操作？ | 用户 dana 在 22:41 调用了 `AuthorizeSecurityGroupIngress` |
| **AWS Config** | 该资源随时间推移的配置状态是什么，是否符合我的规则？ | 修改前后的安全组配置，以及标记 22 端口对全球开放的规则 |
| **Amazon CloudWatch** | 系统性能如何，是否需要发出告警？ | 支付 API 的指标、日志和告警 |
| **AWS Audit Manager** | 如何收集证据并将其映射到合规框架？ | 持续收集 PCI DSS 控制措施的证据 |
| **AWS Security Hub** | 安全发现集中在哪里，对照标准得分如何？ | 跨账户安全发现的统一视图 |

### 深入了解 CloudTrail

CloudTrail 记录账户中的 API 活动：控制台操作、CLI 和 SDK 调用，以及 AWS 服务代表您发起的调用。控制台中的 **Event history** 可免费查看最近 90 天的管理事件。如需更长保留期，可创建一个 **trail** 将日志文件投递到 S3 存储桶，或使用 CloudTrail Lake 查询事件。

### 深入了解 Config

AWS Config 记录受支持资源的配置，并保留变更历史。**Config rules** 根据预期设置评估资源（例如“所有 EBS 卷均已加密”或“没有任何安全组允许从任意位置访问 SSH”），并将每个资源标记为合规或不合规。**Conformance packs** 将针对某一框架的规则打包在一起。

### 规模化治理

大型企业还会结合 **AWS Organizations** 及其服务控制策略在所有成员账户中禁止特定操作，并使用 **AWS Control Tower** 建立带有护栏的多账户治理环境。这些内容将在访问管理与账单课程中进一步展开。

## 实践运作方式

云团队逐项回复评估员，并为下一年度建立自动化流程。

```text
Item 1: AWS PCI DSS evidence
  Console: AWS Artifact > Reports > search "PCI"
  Download the current attestation, store it in the audit folder

Item 2: Encryption of stored card data
  S3 bucket card-vault: default encryption SSE-KMS, customer managed key
  RDS database payments: storage encrypted with the same key family
  Key policy: only the payments-app role may decrypt
  Evidence: key policy JSON, Config rule results, CloudTrail Decrypt events

Item 3: Security group change on the 14th
  CloudTrail: event AuthorizeSecurityGroupIngress, user, source IP, time
  Config: configuration timeline of sg-0a1b2c3d, before and after
```

### 在 CloudTrail 中查找变更

工程师通过 CLI 按事件名称查询记录：

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

结果会显示操作用户、时间、源 IP 以及请求参数，其中包括新增的端口和 CIDR 网段。

### 让明年的准备工作更轻松

1. 创建一个 **organization trail**，让所有账户都将 CloudTrail 日志发送到同一个受保护且长期保留的 S3 存储桶。
2. 在使用的每个账户和 Region 中开启 **AWS Config**，并为支付环境部署 Conformance pack。
3. 使用 PCI DSS 框架配置 **AWS Audit Manager** 评估，实现证据的持续自动收集。
4. 在审计运行手册中保留 Artifact 下载步骤，因为证明文件每年都会更新。

## 常见误区

- **用 CloudTrail 回答“资源当时配置是什么样”。** CloudTrail 记录的是 API 调用。Config 才记录最终的配置状态与合规状态。
- **以为 Artifact 能证明您自身合规。** 它只涵盖 AWS 侧控制。您自己的控制需要自行提供证据。
- **仅依赖 90 天的 Event history。** 审计通常需要一年或更长的日志；应创建投递到 S3 的 trail。
- **默认所有服务都纳入所有合规计划。** 务必检查对应框架的适用服务清单。
- **把 CloudWatch 当作审计日志。** CloudWatch 用于指标、日志和告警；CloudTrail 才是 API 操作记录。

## 考试重点

- 知道 AWS Artifact 按需提供 AWS 合规报告与协议。
- 区分 CloudTrail（谁做了什么）、Config（资源状态与规则）和 CloudWatch（性能与告警）。
- 描述传输中加密与静态加密，以及 AWS KMS 在密钥管理中的作用。
- 识别 AWS Audit Manager 用于持续收集并映射到合规框架的证据。
- 理解合规要求因服务与合规计划而异。

## 总结

- AWS Artifact 提供免费的 AWS 审计报告下载及协议签署。
- AWS KMS 创建并控制加密密钥；密钥策略决定谁能使用密钥。
- CloudTrail 记录 API 活动；Event history 保留 90 天，trail 可长期留存日志。
- AWS Config 记录配置历史并对照规则检查合规性。
- Audit Manager 为合规框架收集证据；Security Hub 汇总各类安全发现。
