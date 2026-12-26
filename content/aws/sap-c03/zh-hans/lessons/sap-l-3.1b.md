---
id: sap-l-3.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: zh-hans
title: 计算之外的定价模型：许可、托管服务定价与承诺策略
summary: 不同服务按不同计量收费。 许可成本可主导数据库总成本。 承诺跟随已证明稳态计量，逐服务评审。 转移和 NAT 处理是一阶成本设计。 以有效价格回显改变团队行为。
origin: ai-draft
sources:
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
  title: Cost and usage reports (AWS Data Exports)
  checked: 2026-12-10
  expect:
  - cost and usage reports
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
  title: Managing costs with AWS Budgets (AWS)
  checked: 2026-12-10
  expect:
  - aws budgets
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
财务评审一份增长快于营收的云账单。计算折扣只覆盖环境一部分，溢价数据库许可主导一工作负载，数据转移收费让两团队吃惊，无人能解释哪些承诺适用哪些账户。您需要超越 EC2 实例的价格架构评审，延伸到许可、托管服务和传输行项，并有承诺什么、灵活保留什么的策略。
:::

## 核心知识

### 不同服务定价形态驱动设计

每 AWS 服务定价方式不同，架构控制计量。EC2 按时间和形态定价。RDS 按引擎和选项按实例小时加存储和 I/O 定价，Aurora 定价把实例小时与存储、I/O 分离，并为 I/O 繁重数据库提供 I/O 优化选项。DynamoDB 按需计费按请求和存储定价，或预置计费按预置容量单位定价。Lambda 按请求和 GB 秒定价。S3 按类存储、请求和数据转出定价。负载均衡器按小时加用量单位定价。NAT 网关按小时加数据处理定价。只优化实例小时的设计，错过主导特定工作负载的计量。

许可模型与服务选择相互作用。商用数据库引擎在 Oracle 和 SQL Server 选项的 RDS 定价内带许可成本，Aurora 和开源引擎避开某些许可溢价。某些产品的自带许可模型把许可所有权移到客户。多数 Region Windows 实例在小时费率内定价许可。把许可繁重工作负载移到开源兼容托管服务，在兼容测试支持时是合法成本架构决定，正如右尺寸一样。考试期待考生推荐折扣机制前先读题干中服务的定价模型。

因许可溢价藏在工程师少看的小时价格内，许可分析应同等计量纪律。测试中实例溢价小的数据库引擎，在生产 I/O 和存储形态下可主导总成本，因此引擎比较必须按完整工作负载模式定价，包括 Multi AZ 复制、副本、备份存储和数据转移。自带许可安排把许可成本移到客户自有协议，合规条款约束云放置和实例移动性，工作负载需移动形态或 Region 时可抹去貌似节省。EC2 定价内 Windows 和商用 Linux 溢价循同规则，机队标准因熟悉而非总成本选定时相关。因此迁开源兼容托管引擎从兼容证据、查询模式测试和许可义务评审开始，然后重新为整计量堆定价。考试期待成本问题按总工作负载成本层回答，许可繁重题干是为只优化实例小时行的考生设计的陷阱。

### 跨环境的承诺策略

承诺应跟随组织层已证明稳态消费，经标签联结的 Cost and Usage Reports 可见。计算 Savings Plans 和 Reserved Instances 覆盖 EC2 和相关计算家族。RDS Reserved Instances 以形态承诺折扣数据库实例小时。Amazon S3 存储定价无与计算相当的通用承诺折扣，因此存储成本工作走类和生命周期设计。企业折扣计划和私有定价协议是谈判构件，其架构含义仅是把消费留在协议覆盖的承诺服务和 Region。

策略失败在大规模镜像单个实例失败。错误账户结构中承诺，若用量在账户间移动而共享设置不理解，可搁浅折扣。承诺路线图将退出的服务，为期限浪费钱。在右尺寸和修传输路径前购买承诺，折扣错误计量。中心评审节奏按服务和账户重算覆盖，退役与路线图不再匹配的承诺，为真正可变增长留灵活 On-Demand 覆盖。架构决定记录写明哪些计量承诺、哪些灵活及为何。

