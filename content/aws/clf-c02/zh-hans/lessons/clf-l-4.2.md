---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: zh-hans
title: "AWS 账单控制：估算、告警、分析与分摊"
summary: "用 Pricing Calculator 规划成本、用 Budgets 设定阈值、用 Cost Explorer 分析趋势，并通过已激活的成本分配标签实现跨账号分摊。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 科研经费成本意外
一所大学为不同科研课题维护了三十个 AWS 成员账号。长周末后，某个实验室发现一项 GPU 实验运行时间远超预期。财务部门需要估算替换集群成本、在超支前向实验室告警、在月底解释账单并按课题分摊支出。每个问题都对应不同的工具；本课仅做只读审查与安全演练，不会创建真实预算或修改账单设置。
:::

## 在每个计费阶段使用正确的工具

| 工单问题 | 工具 | 提供什么 | 不做什么 |
|---|---|---|---|
| “这套规划架构大概要花多少钱？” | **AWS Pricing Calculator** | 基于服务、Region、用量、折扣与购买假设的建模估算 | 不展示账号实际账单，也不保证真实用量 |
| “实际或预测成本是否接近阈值？” | **AWS Budgets** | 针对成本、用量、预留和 Savings Plans 的阈值告警与可选操作 | 预算并非硬性消费封顶，通知发出时费用仍可能继续增加 |
| “上月变动由哪个账号、服务、Region 或标签驱动？” | **AWS Cost Explorer** | 面向成本与用量的交互视图、过滤、分组、趋势与预测 | 并非发送预算阈值通知的工具 |
| “哪些明细账单行支持内部分摊？” | **AWS Cost and Usage Report (CUR) 或 Data Exports** | 用于报表与分析的详细计费和用量数据 | 不替代预算或阈值设置 |
| “账号如何分组与统一开票？” | **AWS Organizations** | 成员账号、OU、合并计费与策略护栏 | 合并计费不会合并成员账号的资源或权限 |
| “某项资源的费用归属哪个课题？” | **成本分配标签或账号标签** | 用于对符合条件账单记录分组的已激活维度 | 普通资源标签不会自动成为生效的计费维度 |

## 在资源配置前完成估算

实验室申请新的计算集群、数据库、存储与出站传输。估算者应记录 Region、实例系列与数量、预期时长、存储容量、数据传输以及计划中的 Savings Plan 或 Reserved Instance 覆盖，并把保存的估算链接和假设清单附在架构工单上。比较备选方案时每次仅调整一项假设，确保不会因漏算数据库 I/O 或出站流量而误判成本。

## 将预算配置为告警控制

官方教程展示了 **Use a template (simplified)** 路径与 **Monthly cost budget** 模板。下方无需提交表单即可检查真实界面控件。示例截图中的 **$100.00** 金额与邮箱仅作演示用途，切勿直接复制到真实账号中：`$100.00` 并非支出上限或审批额度，截图展示了实际 85%、实际 100% 和预测 100% 的默认告警设置。

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "在不提交表单的前提下阅读月度成本预算模板",
  "trademark": "截图源自官方 AWS Control Your AWS Costs 教程。裁切已移除控制台顶栏与厂商标识，并按 CC BY-SA 4.0 协议改编。Copyright Amazon Web Services。AWS 与 AWS Budgets 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 独立于 AWS。",
  "steps": [
    {
      "label": "检查简化模板路径",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "选中 Use a template simplified 选项的预算创建界面",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "查看选中的 Use a template (simplified) 选项。本演练仅供视觉学习，不会创建或保存任何预算。"
    },
    {
      "label": "找到 Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "在 AWS 预算模板中选中的 Monthly cost budget",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "Monthly cost budget 模板用于重复性的月度成本目标。在此图片中选中它不会触发任何账号操作。"
    },
    {
      "label": "读取金额字段",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "显示说明性数值 100.00 的预算金额字段",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "显示的 100.00 是教程示例值，既不是封顶额度，也不授权消费。"
    },
    {
      "label": "检查默认告警阈值",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "展示实际与预测告警阈值的信息摘要",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "模板摘要展示实际支出 85% 与 100% 以及预测支出 100%。通知并非硬性停机限制。"
    }
  ]
}
```

### 设定告警并明确生产边界

批准课题预算时，财务可设定实际支出 70% 告警与预测支出 90% 告警。预算数据并非实时零延迟，可选的自动预算操作需要专门 IAM 角色、明确目标与审批流程，切勿随意添加到练习环境中。审批前请核对账号范围、课题过滤器、收件邮箱与阈值类型，并用未激活标签做负向验证。

## 读回已保存的预算

以下只读命令在获批训练账号中检查指定预算的周期与金额。本 CLI 示例中的 **$2,000**（`"Amount": "2000"`）阈值是独立于上方模板截图 **$100.00** 的 fixture 示例值。

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## 分析支出并跨账号分摊

月度数据刷新后，大学可在 Cost Explorer 中按服务与关联账号分组并按课题标签过滤；细粒度对账行则使用 CUR 或 Data Exports。在 AWS Organizations 中，管理账号掌控合并计费并激活用户自定义成本分配标签（如 `grant-id` 和 `project`，区分大小写）。成员账号无法自行激活组织级资源成本分配标签。标签在打标与激活后可能最多需要 24 小时才会体现在报告中，且激活不会回溯改写历史账单。

## 预测并核验正确的成本工具

:::predict 团队有三项需求：估算即将部署的 Aurora、在实际或预测支出跨越课题阈值时通知财务，以及解释上月成本上涨源于哪个账号和服务。应分别选用哪些 AWS 工具？
使用 AWS Pricing Calculator 估算规划架构，使用 AWS Budgets 发送实际或预测阈值通知，使用 Cost Explorer 分析历史成本与用量。需要明细账单行时配合 CUR 或 Data Exports。
:::

:::warning 预算告警不是硬性消费封顶
AWS Budgets 可以发出通知并配置受支持的操作，但 AWS 用量与费用在通知后仍可能继续累加。教程截图中的 `$100` 阈值不会预留资金或阻断服务使用。请将预算视为监控控制，并单独评审任何自动化操作。
:::

:::exam-lens CLF-C02 目标 clf-4.2：区分计费与成本工具
Pricing Calculator 负责部署前估算；Budgets 负责实际/预测阈值告警与可选操作；Cost Explorer 负责历史分析与趋势；CUR/Data Exports 提供明细记录；Organizations 负责分组与合并计费；成本分配标签必须在正确的计费范围内激活。
:::

### 截图署名与来源

本课截图裁切自官方 [AWS Control Your AWS Costs 教程](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html)中的原始图片 [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png)。裁切仅移除控制台顶栏与厂商标识，未改动控件本身。Copyright Amazon Web Services。依据 [AWS Site Terms](https://aws.amazon.com/terms/) 按 [Creative Commons Attribution-ShareAlike 4.0 国际许可协议](https://creativecommons.org/licenses/by-sa/4.0/)改编。AWS 与 AWS Budgets 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 独立于 AWS。
