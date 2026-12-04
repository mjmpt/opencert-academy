---
id: clf-l-4.1
exam: clf-c02
lang: zh-hans
title: "AWS 定价模式：On-Demand、Savings Plans、Reserved、Spot 与专用选项"
summary: "了解哪种计算购买选项适合哪种工作负载、预付款和 AWS Organizations 中的折扣共享如何运作、数据传输如何计费以及存储层级如何影响价格。"
---

## 场景

一家视频分析初创公司有四种计算工作负载，账单增长速度超过了营收。一个 Web API 全年每小时都以稳定负载运行。一个夜间批处理作业处理视频素材，如果被中断可以重启，并且何时完成都可以。一个按许可计费的数据库需要物理服务器，因为许可证按插槽数计算。公司每年有两次大型客户演示，必须确保当天在某个可用区拥有足够的容量。财务负责人提交了一张工单："对于每种工作负载，既能满足需求又最便宜的选项是什么？我们需要做出什么承诺？"

## 核心知识

### 计算购买选项

| 选项 | 工作原理 | 承诺期限 | 适用场景 |
|---|---|---|---|
| **On-Demand Instances** | 按秒或按小时为实际运行付费 | 无 | 短期、不可预测或新的工作负载、测试 |
| **Savings Plans** | 承诺一年或三年内每小时使用固定美元金额的计算量，以换取更低费率 | 1 年或 3 年 | 稳定使用，但可能更改实例类型或服务 |
| **Reserved Instances (RIs)** | 承诺在某个区域或可用区使用特定实例配置一年或三年 | 1 年或 3 年 | 已知实例类型的稳定使用；也适用于 RDS 等其他服务 |
| **Spot Instances** | 以大幅折扣使用空闲 EC2 容量；AWS 可提前两分钟发出通知后收回容量 | 无 | 容错、灵活的任务：批处理、CI 构建、渲染、分析 |
| **Dedicated Hosts** | 完全专属于您的物理服务器，具有插槽和核心级别的可见性 | 按需或预留 | 按插槽或按核心计费的许可证、合规要求 |
| **Dedicated Instances** | 您的实例运行在不与其他客户共享的硬件上，但没有主机级控制权 | 按需或预留 | 需要硬件隔离但无许可证要求 |
| **On-Demand Capacity Reservations** | 在特定可用区预留任意时长的容量，按 On-Demand 费率计费 | 无；可随时取消 | 活动或恢复计划的容量保障 |

### 深入了解 Savings Plans

Savings Plans 有多种类型，本次考试中最重要的是以下两种：

- **Compute Savings Plans** 适用于 EC2 使用量，无论实例系列、大小、可用区、区域或操作系统如何，同时也适用于 AWS Fargate 和 AWS Lambda。它们最具灵活性。
- **EC2 Instance Savings Plans** 适用于某个区域内的单一实例系列，以较低的灵活性换取更大的折扣。

您需要承诺每小时的消费金额，例如每小时 10 美元的计算消费。不超过该金额的使用量享受折扣费率；超过部分按 On-Demand 计费。

### 预付款选择

Savings Plans 和 Reserved Instances 提供**全额预付（all upfront）**、**部分预付（partial upfront）**和**零预付（no upfront）**三种付款方式。预付金额越高，折扣越大。三年期比一年期提供更大的折扣。

### 在 AWS Organizations 中共享折扣

借助 AWS Organizations 中的合并账单（consolidated billing），在一个账户中购买的 Reserved Instances 和 Savings Plans 折扣可以应用于同一组织内其他账户的匹配使用量。管理账户可以为特定账户关闭共享功能。这使中央团队能够为整个公司购买承诺。

### 数据传输定价

| 流量 | 典型收费 |
|---|---|
| **入站（Inbound）**，从互联网到 AWS | 通常免费 |
| **出站（Outbound）**，从 AWS 到互联网 | 按 GB 计费，用量越大每 GB 单价越低 |
| **跨区域（Between Regions）** | 按 GB 计费 |
| **跨可用区（Between Availability Zones）**，同一区域内 | 许多服务会收费 |
| **同一可用区内（Within one AZ）**，使用私有 IP | 通常免费 |

