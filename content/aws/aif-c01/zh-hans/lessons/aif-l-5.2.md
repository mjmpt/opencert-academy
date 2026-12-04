---
id: aif-l-5.2
exam: aif-c01
lang: zh-hans
title: "AI 治理与合规：AWS 服务、数据治理与治理流程"
summary: "了解助力治理与合规的 AWS 服务（AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail、AWS Trusted Advisor）、AI 数据治理策略，以及如何借助 Generative AI Security Scoping Matrix 等框架开展治理审查。"
---

## 场景

一家欧洲保险公司目前有十一个 AI 项目正在推进，涵盖使用公共生成式 AI 应用的员工聊天机器人、自定义欺诈检测模型，以及基于 Amazon Bedrock 的微调理赔摘要工具。新任首席合规官发现公司既没有这些系统的集中清单，也缺乏统一的审查流程和可供审计员查阅的一致证据。董事会要求她在一个季度内建立 AI 治理体系：明确各项目的风险类型、需提供的合规证据、审查频率，以及用于生成证据的 AWS 服务。

## 核心知识

### 用于治理与合规的 AWS 服务

| 服务 | 核心功能 | AI 治理用途 |
|---|---|---|
| AWS Config | 记录资源配置及其变更，并依据规则进行合规评估 | 证明存放训练数据的存储桶持续保持加密且私有；检测偏离批准配置的漂移 |
| Amazon Inspector | 针对 EC2、容器镜像和 Lambda 函数的自动化漏洞管理 | 发现运行 AI 应用的容器和函数中的漏洞软件包 |
| AWS Artifact | 获取 AWS 合规报告和协议的自助门户 | 下载 AWS 审计报告（例如 SOC 和 ISO 报告）提供给审计员 |
| AWS CloudTrail | 记录账户中的 API 活动 | 追踪谁调用了哪个模型、修改了护栏或启动了训练作业 |
| AWS Trusted Advisor | 对照安全、成本、性能和容错最佳实践检查您的账户 | 标记开放访问权限、缺少 MFA 或闲置资源等问题 |

此外，AWS Audit Manager 还可持续收集证据并将其映射到各类合规框架。

### 数据治理策略

- **数据生命周期 (Data lifecycle)**：明确数据的创建、使用、归档和删除规则，涵盖训练数据、提示词、输出和嵌入向量。
- **日志记录 (Logging)**：通过受保护的存储记录访问和模型交互（CloudTrail、模型调用日志）。
- **数据驻留 (Residency)**：将数据保存在法律或合同要求的 AWS 区域内，并确认推理请求可能被路由至何处。
- **持续监控 (Monitoring)**：持续监控配置、访问情况和模型行为。
- **观察分析 (Observation)**：定期审视使用模式、输出和事件，以及时发现新风险。
- **数据保留 (Retention)**：仅在业务需要及法规要求的期限内保留数据和日志，到期后按规定删除。

### 治理流程

- **政策规范 (Policies)**：制定书面规则，明确可接受的 AI 使用方式、批准的模型与提供商、允许使用的数据类别以及人工监督要求。
- **审查周期 (Review cadence)**：根据风险等级确定各系统的审查频率，例如高风险系统每季度审查一次、低风险系统每年审查一次，且每次重大变更时均需审查。
- **审查策略 (Review strategies)**：包括技术审查（安全、评估结果）、业务审查（是否仍满足业务目标）以及法律与伦理审查（公平性、知识产权、隐私）。
- **治理框架 (Governance frameworks)**：以结构化方式对 AI 系统进行分类和评估。考试指南明确提到了 AWS 的 **Generative AI Security Scoping Matrix**。
- **透明性标准 (Transparency standards)**：包括模型卡、告知用户正在使用 AI 的提示以及公开发布的政策。
- **团队培训要求 (Team training requirements)**：构建或使用 AI 的员工必须接受关于政策、风险和自身职责的培训。

### Generative AI Security Scoping Matrix

该矩阵根据您对解决方案的掌控程度对生成式 AI 用例进行分类，范围从使用他人应用到从头训练自有模型。掌控范围越大，您承担的安全与治理职责就越多。