### 设计消费使定价于您有利

消费塑形即架构。批处理窗口可用 Spot 和更低成本存储类。无状态层在产品允许的营业时间外缩容到零。无服务器服务以高稳态速率下按请求经济为代价，免除尖峰事件工作负载的闲置成本，交叉点从请求量计算而非假定。下一课覆盖的数据转移设计，对数据繁重系统常比实例折扣更重要。可观测成本也属评审，因为高量日志和指标保留是合法但无管成本。

预测闭环才成立。带告警的 Budgets 在月末前捕捉失控消费。异常检测按服务、账户和标签标记尖峰。用 CUR 标签回显报告把有效折扣价归因到团队，比关于浪费的说教更可靠改变行为。因此专业定价答案远超 EC2：许可感知引擎选择、逐服务计量、组织承诺覆盖、消费塑形和财务可观测，每项按节奏评审。

## 实践运作方式

从成本和使用数据按服务计量和标签重建账单评审。命令块按服务查询承诺评审成本。

```bash
aws ce get-cost-and-usage --time-period Start=2026-11-01,End=2026-12-01 --granularity MONTHLY --metrics UnblendedCost --group-by Type=DIMENSION,Key=SERVICE --region us-east-1
```

步骤 1：导出成本和使用报告，按服务计量拆解支出：计算小时、数据库小时和 I/O、按类存储、请求、数据转出、NAT 处理和负载均衡器用量。每账户说出前五计量。

步骤 2：对许可繁重数据库，在预发布用完整应用兼容和性能检查测试 Aurora 或开源兼容迁移路径。按总计量成本而非仅实例小时为移动定价。

步骤 3：从稳态用量算逐服务承诺覆盖，中心为组织采购，并确认账单中跨账户折扣应用。退役或避免退出路线图服务的承诺。

步骤 4：按账户和标签设 Budgets 和异常告警，以有效价发布回显，并架构变更在服务间移动消费时季度评审计量。

### 对比

| 成本计量 | 主设计杠杆 | 承诺契合 |
| --- | --- | --- |
| 计算实例小时 | 右尺寸和采购模型混合 | 已证明基线用 Savings Plans 或 Reserved |
| 数据库小时、存储和 I/O | 引擎选择、Aurora 选项、实例尺寸 | 稳态数据库形态用 RDS Reserved |
| 存储量和请求 | 存储类和生命周期设计 | 无广泛承诺，代以类纪律 |
| 数据转移和 NAT 处理 | 带端点和缓存的路径设计 | 先修路径，再承诺其他 |
| 无服务器请求和 GB 秒 | 请求量和内存尺寸 | 计算交叉点分析，非盲目迁移 |

:::predict 数据库持续运行且需求可预测；开发集群只在营业时间使用，而且可以停止。哪种采购计划最符合这些证据？
确认数据库引擎、区域和规模假设后，评估为稳定的数据库基准用量购买承诺。安排开发集群在非工作时间停止，先测量使用量减少幅度，再购买任何额外承诺。
:::

:::warning 常见误区
- 折扣 EC2 小时，而许可繁重数据库定价不动地主导账单。
- 承诺下年产品路线图退出的服务。
- 优化实例价却忽视数据转移和 NAT 处理计量。
- 用量已移账户中搁浅折扣，无覆盖评审。
- 口号式迁无服务器，不算请求量交叉点。
:::

:::exam-lens 考试重点
- 选择杠杆前读每服务定价计量。
- 成本架构纳入许可感知引擎选择。
- 按服务中心针对已证明稳态用量承诺。
- 按生命周期、缩容到零和批处理模式塑形消费。
- 季度节奏评审覆盖、浪费和前计量。
:::

## 总结

- 不同服务按不同计量收费。
- 许可成本可主导数据库总成本。
- 承诺跟随已证明稳态计量，逐服务评审。
- 转移和 NAT 处理是一阶成本设计。
- 以有效价格回显改变团队行为。
