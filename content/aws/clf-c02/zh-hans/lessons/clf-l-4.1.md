---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: zh-hans
title: "AWS 计算定价：承诺、中断、容量与许可"
summary: "根据工作负载稳定性、中断容忍度、容量需求与许可要求选择购买模式，并基于实际用量核验购买承诺。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 视频分析公司计算预算续约
一家小型视频分析公司在年度云预算续约前需审查四项计算成本：客户 API 全天候运行、夜间编码队列可从检查点暂停与恢复、数据库许可绑定物理插槽，以及一场在指定可用区举行的客户演示。财务希望降本，但平台负责人必须证明 API 持续可用且批处理作业能够承受中断。决策必须从工作负载证据出发，而非宣传中的最高折扣。
:::

## 将购买选项匹配到工作负载证据

| 选项 | 承诺与计费逻辑 | 适用场景 | 选型前需收集的证据 |
|---|---|---|---|
| **On-Demand Instances** | 无长期承诺，按服务计费规则按实际用量付费 | 新负载、短期测试与波动峰值 | 基线未知或波动过大难以支撑承诺 |
| **Compute Savings Plans** | 承诺 1 年或 3 年恒定每小时消费金额 | 可能在 EC2、AWS Fargate 与 AWS Lambda 间迁移的稳定基线 | Cost Explorer 建议及跨服务保守小时基线 |
| **EC2 Instance Savings Plans** | 承诺 1 年或 3 年单个 Region 内单一 EC2 实例系列的每小时金额 | 系列与 Region 可预测但允许大小/OS/租户弹性 | 系列与 Region 稳定且实测用量高于承诺额 |
| **Reserved Instances** | 承诺 1 年或 3 年匹配配置换取账单折扣 | 已知 EC2 配置或支持预留的数据库/缓存服务 | 匹配属性、期限、付款方式与全期预期用量 |
| **Spot Instances** | 以浮动折扣使用空闲 EC2 容量，AWS 可随时中断 | 带检查点的批处理、构建及其他容错任务 | 作业可做检查点、安全重启且支持多样化容量选项 |
| **Dedicated Hosts** | 为独占物理主机付费，可见主机与插槽信息 | 按插槽、核心或 VM 绑定的服务器许可与隔离要求 | 许可条款、主机利用率计划与审批 |
| **Dedicated Instances** | 运行于单租户硬件上 | 需独享硬件租户但无需主机级控制 | 明确接受 Dedicated Instances 的策略或合规要求 |
| **On-Demand Capacity Reservations** | 按 On-Demand 费率在指定 AZ 预留 EC2 容量 | 必须在特定可用区启动匹配实例的已知活动 | 实例属性、AZ、时间窗口与活动后清理计划 |

折扣与容量保障解决的是不同问题。Savings Plan 或 Reserved Instance 可降低符合条件的账单费率；On-Demand Capacity Reservation 按 On-Demand 费率预留可用区容量，本身不提供折扣。两者可叠加使用，但属于两项独立决策。

## 估算承诺额而不隐藏剩余成本

API 过去 90 天工作日最低每小时约 7 美元、工作时间持续峰值约 13 美元，节假日短暂升至 19 美元。一份每小时 12 美元的 Compute Savings Plan 可覆盖稳定份额（含未来迁往 Fargate 或 Lambda 的用量），但若实际用量低于 12 美元，未用部分不会结转到下一小时；高于部分则按正常费率计费。

完整评估至少应覆盖一个完整运行周期，并将计算与存储、网络、许可及支持成本分开。购买 Reserved Instances 时请确认实际负载与属性匹配：即便实例停止或删除，承诺期内仍会持续计费，且到期后实例不会自动关机。Savings Plans 提供 **All Upfront**、**Partial Upfront** 和 **No Upfront** 三种付款方式，它们仅改变现金流节奏，并不改变承诺本身。

## 将 Spot 视为中断策略

编码队列每完成一小段就保存检查点，并将输入清单保存在工作节点之外。启用 Spot 前必须验证中断后能安全续跑且不会重复处理同一客户任务。Spot 中断通知属于尽力而为：停止与终止通知通常提前两分钟发出，而休眠（hibernation）在通知发出时即刻开始。

## 区分专用租户与许可控制

按物理插槽计费的数据库许可需要 **Dedicated Hosts** 来暴露物理主机、插槽与核心信息，并需由许可团队结合 AWS License Manager 确认条款。**Dedicated Instances** 虽提供单租户硬件，但缺乏同样级别的主机与插槽控制。年度演示所需的 20 台 `eu-west-1a` 实例适合使用 On-Demand Capacity Reservation，并在活动结束后及时释放，以免为闲置预留继续付费。

:::predict 财务负责人提议为 20 台实例的 On-Demand Capacity Reservation 申请 40% 折扣，并询问 Dedicated Instances 是否满足按插槽数据库许可。平台负责人应纠正哪两点？
On-Demand Capacity Reservation 按 On-Demand 费率在指定 AZ 预留容量，本身并不提供折扣；如需降低合格算力成本需另购 Savings Plan。按插槽或核心绑定的服务器许可应评估提供物理主机可见性的 Dedicated Hosts，Dedicated Instances 不具备同等主机级控制。
:::

## 用精简证据集验证购买变更

为 API 附上用量曲线、Savings Plan 类型、小时承诺额、期限、付款方式及剩余按量预测；为批处理附上检查点与中断测试；为数据库附上许可解释；为演示附上 AZ 容量验证与清理负责人。凡将预留误作折扣、将小时承诺误作月度封顶或将无检查点任务放到 Spot 的提案均应驳回。

:::warning 承诺不会给总账单封顶
Savings Plans 与 Reserved Instances 不会限制 AWS 总支出：超额用量与未覆盖服务仍会持续计费。On-Demand Capacity Reservation 无论是否启动实例都可能产生费用。请同时审查用量报告与承诺利用率报告。
:::

:::exam-lens CLF-C02 目标 clf-4.1：对比定价模式
关注四个场景信号：**稳定性**指向承诺；**可中断性**指向 Spot；**单一 AZ 容量保障**指向 Capacity Reservation；**服务器绑定许可或主机可见性**指向 Dedicated Hosts。On-Demand 保持无期限灵活性。Savings Plans 为 1 或 3 年小时承诺（Compute 覆盖 EC2/Fargate/Lambda；EC2 Instance 绑定系列与 Region）。Reserved Instances 绑定配置。付款方式仅改变现金流节奏。
:::
