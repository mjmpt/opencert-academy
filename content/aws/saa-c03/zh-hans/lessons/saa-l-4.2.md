---
id: saa-l-4.2
exam: saa-c03
lang: zh-hans
title: "成本优化的计算：购买选项、Spot、Savings Plans 与合理配置"
summary: "通过在 On-Demand、Savings Plans、Reserved Instances 和 Spot 之间选择、使用 Compute Optimizer 合理配置、采用 Graviton 和无服务器架构以及调度非生产资源，降低 EC2 和容器计算成本。"
---

## 场景

一家在线零售商运行着 120 台 EC2 实例，全部采用按需（On-Demand）计费。生产环境 Web 服务器全天候运行在大型实例上，但 CPU 利用率仅约 15%。夜间图像处理任务运行在一组每天闲置 20 小时的集群上。开发和测试环境在整个周末都保持开机。CFO 要求架构团队在本季度将计算支出削减三分之一，同时不能影响面向客户的网站性能。

## 核心知识

### 购买选项

| 选项 | 承诺期限 | 折扣 | 最适用场景 |
|---|---|---|---|
| On-Demand | 无 | 无 | 短期、不可预测或全新的工作负载 |
| Savings Plans (Compute) | 1 年或 3 年的每小时美元消费承诺 | 显著 | 跨 EC2、Fargate 和 Lambda，任意实例系列或区域的稳定使用量 |
| Savings Plans (EC2 Instance) | 1 年或 3 年，单个区域内的特定实例系列 | 更高 | 特定实例系列的稳定使用量 |
| Reserved Instances (Standard, Convertible) | 1 年或 3 年，针对特定属性 | 显著 | 稳定的 EC2 以及 RDS 等部分托管服务 |
| Spot Instances | 无 | 最高可享大幅折扣 | 容错性高、灵活、可中断的工作 |
| Dedicated Hosts / Instances | 视情况而定 | 无（存在溢价） | 软件许可或合规性要求 |

**Savings Plans** 会自动抵扣承诺每小时消费额度内的匹配使用量。**Compute Savings Plans** 最具灵活性：它们可跨实例系列、大小、操作系统、区域生效，并同时适用于 Fargate 和 Lambda。**Reserved Instances** 与实例属性绑定；**Convertible** RI 支持交换变更。**容量预留（Capacity Reservations）**保证在特定 AZ 内的容量，但本身不提供折扣；可将其与 Savings Plans 或 RI 结合使用。

### Spot 实例

Spot 以大幅折扣利用空闲的 EC2 容量。AWS 可能会发出**两分钟中断通知**并回收实例。Spot 适合批处理作业、CI 构建、渲染、大数据和无状态容器。设计时应考虑中断容错：保存检查点、使用**包含混合实例策略的 Auto Scaling 组**（按需基准容量加 Spot）、跨多个实例类型和 AZ 分散部署，并采用容量优化（capacity-optimized）分配策略以降低中断率。

### 合理配置

**AWS Compute Optimizer** 分析 CloudWatch 指标，并为 EC2、Auto Scaling 组、EBS、Lambda 以及基于 Fargate 的 ECS 推荐更合适的实例类型和大小。请在购买承诺之前先进行合理配置，否则您将把承诺绑定在浪费的资源上。安装 CloudWatch 代理以收集内存指标，从而获得更精准的建议。

### 降低成本的架构选择

- **Graviton**（基于 Arm 架构）实例通常能为兼容的工作负载提供更高的性价比。
- **Auto Scaling** 使容量随需求自动伸缩，而非全天按峰值配置。
- **无服务器（Serverless）**服务（如 Lambda 和 Fargate）按实际使用量计费，适合突发或低体量工作负载。
- **容器**可在每台实例上更紧凑地打包更多工作负载。
- **定时启停**：使用 Instance Scheduler 或 EventBridge 规则在非工作时间停止开发和测试实例。

### 成本可见性

使用 **Cost Explorer** 按服务、账户和标签查看使用情况，使用 **Savings Plans 建议**确定承诺规模，使用 **AWS Budgets** 设置预算告警，并启用**成本分配标签**让每个团队都能看清自身成本。

## 实践运作方式

