---
id: clf-l-4.2
exam: clf-c02
lang: zh-hans
title: "账单与成本管理：Budgets、Cost Explorer、Pricing Calculator、Organizations 与标签"
summary: "在构建前估算成本，在超支前发出告警，在事后进行分析，并使用 AWS Organizations 和成本分配标签将一份账单拆分到多个账户和项目。"
---

## 场景

某大学 IT 部门在 AWS 上为 30 个研究团队托管项目。每个团队都有自己的账户和科研经费。上个月，一个团队在假期周末忘记关闭 GPU 集群，四天内花光了整个季度的预算。直到账单寄来才有人发现。IT 经理收到财务办公室的工单："为每个团队在项目开始前提供估算，在资金耗尽前发出告警，提供每月谁花了多少钱的报告，并生成一份可以公平分摊的账单。"

## 核心知识

### 构建前、运行中与事后

成本工具遵循一条清晰的时间线。请掌握每个工具对应的阶段。

| 阶段 | 问题 | 工具 |
|---|---|---|
| **构建前** | 这套架构将花费多少？ | **AWS Pricing Calculator** |
| **月中运行期间** | 我们是否即将超支？ | **AWS Budgets** |
| **事后分析** | 钱花在哪里了，趋势如何？ | **AWS Cost Explorer** |
| **详细分析数据** | 用于自建报表的逐行明细 | **AWS Cost and Usage Report** 与数据导出 |
| **组织结构** | 如何对账户分组并拆分账单？ | **AWS Organizations**、成本分配标签、成本类别 |

### AWS Pricing Calculator

**AWS Pricing Calculator** 为计划中的架构构建**估算**。您添加服务、选择区域并输入使用量，它会显示每月和每年的费用。您可以对项目分组、保存估算并分享链接。它使用公开定价，因此在任何资源创建之前即可使用。每份研究提案都会附带一份估算。

### AWS Budgets

**AWS Budgets** 允许您设置成本或使用量额度，并在实际支出或**预测**支出超过阈值（例如月度预算的 80%）时，通过电子邮件或 Amazon SNS 接收**告警**。预算类型包括成本预算、使用量预算、Savings Plans 预算和 Reserved Instance 预算。**Budget actions** 可以自动响应，例如应用限制性 IAM 策略或停止特定 EC2 实例。预测告警原本可以在 GPU 集群启动的第一天就发现问题。

### AWS Cost Explorer

**Cost Explorer** 以图表和表格形式展示过去的成本和使用情况，支持按服务、账户、区域、标签等维度筛选和分组。它可以预测未来支出，并提供实例规格调整（right-sizing）和 Savings Plans 建议。使用它可以回答"账单为什么增长"以及"哪个账户或标签花费最多"。

### 详细账单数据

**AWS Cost and Usage Report (CUR)** 将最详细的成本和使用数据逐行投递到 S3 存储桶。团队可以使用 Amazon Athena 查询这些数据，或将其加载到 Amazon Quick 等 BI 工具中制作自定义报表。

### AWS Organizations 与合并账单

**AWS Organizations** 将多个账户归入一个**管理账户（management account）**之下。

- **合并账单（Consolidated billing）** 为所有成员账户提供一份统一账单和一种付款方式。使用量会合并计算以享受阶梯用量折扣，并且 Reserved Instance 和 Savings Plans 折扣可以共享。
- **组织单元（Organizational units, OUs）** 用于对账户分组，例如"Research"和"Teaching"。
- **服务控制策略（Service control policies, SCPs）** 为 OU 中的账户设置最大权限边界，例如"Teaching OU 中禁止使用 GPU 实例类型"。

### 成本分配标签

**标签（tag）** 是键值对标识，例如 `project=genomics-lab`。要在账单中使用标签，必须在 Billing and Cost Management 控制台中将其**激活**为**成本分配标签（cost allocation tags）**。激活后的标签会出现在 Cost Explorer 和 Cost and Usage Report 中。标签分为两类：

- **AWS 生成的标签**，例如 `aws:createdBy`。
- **用户定义的标签**，由您自行创建并应用。

标签不会回溯应用到过去的成本，因此请尽早激活。**Cost categories** 按规则对成本进行分组，例如将属于同一院系的所有账户和标签归为一组。

## 实践运作方式

IT 经理配置了成本控制体系。

```text
组织结构
  管理账户：uni-billing（不运行工作负载）
  OU Research：30 个团队账户
  OU Teaching：课程账户
  Teaching 上的 SCP：拒绝 GPU 实例系列
标签（已激活为成本分配标签）
  project、grant-id、owner
每个团队
  提案中附带 Pricing Calculator 估算
  月度成本预算 = 经费总额 / 12
    告警 1：实际支出 > 50%  -> 通知团队负责人
    告警 2：预测支出 > 100% -> 通知团队负责人与 IT
    操作：实际支出达到 100% 时，应用 deny-new-instances 策略
每月例行
  按账户和 grant-id 分组的 Cost Explorer 报告
  投递 CUR 至 S3，通过 Athena 查询进行财务分摊
```

### 通过 CLI 创建预算

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

预算文件设置金额、时间单位（每月）和成本筛选条件。告警文件列出阈值、每个阈值是实际值还是预测值，以及电子邮件或 SNS 订阅者。在控制台中，进入 **Budgets** 然后点击 **Create budget** 会提供模板，其中包括只要出现任何费用就会立即告警的 **zero spend budget**。

### 复盘 GPU 事件

采用新配置后，GPU 集群在周五晚上启动。到周六早上，预测支出超过月度预算的 100%，团队负责人和 IT 人员随即收到邮件。如果无人处理，当实际支出达到预算时，budget action 会应用拒绝策略，新实例将无法启动。这个周末的花费只是上次的一小部分。

### 拆分账单

财务部门收到一份合并账单。按 `grant-id` 分组的 Cost Explorer 报告显示每笔经费的份额，而 CUR 查询则提供审计人员所需的逐行明细。未打标签的资源会显示为"No tag"，IT 经理每月都会跟进处理。

## 常见误区

- **使用 Cost Explorer 来防止超支。** 它用于分析过去支出；Budgets 才能在资金耗尽前告警并采取行动。
- **指望 Pricing Calculator 显示实际成本。** 它估算的是计划成本；实际成本在 Cost Explorer 和账单中查看。
- **给资源打了标签却从未激活。** 只有激活后的成本分配标签才会出现在账单工具中。
- **在管理账户中运行工作负载。** 应将其专门用于账单和治理。
- **认为合并账单会合并账户。** 各个账户仍然保持独立；合并的只是账单和折扣。

## 考试重点

- 根据描述的需求选择 Pricing Calculator、Budgets、Cost Explorer 或 Cost and Usage Report。
- 解释 AWS Organizations 中的合并账单、用量折扣和共享节省。
- 知道成本分配标签必须激活后才能出现在账单工具中。
- 识别针对实际支出和预测支出的预算告警，以及 budget actions。
- 识别 SCP 作为限制组织内账户操作范围的手段。

## 总结

- Pricing Calculator 在构建前估算；Budgets 在月中告警；Cost Explorer 在事后分析。
- Cost and Usage Report 提供最详细的逐行明细数据。
- AWS Organizations 提供统一账单、合并用量定价和跨账户共享折扣。
- 成本分配标签一旦激活，即可按项目、团队或经费拆分成本。
- SCP 和 budget actions 增加了护栏，在账单生成前阻止超支。
