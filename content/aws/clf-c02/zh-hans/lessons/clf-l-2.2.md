---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: zh-hans
title: "安全、治理与合规：Artifact、加密、CloudTrail 与 Config"
summary: "从何处获取 AWS 合规报告、如何使用 AWS KMS 保护传输中与静态数据，以及哪些服务记录操作活动、配置变更和审计证据。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief 年度 PCI DSS 评估清单
一家正在筹备 PCI DSS 审计的支付处理商必须快速交付三项材料：（1）AWS 底层基础设施符合 PCI DSS 的独立证明，（2）已存储银行卡数据由客户受控密钥加密的证明，以及（3）显示上月 14 日*谁*打开了 Security Group 端口以及该安全组前后配置变化的时间线。每个问题都准确对应一项专用的 AWS 治理服务。
:::

## 将合规、加密与审计服务匹配到准确问题

| 审计或治理问题 | AWS 服务 | 核心考试要点 |
|---|---|---|
| *“我在哪里下载 AWS 的 SOC、ISO 或 PCI DSS 审计报告并签署 BAA？”* | **AWS Artifact** | **免费**自助按需下载 AWS 安全与合规文档及协议（仅证明 **AWS 侧**责任） |
| *“如何创建并控制用于加密 S3、EBS 和 RDS 静态数据的密钥？”* | **AWS KMS** | 硬件支持的密钥管理（**AWS owned**、**AWS managed** 或 **Customer managed keys**，支持自定义密钥策略和轮换；明文密钥永不离开 KMS） |
| *“谁在何时、从哪个 IP 发起了 `AuthorizeSecurityGroupIngress` API 调用？”* | **AWS CloudTrail** | 记录 API/控制台/CLI/SDK 活动；**Event History** 免费保留 **90 天**；创建写入 S3 的 **organization trail**（或 CloudTrail Lake）实现长期保留 |
| *“Security Group `sg-0a1b` 修改前后是什么样？是否违反我们的规则？”* | **AWS Config** | 记录资源**配置历史**；**Config rules** 与 **Conformance Packs** 持续评估合规状态 |
| *“API 当前性能如何？是否需要呼叫运维人员？”* | **Amazon CloudWatch** | 运维**指标、日志与告警**（并非 API 审计历史） |
| *“如何持续收集证据并映射到 PCI DSS 或 HIPAA 框架？”* | **AWS Audit Manager** | 自动化持续收集审计证据并直接映射到合规框架 |
| *“如何在一个仪表板中聚合跨账号安全发现？”* | **AWS Security Hub** | 汇总 GuardDuty、Inspector、Macie 与标准检查的统一安全态势视图 |

在大规模多账号治理中，可将这些工具与 **AWS Organizations**（使用 **Service Control Policies / SCPs** 设置最大权限护栏）和 **AWS Control Tower**（自带预设护栏的自动化 landing zone）配合使用。

## 传输中加密、静态加密与 AWS KMS 密钥类型

- **传输中加密（In transit）**：在客户端、负载均衡器、AWS 端点和内部数据库之间强制使用 **TLS**。
- **静态加密（At rest）**：Amazon S3 默认加密新对象；将 EBS、RDS 和 S3 与 **AWS KMS** 搭配以实现集中密钥治理：
  - **AWS owned keys**：由 AWS 跨账号透明管理（无可见性和额外费用）。
  - **AWS managed keys**：在您账号中为特定 AWS 服务创建（可查看可审计，策略由 AWS 管理）。
  - **Customer managed keys**：客户完全掌控**密钥策略**、轮换计划、启用/禁用以及 CloudTrail 使用日志（适合 PCI DSS 证据）。

## 审计调查期间查询 API 变更

审计需要两份独立记录：CloudTrail 显示 API 操作和调用者（完整记录还可能包含源 IP）；AWS Config 显示已记录的资源配置和适用规则的评估结果。请在归因变更前于同一 Region 和时间窗口内交叉比对两份记录。

:::predict 先预测再查看：审计师需要过去六个月内某个 EC2 Security Group 的配置历史记录，并评估 EBS 卷是否满足账号加密规则。哪一项 AWS 服务可以同时满足这两项需求？
**AWS Config。** 其记录器需已覆盖相关资源、Region 和时间段。配置历史展示捕获的资源状态，已配置规则评估 EBS 加密情况。若审计师还需确认是谁调用了 API，请使用 CloudTrail。
:::

:::warning 合规与审计考试陷阱
- **将 AWS Artifact 当作自有应用合规的证明**：Artifact 仅覆盖 **AWS 托管基础设施**；同时也要检查各项合规项目的 *Services in Scope* 清单。
- **混淆 CloudTrail、Config 与 CloudWatch**：**CloudTrail = 谁做了什么（API 审计）**；**Config = 当时长什么样及规则合规**；**CloudWatch = 性能指标、日志与告警**。
- **仅靠 CloudTrail Event History 做一年期审计**：Event History 只保留 **90 天**；必须配置写入 S3 的 **trail** 才能支持多年留存。
:::

:::exam-lens CLF-C02 第 2 域（clf-2.2）检查点
- 牢记 **AWS Artifact**（免费按需合规报告与协议）和 **AWS Audit Manager**（持续合规框架证据收集）。
- 区分 **CloudTrail**（API 活动审计、90 天 Event History 对比 S3 trail）、**AWS Config**（配置时间线与合规规则）和 **CloudWatch**（运维指标/日志/告警）。
- 牢记使用 **AWS KMS** 创建和管理加密密钥（**AWS owned**、**AWS managed**、**Customer managed**），以及使用 TLS 实现传输中加密。
:::


## 将审计活动证据与配置评估区分开

审计师围绕 Security Group `sg-0a1b` 提出了两个不同问题：是谁调用了修改 API，以及修改前后资源配置是什么样。CloudTrail 是活动记录，管理事件可展示时间、操作者、源地址、API 操作和请求细节。AWS Config 负责配置历史与规则评估，可将资源标记为 `COMPLIANT` 或 `NON_COMPLIANT`，但自身不能直接指认是谁执行了变更。请在两个证据源之间对齐时间、资源 ID 与 Region。

CloudTrail Event history 无需创建 trail 即可查看单个 Region 内最多 90 天的管理事件，但不会包含 S3 对象级数据事件。因此六个月的审计调查无法仅靠当前 Event history 完成，必须事前配置满足留存期限和事件类型的 trail 或 event data store，因为日志不会回溯收集。

AWS Config 证据同样有前提条件：记录器必须已针对相关资源类型和 Region 开启。若未记录该安全组，可能不存在完整历史。同时，加密与治理证据相互独立：创建 KMS 密钥不会自动加密每个存储桶、卷或数据库，必须核查资源的实际加密设置及密钥策略。使用客户托管密钥时，也需避免误禁用或误删除仍在保护生产数据的密钥。

### 仅读取工单所需的证据

以下命令检索单个 Security Group 最近的 CloudTrail 管理活动和 Config 记录历史，不会更改任何 AWS 资源。对于六个月期审计，请改查此前已配置长期留存的 trail 或 event data store。

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

示例日期为虚构审计窗口，请在获批账号中替换为真实时间范围与资源 ID。若事件查询为空，先核对 Region、事件名、时间范围和 90 天限制；若 Config 提示资源未被记录，切勿声称历史完整无误。请将客户账号标识妥善保存于受保护的审计存储中。
