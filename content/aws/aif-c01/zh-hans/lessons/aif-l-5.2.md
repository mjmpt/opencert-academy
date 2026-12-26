---
id: aif-l-5.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.2
lang: zh-hans
title: AI 治理与合规：AWS 服务、数据治理与治理流程
summary: 了解助力治理与合规的 AWS 服务（AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail、AWS Trusted Advisor）、AI 数据治理策略，以及如何借助 Generative AI Security
  Scoping Matrix 等框架开展治理审查。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
  title: What is AWS Config?
  checked: 2026-11-24
  expect:
  - aws config
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: What is Amazon Inspector?
  checked: 2026-11-24
  expect:
  - inspector
  - vulnerability
- url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
  title: What is AWS Artifact?
  checked: 2026-11-24
  expect:
  - artifact
  - compliance
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What is AWS CloudTrail?
  checked: 2026-11-24
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
  title: AWS Trusted Advisor
  checked: 2026-11-24
  expect:
  - trusted advisor
- url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
  title: Generative AI Security Scoping Matrix (AWS)
  checked: 2026-11-24
  expect:
  - scoping matrix
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - generative ai security scoping matrix
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家欧洲保险公司目前有十一个 AI 项目正在推进，涵盖使用公共生成式 AI 应用的员工聊天机器人、自定义欺诈检测模型，以及基于 Amazon Bedrock 的微调理赔摘要工具。新任首席合规官发现公司既没有这些系统的集中清单，也缺乏统一的审查流程和可供审计员查阅的一致证据。董事会要求她在一个季度内建立 AI 治理体系：明确各项目的风险类型、需提供的合规证据、审查频率，以及用于生成证据的 AWS 服务。
:::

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
AI 治理计划（董事会文件 GOV-2026-04）

1. 清单（全部 11 个系统），包含范围矩阵级别、负责人、数据类别和风险等级
   ID   系统                    范围  风险   评审频率
   A01  员工公共聊天机器人      1      中     6 个月 + 使用政策
   A04  带 AI 邮件草稿功能的 CRM  2      中     6 个月 + 供应商评审
   A06  基于 Bedrock 的理赔问答     3      高     每季度
   A07  微调摘要模型              4      高     每季度 + 每次重新训练后
   A09  欺诈模型（SageMaker）     5      高     每季度 + 每次重新训练后

2. 政策：可接受使用方式、获批模型清单、范围 1 工具不得使用客户数据，
   影响客户的决策必须经过人工审核

3. 证据（按 AWS 账户）
   AWS Config 规则：启用 S3 加密、禁止公开存储桶、启用 CloudTrail
   CloudTrail 组织跟踪 -> 中央日志存档账户
   为 A06、A07 启用 Bedrock 模型调用日志（加密，保留 1 年）
   在所有 AI 应用容器和 Lambda 函数上启用 Inspector
   每月审查 Trusted Advisor 安全检查
   向外部审计人员提供 AWS Artifact 报告

4. 数据治理：仅限 EU 区域；提示保留 1 年，训练数据按
   合同规定保留；每年测试两次删除流程