| 范围 | 说明 | 示例 |
|---|---|---|
| 1 消费级应用 (Consumer app) | 使用公共生成式 AI 服务 | 员工使用公共聊天机器人 |
| 2 企业级应用 (Enterprise app) | 使用内置生成式 AI 功能的第三方商业应用 | 带有内置 AI 的 SaaS 工具 |
| 3 预训练模型 (Pre-trained models) | 通过 API 基于现有基础模型构建自有应用 | 调用 Amazon Bedrock 中基础模型的应用 |
| 4 微调模型 (Fine-tuned models) | 使用自有数据自定义基础模型 | 微调后的理赔摘要工具 |
| 5 自训练模型 (Self-trained models) | 从头训练自己的模型 | 仅使用自有数据训练的模型 |

对于范围 1 和 2，治理重点在于使用政策、共享的数据范围和供应商条款。对于范围 3 至 5，您还需要负责应用安全、数据保护、模型自定义、评估以及更多运维工作。

## 实践运作方式

合规官制定了如下 AI 治理方案。

```text
AI governance program (board paper GOV-2026-04)

1. Inventory (all 11 systems) with scoping matrix level, owner, data classes, risk tier
   ID   System                    Scope  Risk   Review cadence
   A01  Staff public chatbot      1      Med    6 months + usage policy
   A04  CRM with AI email drafts  2      Med    6 months + vendor review
   A06  Claims Q&A on Bedrock     3      High   Quarterly
   A07  Fine-tuned summarizer     4      High   Quarterly + on retrain
   A09  Fraud model (SageMaker)   5      High   Quarterly + on retrain

2. Policies: acceptable use, approved models list, no customer data in scope 1 tools,
   human review for decisions affecting customers

3. Evidence (per AWS account)
   AWS Config rules: S3 encryption, no public buckets, CloudTrail enabled
   CloudTrail organization trail -> central log archive account
   Bedrock model invocation logging for A06, A07 (encrypted, 1-year retention)
   Inspector on all AI app containers and Lambda functions
   Trusted Advisor security checks reviewed monthly
   AWS Artifact reports supplied to external auditors

4. Data governance: EU Regions only; retention: prompts 1 year, training data per
   contract; deletion procedure tested twice a year

5. Training: all AI project staff complete the AI policy course yearly
```

### A07 系统的季度审查

审查资料包包含：模型卡与最新评估结果、训练数据存储桶的 Config 合规记录、谁修改了自定义模型或护栏的 CloudTrail 记录、应用容器的 Inspector 扫描结果（无未修复的严重漏洞）、由理赔专家复核的输出样本，以及自上次审查以来的事件记录。委员会据此做出批准、附条件批准或暂停运行的决定。

## 常见误区

- **缺乏系统清单。** 您无法治理自己一无所知的 AI 系统，包括员工自行使用的公共工具。
- **所有系统套用同一套审查流程。** 应使投入与风险等级及范围级别相匹配。
- **混淆 Artifact 与 CloudTrail。** Artifact 提供的是 AWS 的合规报告，而 CloudTrail 记录的是您自己的 API 活动。
- **混淆 Config 与 Inspector。** Config 追踪资源配置合规性，Inspector 查找软件漏洞。
- **记录日志却不设定保留规则。** 应按照政策和法律要求保留数据、妥善保护，并按计划删除。

## 考试重点

- 将 AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail 和 AWS Trusted Advisor 与具体治理需求准确对应。
- 描述数据治理策略：生命周期、日志记录、数据驻留、监控、观察与保留。
- 描述治理流程：政策、审查周期、审查策略、框架、透明性标准和培训。
- 运用 Generative AI Security Scoping Matrix 定位解决方案及其对应职责。

## 总结

- Config 验证配置合规性，Inspector 发现漏洞，Artifact 提供 AWS 合规报告，CloudTrail 记录活动，Trusted Advisor 检查最佳实践。
- 数据治理涵盖生命周期、日志记录、数据驻留、监控和保留。
- 完善的治理体系需要系统清单、书面政策、基于风险的审查周期以及受过培训的员工。
- Scoping Matrix 涵盖从消费级应用到自训练模型的各个层级，掌控越多，责任越重。
- 借助 AWS 服务生成的证据，审查与审计流程得以持续复用。
