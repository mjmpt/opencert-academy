---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: zh-hans
title: "成本优化的计算：Savings Plans、Spot 与按使用量付费"
summary: "先测量工作负载基线，再比较计算承诺、Spot 中断恢复和容量保障。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三种计算工作负载出现在同一张账单上
一家出版商每周持续运行 EC2 Web fleet，在图书发布时增加工作进程，并运行可从检查点恢复的渲染任务。其 staging fleet 在夜间也会运行，尽管没有人使用。财务部门询问哪些支出可以承诺，哪些成本可以随需求下降。运维工单要求证明，任何变更后发布流量和渲染截止时间仍能满足要求。
:::

## 改变购买方式前先测量基线需求

按小时和月份列出每种工作负载的用量，并将稳定且符合资格的计算与可变用量分开。使用 AWS Compute Optimizer 建议和 CloudWatch 数据发现规格过大的资源，同时检查指标和观察周期。实例月平均值较低，但如果每周都要处理一小时高峰，它仍可能规格合适。应使用真实请求组合收集峰值期间的延迟、吞吐量和资源压力。先调整工作负载规格，再让承诺覆盖团队预计会持续使用的资源。

如果 staging fleet 只在排定工作时间运行，应检查自动启动和停止时间，并指定例外情况的负责人。停止 EC2 实例可以暂停实例计算费用，但 EBS 卷等其他资源仍可能收费。Staging 可能仍需运行夜间批处理或测试。确认计划允许这些工作负载，记录时区，并验证关键测试能按时运行。孤立存储和其他资源应单独审查。

| 需求或限制 | 选项 | 验证内容 |
|---|---|---|
| 不确定或短期计算 | On-Demand | 实际小时用量，以及是否形成重复基线 |
| 实例系列或 Region 可能变化的可预测支出 | Compute Savings Plans | 符合条件的支出及小时承诺利用率 |
| 某个 Region 内稳定使用 EC2 实例系列 | EC2 Instance Savings Plans | 匹配的实例范围，以及计划迁移是否改变基线 |
| 与现有 EC2 承诺匹配的配置 | 适用的 EC2 Reserved Instance | 账单属性，以及 Regional 或 Zonal 范围 |
| 可容忍中断的工作进程 | EC2 Spot Instances | 检查点恢复和容量多样性 |
| 需要在一个 AZ 保证特定 EC2 属性的可用容量 | 匹配的 On-Demand Capacity Reservation | 可用容量、资源放置和恢复要求 |

## 区分折扣与容量预留

Compute Savings Plans 在合约期内，根据每小时支出承诺，为符合条件的 EC2、Fargate 和 Lambda 用量提供折扣。EC2 Instance Savings Plans 限定在选定实例系列和 Region。满足计划条款和用量范围时，可应用折扣费率。如果符合条件的用量下降，未使用的承诺仍然是成本。应从出版商预计在低需求时段持续存在的基线开始建模，再比较图书发布期间按 On-Demand 费率计费的部分。预测中还应包括可能的实例系列或 Region 变更。

Savings Plans 为符合条件的用量应用费率。如果出版商在恢复场景中必须能够启动特定 EC2 配置，应另外预留实际 AZ 容量。On-Demand Capacity Reservation 是针对特定实例属性的容量机制。EC2 Zonal Reserved Instance 可以为匹配范围包含容量预留，Regional Reserved Instance 则提供账单优惠，但不会在特定 AZ 预留容量。使用其中一种机制满足另一种目标前，应确认当前账户承诺、可用性需求和实例匹配规则。

训练计算中，假设团队考虑每小时 10 个货币单位的承诺，并在某小时按 Savings Plans 费率使用了 9.8 个单位，则利用率为 98%。这并不能说明有多少比例的全部符合条件用量获得了折扣。覆盖率回答的是后一个问题。即使承诺利用率很高，也可能有大量符合条件用量按 On-Demand 费率计费。应同时跟踪两类报告，并将各工作负载的用量假设与估算一起保存。团队可以选择较小的基线，并明确接受未覆盖的突发用量。

## 查看实际报告期的利用率

[ Savings Plans 利用率指南](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) 解释了百分比的计算方式。[AWS CLI 利用率参考](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) 定义了时间范围和响应字段。下面的只读查询投影训练报告期的汇总值。使用有 Cost Explorer 权限的成本报告账户和 profile。将时间边界更新为 API 支持回溯范围内已完成的周期。开始日期包含在范围内，结束日期不包含在范围内。

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

记录所选账户的数据是否包括其他团队和所有适用 AWS 服务。汇总结果可能看起来正常，但 Web 工作负载已缩小，其他服务支出却消耗了剩余承诺。审查时应明确承诺实际覆盖内容，以及这类消耗是否预计持续。使用一致的报告范围比较连续周期。实验查询只读取数值，不会创建、购买或修改任何定价承诺。

## 演练 Spot 中断并测量每个结果的成本

对能够停止并恢复的渲染任务使用 Spot。将检查点存储在耐久存储中，并验证替换实例能够读取。调度允许时，优先使用多种兼容实例类型和容量池，避免某一个池发生中断就让整个队列停摆。EC2 通常会在停止或终止 Spot 实例前两分钟发出通知；选择休眠行为时，休眠会立即开始。检查点策略不能依赖是否及时收到通知。

训练时，模拟一个工作进程在编码任务中途丢失。确认下一个工作进程能恢复上一个检查点，并生成与不中断作业相同的最终输出。测量重做工作的时间，以及任务等待替代工作进程的时间。单位费率较低，如果反复重启导致错过截止时间，仍可能不是合适选择。对无法容忍中断的请求或任务保留适当的稳定容量。

迁移到 AWS Graviton 前，先测试应用架构和构建依赖，再估算节省。迁移到 Lambda 或 Fargate 时，对相同工作负载比较真实运行时间或执行时长、资源、请求数和容量要求。将服务目标和变更窗口纳入比较。只有可通过已完成的代表性工作负载及其用量加以核实的成本估算，才便于评估。

:::exam-lens 匹配可预测用量、中断容忍度和容量需求
将实际稳定用量与商业承诺比较。仅在可重启的工作中使用 Spot，并测量其恢复行为。如果场景要求某个 AZ 具备 AWS 容量，应明确检查适用的容量保障机制。
:::

## 根据合同日期检查购买决策

记录当前应用退出日期、计划迁移时间以及财务团队预计批准的日期。预测重叠期间的承诺用量。旧环境退出后，应重新计算预计利用率，避免临时迁移峰值推动多年期承诺。即使财务承诺调整，也要记录仍需要容量预留的需求。