5. 培训：所有 AI 项目员工每年完成 AI 政策课程
```

### A07 系统的季度审查

审查资料包包含：模型卡与最新评估结果、训练数据存储桶的 Config 合规记录、谁修改了自定义模型或护栏的 CloudTrail 记录、应用容器的 Inspector 扫描结果（无未修复的严重漏洞）、由理赔专家复核的输出样本，以及自上次审查以来的事件记录。委员会据此做出批准、附条件批准或暂停运行的决定。

### AI 系统变更治理审查示例

治理清单是持续使用的控制记录，不是项目名称目录。为每个 AI 系统指定稳定标识符、责任负责人、业务目的、模型和提供方、数据类别、用户群体、部署账号和区域，以及当前范围级别。记录系统使用的是公共消费级工具、第三方应用、现有模型 API、微调模型，还是组织自行训练的模型。清单还应显示哪些系统会影响客户、哪些使用个人数据或受监管数据，以及哪些依赖人工审查。项目范围发生变化时必须重新评估，不能仅因终端名称未变就沿用旧批准。

应根据证据来源所能回答的问题来选择。AWS Config 可以记录配置，并评估存储加密和公共访问等规则。Inspector 会报告受支持的计算资源和映像资源中的软件漏洞。CloudTrail 会记录账号 API 活动，包括已记录的模型和防护规则变更调用。Artifact 提供 AWS 合规报告和协议，供审计人员审查；它不是客户自身 API 活动的记录。Trusted Advisor 会指出精选的最佳实践问题，例如访问权限和闲置资源。Audit Manager 可以帮助持续收集证据，并将其映射到框架。这些服务无法取代负责人，仍需由其判断发现项是否相关，并用证据确认问题已关闭。

数据治理应覆盖完整的数据生命周期。明确哪些源记录、提示输入、输出、嵌入和日志会被创建，谁可以使用它们，它们存放在哪里，以及何时必须归档或删除。在收集超出业务需要的数据之前，先定义保留期限。检查推理和存储位置是否符合合同与法律要求。限制对各类数据的访问，并将日志保存在受保护的位置。保留规则必须可以验证：记录删除流程，核实该流程在适用时也能处理副本或派生数据，并保留流程已执行的证据。不要仅因提示输入将来或许有助于模型评估，就无限期保留它们。

审查工作量应与风险和变更相匹配。影响客户或使用敏感信息的高影响系统，需要有明确责任负责人、定期审查安排，并在发生重大变更后审查，例如新增数据、模型重新训练、新增工具或新增用户群体。技术审查可以检查配置、访问权限、评估结果、漏洞发现项和事件记录。业务审查应核实系统是否仍服务于获准目的。法律和伦理审查应考虑公平性、隐私、许可，以及向受影响人员提供的告知或申诉渠道。培训记录应能证明员工了解允许用途和问题报告方式。

生成式 AI 安全范围矩阵可帮助团队确定自己承担了多少解决方案责任。公共聊天机器人与使用预训练模型 API 的应用，责任分布可能不同。微调会增加对训练数据和模型定制的控制责任；从头训练模型则会带来更多责任。范围标签应对应一份控制措施和证据清单，本身不应被当作风险分数。记录每一层由哪一方控制，以及客户必须在哪里实施防护措施。对于外部应用，应审查提供方条款和员工可以共享的数据。对于定制系统，应在审查计划中纳入数据保护、应用安全、评估、监控和运维责任。

治理委员会应能追踪某项发现从发现到关闭的全过程。附上系统标识符、要求、观察到的证据、负责人、到期日、决定、补救措施和验证结果。尚未关闭的发现项应说明暂时接受它的理由，以及该例外何时到期。汇总状态有助于领导层确定优先级，但仪表板上的数量并不能证明问题已补救。抽查底层记录，并核实证据是最新的、关联到正确的账号和系统，而且不会被未授权修改。这样，治理计划在正式审计之间也能持续发挥作用，而不会沦为每季度才做一次的文档工作。

审查证据应便于实际使用，且与风险相称。明确什么信号会触发调查、谁可以批准临时例外，以及团队如何确认变更有效。Inspector 报告的严重发现项，紧急程度可能高于非生产映像中的低严重性软件包问题，但两者都需要负责人和处置结论。Config 合规状态可以显示某个存储桶仍为私有，而另一项访问审查则要判断获准主体是否合适。CloudTrail 提供活动背景，但员工必须知道如何将其与系统清单和变更工单关联起来。根据最新证据整理审查材料，手动抽查重要控制措施，并记录尚未解决的假设。如果数据类别、提供方或用户群体发生变化，应重新审议治理决定，而不是等到下一次日历审查。

:::predict 某理赔摘要工具获准作为使用预训练模型 API 的应用。团队现在用客户理赔记录对它进行微调，并每月重新训练，但清单仍记录着之前的范围和年度审查安排。批准下一次发布前，合规负责人应更新哪些内容？
更新清单和范围评估，反映微调模型、客户数据和重新训练流程。重新评估访问权限、数据生命周期、数据驻留、保留期限、评估工作，以及负责训练和部署的人员。制定基于风险的审查频率，涵盖每次重大重新训练或变更，并从相关 AWS 控制措施收集最新证据。不要把先前对应用的批准视为已涵盖新的数据和定制工作。
:::

:::warning 常见误区
- **缺乏系统清单。** 您无法治理自己一无所知的 AI 系统，包括员工自行使用的公共工具。
- **所有系统套用同一套审查流程。** 应使投入与风险等级及范围级别相匹配。
- **混淆 Artifact 与 CloudTrail。** Artifact 提供的是 AWS 的合规报告，而 CloudTrail 记录的是您自己的 API 活动。
- **混淆 Config 与 Inspector。** Config 追踪资源配置合规性，Inspector 查找软件漏洞。
- **记录日志却不设定保留规则。** 应按照政策和法律要求保留数据、妥善保护，并按计划删除。
:::

:::exam-lens 考试重点
- 将 AWS Config、Amazon Inspector、AWS Artifact、AWS CloudTrail 和 AWS Trusted Advisor 与具体治理需求准确对应。
- 描述数据治理策略：生命周期、日志记录、数据驻留、监控、观察与保留。
- 描述治理流程：政策、审查周期、审查策略、框架、透明性标准和培训。
- 运用 Generative AI Security Scoping Matrix 定位解决方案及其对应职责。
:::

## 总结

- Config 验证配置合规性，Inspector 发现漏洞，Artifact 提供 AWS 合规报告，CloudTrail 记录活动，Trusted Advisor 检查最佳实践。
- 数据治理涵盖生命周期、日志记录、数据驻留、监控和保留。
- 完善的治理体系需要系统清单、书面政策、基于风险的审查周期以及受过培训的员工。
- Scoping Matrix 涵盖从消费级应用到自训练模型的各个层级，掌控越多，责任越重。
- 借助 AWS 服务生成的证据，审查与审计流程得以持续复用。
