---
id: clf-l-4.3
exam: clf-c02
lang: zh-hans
title: "技术资源与 AWS Support 计划"
summary: "了解当前的 AWS Support 计划、Trusted Advisor 与 AWS Health、合作伙伴与 AWS Marketplace、查找文档和社区解答的渠道，以及如何报告滥用行为。"
---

## 场景

一家零售连锁企业在 AWS 上运行其结账系统。上个月凌晨 3 点数据库出现故障，不得不等到早上才能处理，因为公司只有 Basic Support，无法联系 AWS 开立技术支持工单。门店损失了四个小时的银行卡支付交易。CTO 现在要求为生产环境提供全天候技术支持、在假日季前安排一名指定的 AWS 联系人进行架构评审、一种查看影响公司资源的 AWS 侧事件的方式，以及一份工程师在开立工单前应先查阅的清单。云经理接手了这项任务。

## 核心知识

### AWS Support 计划（当前阵容）

| 计划 | 主要功能 |
|---|---|
| **Basic** | 每个账户默认包含。账户与账单帮助、服务配额提升、文档、白皮书、AWS re:Post、核心 Trusted Advisor 检查、AWS Health Dashboard |
| **AWS Business Support+** | 7x24 小时技术支持，提供了解您环境的 AI 辅助帮助以及 AWS 工程师支持。完整的 Trusted Advisor 检查 |
| **AWS Enterprise Support** | 包含上述全部内容，外加一名指定的 **技术客户经理（TAM）**、业务关键工单的更快响应，以及包含 AWS Security Incident Response |
| **AWS Unified Operations** | 最高级别，面向任务关键型运营，提供最紧密的协作支持 |

AWS 已宣布旧版 **Developer**、**Business** 和 **Enterprise On-Ramp** 计划将于 2027 年 1 月 1 日停止提供。列出这些旧计划的旧版学习资料对新客户而言已经过时。

### 选择合适的计划

| 需求 | 满足要求的最低计划 |
|---|---|
| 仅限账单问题和配额提升 | Basic |
| 生产环境的 7x24 小时技术工单 | Business Support+ |
| 指定的 TAM 和主动架构评审 | Enterprise Support |
| 最紧密协作的任务关键型运营 | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** 会检查您的 AWS 环境，并在有机会节省资金、提高系统可用性和性能或帮助弥补安全漏洞时提出建议。检查类别包括成本优化、性能、安全性、容错性、服务限制（配额）和卓越运营。Basic 包含一组核心检查；Business Support+ 及以上计划可获得全部检查，并可通过 AWS Support API 使用。

### AWS Health

**AWS Health** 提供对您所用资源和 AWS 服务状态的持续可见性。**AWS Health Dashboard** 显示影响您账户的事件（例如某个可用区的中断、计划维护或需要执行的操作）以及常规服务状态。**AWS Health API** 允许您自动化响应，例如将事件发送到 Amazon EventBridge 并转发至聊天频道。

### 开立工单前查找答案

| 资源 | 提供的内容 |
|---|---|
| **AWS 文档**与**白皮书** | 每项服务的官方参考资料和架构指南 |
| **AWS Prescriptive Guidance** | 经过验证的迁移与架构策略、指南和模式 |
| **AWS Knowledge Center** | 最常见支持问题的解答 |
| **AWS re:Post** | 社区问答平台，有 AWS 专家参与回答 |
| **AWS 博客**与 **AWS Skill Builder** | 新闻动态、示例与培训 |

### 合作伙伴与 Marketplace

- **AWS Partner Network (APN)** 包括**系统集成商（system integrators）**（负责设计、迁移和运营工作负载的咨询合作伙伴）以及**独立软件供应商（ISVs）**（销售在 AWS 上运行或与 AWS 集成的软件）。合作伙伴可获得培训、认证及其他支持权益。
- **AWS Marketplace** 是一个经过精选的第三方软件、数据和服务的数字目录，您可以在 AWS 上查找、购买、部署和管理这些产品。费用会出现在您的 AWS 账单上，并提供成本管理、治理和授权管理工具。
- **AWS Professional Services** 和 **AWS 解决方案架构师（solutions architects）** 是 AWS 自有的专家团队，负责大型项目合作和设计指导。

### 报告滥用行为

如果 AWS 资源被用于滥用行为，例如垃圾邮件、端口扫描、拒绝服务攻击或非法内容，无论涉及的是您自己的资源还是其他客户的资源，都应向 **AWS Trust and Safety 团队**报告。

## 实践运作方式

云经理撰写了支持方案决策。

```text
需求                                     方案
结账系统的 7x24 小时技术支持             AWS Business Support+（最低要求）
架构评审的指定联系人                     AWS Enterprise Support（TAM）
影响我们资源的 AWS 侧事件                AWS Health Dashboard，事件发送至 EventBridge
成本、安全、配额的健康检查               Trusted Advisor，付费计划提供完整检查
决策：生产账户采用 Enterprise Support
```

### 凌晨 3 点开立工单

采用新计划后，值班工程师打开 **Support Center**，选择技术支持、对应服务（Amazon RDS）以及与生产影响匹配的严重级别。也可以通过 CLI 开立工单：

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

此命令使用的 AWS Support API 需要付费支持计划。

### 路由 AWS Health 事件

团队创建了一个 EventBridge 规则，匹配针对 RDS 和 EC2 的 AWS Health 事件，并将其发送到值班频道的 SNS 主题。当 AWS 计划对数据库主机进行维护时，团队可以提前几天看到通知，而不必等到故障发生。

### 工程师的首选排查清单

在开立工单之前，工程师会先查看 AWS Health Dashboard 是否存在 AWS 侧事件，然后在 Knowledge Center 和 AWS 文档中搜索错误信息，接着查看 re:Post。假日架构评审已与 TAM 预约，TAM 还会安排对 Trusted Advisor 建议的审查。

## 常见误区

- **指望在 Basic 上开立技术工单。** Basic 仅涵盖账户和账单帮助；技术支持需要付费计划。
- **指望在 Business Support+ 上获得 TAM。** 指定的 TAM 仅随 Enterprise Support 及以上计划提供。
- **使用旧计划名称。** Developer、Business 和 Enterprise On-Ramp 即将停止提供；请学习当前阵容。
- **混淆 Trusted Advisor 与 AWS Health。** Trusted Advisor 检查您的配置；AWS Health 报告影响您的 AWS 事件。
- **仅通过支持工单报告滥用。** 滥用报告应提交给 AWS Trust and Safety 团队。

## 考试重点

- 比较当前的 AWS Support 计划，并选出满足需求的最低计划。
- 了解 Trusted Advisor 检查的内容以及哪些计划可获得完整检查集。
- 识别用于查看影响您资源的事件的 AWS Health Dashboard 和 AWS Health API。
- 识别文档、Prescriptive Guidance、Knowledge Center 和 re:Post 作为自助资源。
- 解释 APN、系统集成商、ISV、AWS Marketplace 和 Trust and Safety 团队的作用。

## 总结

- 当前计划包括：Basic、Business Support+、Enterprise Support 和 Unified Operations。
- Business Support+ 增加 7x24 小时技术支持；Enterprise Support 增加指定的 TAM。
- Trusted Advisor 针对成本、性能、安全性、容错性和配额提出改进建议。
- AWS Health 显示影响您账户的 AWS 事件，并可输入自动化流程。
- 合作伙伴、Marketplace、文档、re:Post 和 Trust and Safety 团队共同构成了完整的支持资源体系。
