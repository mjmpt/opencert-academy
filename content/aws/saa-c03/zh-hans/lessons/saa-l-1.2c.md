---
id: saa-l-1.2c
exam: saa-c03
lang: zh-hans
title: "威胁检测与治理服务：GuardDuty、Macie、Inspector、Security Hub、Config 与 CloudTrail"
summary: "选择用于检测威胁、发现敏感数据、扫描漏洞和记录活动的 AWS 安全服务。"
---

## 场景

一家物流公司收到客户发来的告警：其账户中的一台 EC2 实例正在连接已知的加密货币矿池，而一周以来无人察觉。安全负责人还发现，一个 S3 存储桶里存放着包含身份证号码的客户电子表格，多个 AMI 运行着存在漏洞的软件包，而且没人能查清上个月究竟是谁删除了一个安全组。该团队有预算使用托管服务，但没有精力自建检测流水线。

## 核心知识

考试通常会按应用场景描述各类安全服务。最可靠的区分方法是看每项服务各自回答什么问题。

| 问题 | 服务 |
|---|---|
| 当前是否有人正在攻击或滥用我的账户或工作负载？ | Amazon GuardDuty |
| S3 中的敏感数据存放在哪里？ | Amazon Macie |
| 我的实例、容器镜像和 Lambda 函数是否存在漏洞？ | Amazon Inspector |
| 跨账户和跨服务的整体安全态势如何？ | AWS Security Hub |
| 谁在何时从何处调用了哪个 API？ | AWS CloudTrail |
| 我的资源配置是什么，是否偏离了合规规则？ | AWS Config |
| 某条安全发现是如何引起的，影响了多大范围？ | Amazon Detective |

### Amazon GuardDuty

GuardDuty 是一项托管威胁检测服务。它分析 CloudTrail 管理事件与数据事件、VPC 流日志、DNS 查询日志；启用可选保护计划后，还可分析 S3 数据事件、EKS 审计日志与运行时活动、RDS 登录活动、Lambda 网络活动以及 EBS 卷或 S3 对象中的恶意软件。它结合威胁情报源和机器学习生成带有严重性等级的发现。对于基础数据源，您无需安装代理，也无需自行启用日志。在组织中，可由一个委派管理员账户为所有成员账户启用 GuardDuty。安全发现可触发 EventBridge 规则，进而调用 Lambda 或 Systems Manager 隔离实例。

### Amazon Macie

Macie 用于发现和保护 Amazon S3 中的敏感数据。它会对存储桶进行清点，标记公开或未加密的存储桶，并运行使用托管数据标识符（例如信用卡号和身份证号）及自定义标识符的发现作业。结果会生成安全发现并发送至 Security Hub 和 EventBridge。当需求是“在 S3 中查找个人身份信息”时，请选择 Macie。

### Amazon Inspector

Inspector 扫描 Amazon EC2 实例、Amazon ECR 中的容器镜像以及 AWS Lambda 函数中的软件漏洞和意外网络暴露。它会持续运行，并在发布新漏洞或工作负载发生变化时自动重新扫描。发现结果包含基于可利用性和暴露程度的风险评分。EC2 扫描使用 Systems Manager 代理，对未安装代理的实例则支持无代理扫描方式。

### AWS Security Hub

Security Hub 汇总来自 GuardDuty、Inspector、Macie、Firewall Manager、IAM Access Analyzer 及合作伙伴产品的安全发现，将其规范化为标准格式，并对照 AWS 基础安全最佳实践和 CIS AWS Foundations Benchmark 等标准执行自动化检查。它提供安全评分，并作为跨账户和跨区域查看安全趋势的统一入口。

### AWS CloudTrail

CloudTrail 将 API 调用和控制台操作记录为事件。**管理事件**（控制平面操作，例如 `CreateBucket`）默认记录在 90 天的事件历史记录中。**数据事件**（例如 S3 `GetObject` 和 Lambda `Invoke`）会产生额外费用且必须手动启用。**跟踪（trail）**可将事件投递至 S3（也可选择投递至 CloudWatch Logs），并可覆盖所有区域以及整个组织。请开启日志文件验证以检测篡改，使用 KMS 加密，并将日志发送到访问受限的独立日志归档账户。CloudTrail Lake 支持对事件执行 SQL 查询。