该零售商的优化方案：

```text
1. 可见性：激活成本分配标签（team、env）；按标签查看 Cost Explorer
2. 合理配置：Compute Optimizer -> Web 层 m5.2xlarge（CPU 15%）-> 经负载测试后改为 m7g.large (Graviton)；
   Auto Scaling 设为 min 4、max 16，目标跟踪 CPU 50%
3. 购买承诺：合理配置后，为稳定基线购买 1 年期 Compute Savings Plan
   （约为合理配置后 On-Demand 支出的 70%）
4. Spot：图像处理集群采用配置了混合实例策略的 Auto Scaling 组，
   OnDemandBaseCapacity 设为 0，Spot 跨 6 种实例类型并采用 capacity-optimized；作业向 S3 保存检查点
5. 定时调度：开发/测试实例在工作日 19:00 停止、07:00 启动；周末保持关闭
6. 持续跟踪：每月在 Cost Explorer 中审查节省情况；Budgets 在达到目标的 80% 时发出告警
```

面向批处理集群的混合实例策略片段：

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### 粗略节省估算

如果 Web 层按需费用为每月 40,000 USD，合理配置将其减半至 20,000 USD，再通过 Savings Plan 覆盖其中 70%（14,000 USD）并按例如 30% 折扣计算，每月可额外节省约 4,200 USD。批处理集群使用 Spot 以及定时开关开发测试环境还会带来更多节省。执行顺序至关重要：先合理配置，再购买承诺，然后优化其余部分。

### 持续监控承诺使用情况

承诺只有被充分利用才能省钱。请监控 **Savings Plans 利用率**和**覆盖率**报告。利用率低意味着购买的承诺过多；覆盖率低则说明还可以增加承诺。请每季度审查一次，并将新承诺与计划中的迁移保持一致，避免为即将淘汰的实例系列购买承诺。

### 容器与无服务器成本

对于容器，**基于 EC2 的 ECS 和 EKS** 允许您使用 Savings Plans、Spot 容量提供商以及装箱优化（bin packing）来充分填满实例；**Fargate** 免除了实例管理，并支持针对可中断任务的 **Fargate Spot**，且 Compute Savings Plans 也涵盖 Fargate。对于 Lambda，成本取决于请求数、持续时间和内存大小；分配更多内存有时能更快完成执行反而更省钱，因此请结合实测数据调优。长期以高并发持续运行的 Lambda 函数改用容器可能会更便宜。请根据使用模式选择模型：稳定高负载适合带承诺的实例，突发或低负载适合无服务器。

### 保持节省成果的治理机制

如果无人对成本负责，节省成果很快就会流失。请按标签为每个团队提供月度成本报告，为每个账户设置向负责人发送告警的 AWS Budgets，并使用 AWS Organizations 服务控制策略或标签策略要求新建资源必须带有成本分配标签。每月简短审查前十项成本变化，有助于及早发现新的浪费，例如遗忘的负载测试集群或为演示而启动的大型实例。

## 常见误区

- **在合理配置之前购买 Reserved Instances 或 Savings Plans**。
- **在没有回退方案的情况下将有状态、对中断敏感的工作负载运行在 Spot 上**。
- **仅使用单一 Spot 实例类型**，这会增加中断概率。
- **让非生产环境全天候 24/7 运行**。
- **忽略为兼容的工作负载采用 Graviton**。
- **没有标签管理**，导致没有团队对各自成本负责。

## 考试重点

- 为特定工作负载在 On-Demand、Savings Plans、Reserved Instances、Spot 和 Dedicated 选项之间做出选择。
- 设计能够容忍中断的 Spot 架构。
- 使用 Compute Optimizer 进行合理配置并使用 Auto Scaling。
- 利用无服务器、容器、Graviton 和定时调度降低计算成本。

## 总结

- 先合理配置，再为稳定使用量购买 Savings Plans 或 RI 承诺。
- Spot 为可中断、灵活的工作负载提供大幅折扣。
- Compute Savings Plans 在跨服务和跨区域方面提供最大的灵活性。
- 定时启停非生产资源，并为可变负载使用 Auto Scaling。
- 持续跟踪承诺的利用率和覆盖率。
