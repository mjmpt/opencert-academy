---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: zh-hans
title: "AWS Support 与技术资源：选择正确的升级路径"
summary: "将当前 AWS Support 等级匹配到技术升级需求，区分 Trusted Advisor 与 AWS Health，并找到合适的文档、合作伙伴、Marketplace 或滥用举报渠道。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 凌晨 03:00 结账故障
一家区域性零售商的结账 API 在假日促销期间不可用。值班工程师需要技术协助、针对该账号的 AWS 维护通知以及潜在配置风险的证据。运维经理还询问当前支持计划能否提供指定联系人进行架构评审。团队必须把每项需求引导至正确的服务与支持等级，而非笼统开一张工单。
:::

## 按需求选择 AWS Support 计划

| 当前计划 | 适用工单需求 | 必须牢记的服务边界 |
|---|---|---|
| **Basic Support** | 账号或账单协助、服务配额提升、文档、论坛及基础服务健康视图 | 不支持与 Cloud Support Engineers 的技术工单；仅含部分 Trusted Advisor 检查 |
| **AWS Business Support+** | 24x7 通过电话、Web 与聊天联系 Cloud Support Engineers，含 500 多项 Trusted Advisor 检查及 AWS Support API | 当前 AWS 指南列出业务关键系统宕机的人工响应目标低于 30 分钟，具体资格与类别请查当前官网页面 |
| **AWS Enterprise Support** | 指定的 Technical Account Manager (TAM)、战略评审及生产关键故障最高 15 分钟响应目标 | 指定 TAM 与更深入的主动式配合是该级别的核心差异 |
| **AWS Unified Operations** | 面向关键负载的深度运营合作，配备指定 TAM 与 Domain Specialist Engineer、架构指导、事件管理与运行手册 | 最高级别合作模式，而非普通支持工单的别称 |

支持权益与计划名称已经更新。截至 **2026 年 12 月 24 日**，AWS 列出 Basic、AWS Business Support+、AWS Enterprise Support 和 AWS Unified Operations 作为现行计划。既有 Developer Support 和经典 Business Support 客户可在 2027 年 1 月 1 日前继续使用或选择升级；Enterprise On-Ramp 客户将在 2026 年续约或分批期间迁往 Enterprise Support。AWS 另列明 GovCloud (US) 例外，历史计划在该区域继续可用。请勿将旧名称表述为普通商用 Region 中可新选的现行计划。

公布的响应目标是首次人工接手时间，并非承诺在该时间内彻底解决故障。需要指定 TAM 时应选择 Enterprise Support 或更高级别；从 Basic 升至 Business Support+ 虽可开具技术工单，但本身不会分配 TAM。

## 将事件引导至准确的证据来源

排查结账故障时，先区分应用症状与 AWS 侧事件。**AWS Health Dashboard** 展示账号级计划变更与受影响资源，也可通过 **Amazon EventBridge** 将事件推送至运维群组。仪表板与 EventBridge 对所有客户开放；AWS Health API 取决于支持计划与区域可用性。

**AWS Trusted Advisor** 回答另一个问题：“我们的 AWS 配置是否存在问题或优化机会？”其检查涵盖成本优化、性能、安全、容错、服务配额与卓越运营。Basic 涵盖全部 Service Limits 检查以及部分安全与容错检查；Business Support+、Enterprise Support 与 Unified Operations 提供全部检查及 API 访问。Trusted Advisor 仅给出建议，不会自动替您修复配置，也不是 AWS 故障事件流。

## 找到匹配工作的帮助渠道

- **AWS Prescriptive Guidance**：迁移、现代化与运维模式指导。
- **AWS Knowledge Center**：常见错误与服务问答。
- **AWS re:Post**：AWS 员工与社区成员共同参与的问答社区。
- **AWS Partner Network / Systems Integrator / ISV**：外部咨询托管与软件供应商。
- **AWS Marketplace**：发现、购买并部署第三方软件、数据与服务（可合并至 AWS 账单，但可能适用供应商自身支持条款）。
- **AWS Professional Services**：AWS 自有专家咨询团队。
- **AWS Trust and Safety 团队**：通过专用通道举报来自 AWS 资源的疑似滥用（垃圾邮件、端口扫描、恶意内容、DoS），留存源 IP、时间段与日志且切勿接触疑似攻击者。

通过 CLI 启动升级前，先检索当前服务与分类代码（需 Support API 权限）：

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## 将升级路径应用到结账故障

若零售商确认自身 RDS 端点不可达且应用健康检查失败，值班工程师应记录数据库 ID、Region、开始时间、报错、最近成功请求与最近发布记录，并关联 AWS Health 中的相关事件。若没有匹配事件，也不能就此断定应用配置正确。开立技术工单时应写明业务影响与观察到的证据，而非仅写“数据库宕机”。24x7 工程师接入对应 Business Support+；指定 TAM 对应 Enterprise Support；深度运营与事件协作则可评估 Unified Operations。

:::predict 经理提出两项控制要求：在 AWS 计划修改某项 RDS 资源时发出告警，以及定期扫描未加密存储等配置建议。分别适用哪项服务？若想开立技术工单，哪条计划事实很关键？
针对影响账号或资源的 AWS 侧事件使用 AWS Health（可选集成 Amazon EventBridge）；针对配置建议使用 AWS Trusted Advisor。Basic Support 不提供与 Cloud Support Engineers 的技术工单，需要现行付费技术支持计划（如 AWS Business Support+）；指定 TAM 属于 Enterprise Support 能力。
:::

:::warning 不要混淆事件、发现与工程师响应
AWS Health 报告 AWS 事件与受影响资源；Trusted Advisor 对照检查项评估配置并给出建议；支持工单提供联系 AWS 技术人员的正规通道。请核实事件范围、用当前配置验证建议，并依据实际业务影响设定工单严重度。
:::

:::exam-lens CLF-C02 目标 clf-4.3：识别技术资源与支持选项
Basic 处理账号、账单协助和配额提升；Business Support+ 提供 24x7 技术工单和全部 Trusted Advisor 检查；Enterprise Support 增加指定 TAM 与更快的关键生产响应；Unified Operations 提供更深层次的运营协作。Trusted Advisor 审查配置，AWS Health 报告服务与账号事件。Prescriptive Guidance、Knowledge Center 和 re:Post 负责不同自助场景；AWS Marketplace 用于第三方产品；AWS Trust and Safety 接收滥用举报。
:::