### AWS Config

Config 记录受支持资源的配置更改并保留变更历史。**Config 规则**对照预期设置评估资源（例如“S3 存储桶必须启用加密”或“安全组不得在 22 端口上允许 0.0.0.0/0”）。**修复操作**使用 Systems Manager Automation 文档自动修复不合规资源。**合规性包（Conformance packs）**将多条规则打包管理，聚合器则从多个账户收集数据。

### 同一家族中的其他服务

- **Amazon Detective** 基于 CloudTrail、VPC 流日志和 GuardDuty 发现构建关系图谱，用于调查根本原因。
- **IAM Access Analyzer** 查找在信任区域之外共享的资源以及未使用的访问权限。
- **AWS Systems Manager Patch Manager** 负责应用补丁。Inspector 发现漏洞，Patch Manager 修复漏洞。
- **Amazon Security Lake** 在您的账户中以标准格式（OCSF）集中存储安全数据。

## 实践运作方式

基于托管服务构建的挖矿事件响应方案：

1. 通过组织的委派管理员在所有账户和区域中启用 GuardDuty。控制台中会出现诸如 `CryptoCurrency:EC2/BitcoinTool.B!DNS` 的安全发现。
2. 创建一条匹配高严重性 GuardDuty 发现的 EventBridge 规则。
3. 将目标指向一个 Lambda 函数（或 SSM Automation），把该实例的安全组替换为隔离安全组、为卷创建快照并为其打标签。
4. 在存放电子表格的存储桶上启用 Macie 并运行发现作业，随后通过加密和收紧策略修复存储桶。
5. 为 EC2 和 ECR 启用 Inspector，根据发现结果排定打补丁优先级并构建新的黄金 AMI。
6. 在 CloudTrail 事件历史记录中检索 `DeleteSecurityGroup`，查看 `userIdentity` 以确认操作人。
7. 使用 Config 查看安全组在变更前的配置状态，并添加一条规则对开放 SSH 进行告警。

匹配严重性 7 及以上 GuardDuty 发现的 EventBridge 事件模式：

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

从 CLI 查询事件：

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## 常见误区

- **用 GuardDuty 查找敏感数据。** 这是 Macie 的职责，GuardDuty 负责发现威胁。
- **指望 CloudTrail 直接告警。** 它只负责记录。请将其与 CloudWatch 指标筛选器、EventBridge 或 GuardDuty 配合使用。
- **保持数据事件关闭。** 管理事件无法显示是谁读取了某个 S3 对象。
- **把跟踪日志留在攻击者也能访问的同一账户中。** 应将日志发送到锁定隔离的日志归档账户。
- **混淆 Config 与 CloudTrail。** CloudTrail 记录谁做了什么；Config 记录资源当前配置是什么以及是否合规。
- **仅在单个区域启用安全服务。** 威胁同样会出现在未使用的区域中。

## 考试重点

- 将具体需求准确映射到 GuardDuty、Macie、Inspector、Security Hub、Detective、Config 或 CloudTrail。
- 使用 EventBridge、Lambda 和 Systems Manager 设计自动化修复流程。
- 利用组织级功能跨账户集中收集日志与安全发现。
- 通过日志文件验证、KMS 加密和独立账户保护审计日志。
- 选择 Config 规则检测合规性漂移，选择 CloudTrail 进行 API 审计。

## 总结

- GuardDuty 基于日志和情报源检测威胁，Macie 在 S3 中查找敏感数据，Inspector 扫描漏洞。
- Security Hub 聚合安全发现并对照标准检查；Detective 协助根因调查。
- CloudTrail 记录 API 活动：管理事件默认包含在事件历史中，数据事件需主动启用。
- Config 跟踪资源状态并评估规则，还可配合修复操作。
- EventBridge 将安全发现连接到自动化响应。
- 通过组织在所有账户和区域中启用这些服务。