出站数据传输与计算和存储并列为三大主要成本驱动因素。Amazon CloudFront 可以降低向用户分发内容的成本。

### 存储定价

存储主要按每 GB 每月（GB-month）计费。更便宜的存储类别以检索费用、最短存储期限或较慢的访问速度换取较低的存储单价。S3 Standard 每 GB 费用高于 S3 Glacier Deep Archive，但没有检索费用。EBS 卷类型按性能区分价格，预置 IOPS 会增加成本。请求（例如 S3 PUT 和 GET 调用）也会计费。

## 实践运作方式

财务负责人与架构师一起梳理各项工作负载。

```text
工作负载                 模式                           选择
Web API                  7x24 小时稳定运行，明年        Compute Savings Plan，1 年期，
                         可能迁移到容器                 零预付，按基线规模配置
夜间批处理               可中断，开始和结束时间         Spot Instances，多种实例类型，
                         灵活                           作业定期保存检查点进度
按许可计费的数据库       按插槽许可                     Dedicated Host
演示日                   每年两天必须在单一可用区       为演示窗口期创建 On-Demand
                         拥有容量                       Capacity Reservation，结束后取消
超出基线的部分           峰值、测试                     On-Demand
```

### 确定 Savings Plan 的规模

架构师打开 Billing and Cost Management 控制台中的 Savings Plans 建议。根据过去 30 天的数据，系统会建议每小时承诺金额并显示预估节省费用。团队承诺略低于稳定基线的金额，使每一美元承诺都能得到充分利用，而峰值则按 On-Demand 运行。

### 确保 Spot 安全可用

批处理作业在处理完每个视频文件后会保存进度。如果 AWS 收回 Spot Instance，两分钟的通知时间足以让作业完成当前文件，下一个实例会从上次的检查点继续执行。使用多种实例类型可以提高获得空闲容量的机会。

### 账单对比

```text
每月计算费用（规划单位）
                     优化前（全部 On-Demand）  优化后
Web API                      100                 72   (Savings Plan)
夜间批处理                    60                 18   (Spot)
按许可计费的数据库            40                 40   (Dedicated Host，必需)
演示容量                       0                  3   (容量预留，2 天)
总计                         200                133
```

## 常见误区

- **按 On-Demand 运行可中断的批处理作业。** Spot 正是为此类作业设计的，并提供大幅折扣。
- **将不可停机的生产数据库放在 Spot 上。** Spot 容量可能会在提前两分钟通知后被收回。
- **购买超出稳定使用量的承诺。** 未使用的承诺仍需付费；应按基线规模购买。
- **混淆 Dedicated Hosts 与 Dedicated Instances。** 只有 Dedicated Hosts 提供用于许可的插槽和核心可见性。
- **认为 Capacity Reservation 是一种折扣。** 它以 On-Demand 费率保障容量；需要结合 Savings Plan 才能获得折扣。

## 考试重点

- 为描述的工作负载选择 On-Demand、Savings Plans、Reserved Instances、Spot、Dedicated Hosts、Dedicated Instances 或 Capacity Reservations。
- 了解一年和三年期限以及预付款选项。
- 解释折扣如何在 AWS Organizations 的各账户之间共享。
- 描述数据传输收费：入站通常免费，出站和跨区域流量收费。
- 理解不同存储类别在存储价格、检索成本和速度之间的权衡。

## 总结

- On-Demand 没有承诺期限；Savings Plans 和 Reserved Instances 以 1 年或 3 年承诺换取更低费率。
- Compute Savings Plans 最具灵活性，并且还涵盖 Fargate 和 Lambda。
- Spot 对可中断工作负载最便宜；AWS 在收回前会提前两分钟发出警告。
- Dedicated Hosts 支持按插槽计费的许可证；Capacity Reservations 保障可用区内的容量。
- 入站数据通常免费，出站和跨区域传输收费，存储价格因类别而异。
