---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: zh-hans
title: "云经济学：固定成本与可变成本、许可与 right-sizing"
summary: "迁往 AWS 后预算会发生哪些变化，哪些成本会消失，许可选择如何影响账单，以及为何 right-sizing、自动化和托管服务能够节约资金。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief CFO 提出的五年期 TCO 挑战
一家制造企业将五年期本地硬件预算与 AWS Pricing Calculator 估算并排放置。CFO 怀疑云端估算遗漏了隐藏项目，并询问现有的按核心计费数据库许可能否迁往 AWS。要给出诚实的财务答案，必须比较完整的 **Total Cost of Ownership (TCO)**，理解 AWS 的**三大基本成本驱动因素**，在 **BYOL** 与 **License Included** 之间做出正确选择，并应用 **right-sizing** 与**自动化**。
:::

## AWS 成本的三大基本驱动因素与 TCO

根据 *How AWS Pricing Works* 白皮书，**AWS 成本的三大基本驱动因素**决定了几乎每一份账单：**计算（compute）**、**存储（storage）**和**出站数据传输（outbound data transfer）**（来自互联网的入站数据传输通常免费）。

在比较本地 IT（**固定成本 / CapEx**）与 AWS（**可变成本 / OpEx**）时，请对比完整的 **Total Cost of Ownership (TCO)**，而不要把单纯的服务器报价与完整云账单直接对比：

| 成本组成 | 本地环境（常隐藏在硬件报价之外） | 在 AWS 上 |
|---|---|---|
| **服务器与存储阵列** | 前期 CapEx 采购 + 每 4 年更新周期 | 包含在按量付费的计算与存储单价中 |
| **电力、制冷、机柜空间与物理安全** | 持续电费、托管租金、门禁与安保费用 | 包含在 AWS 基础设施定价中 |
| **硬件维护与人力开销** | 维保合同及团队维护物理设备的工时 | AWS 负责物理基础设施运营；客户仍负责工作负载运维与支持 |
| **OS/DB 补丁与备份** | 取决于内部团队与支持合同 | EC2 客户管理客户机 OS；托管服务边界因产品而异；RDS 仍需选择备份保留并测试恢复 |
| **出站数据传输** | 取决于运营商及专线协议 | 出站到互联网或跨 Region 流量按服务、路径和免费额度产生费用 |

## 许可策略：BYOL 对比 License Included 与 Dedicated Hosts

| 许可选项 | 工作方式 | 适用时机 |
|---|---|---|
| **Bring Your Own License (BYOL)** | 在 AWS 上复用符合条件的既有软件许可；**Amazon EC2 Dedicated Hosts** 暴露物理插槽与核心以满足按插槽或按核心许可要求 | 拥有支持云端迁移或 Dedicated Host 条款的现有企业许可 |
| **License Included** | 符合条件的软件许可（如特定 EC2 AMI 上的 Windows Server）直接打包进服务费用 | 适合工作负载时选用，并核对计费单位与任何需单独授权的产品 |

## 让云端账单保持精简的三大运营杠杆

1. **Right-sizing**：测量真实 CPU 和内存使用率，而不是 1:1 照搬过大的本地服务器规格。利用 **AWS Compute Optimizer** 与 **AWS Cost Explorer** 的建议平滑缩减未充分利用的实例。
2. **调度与自动化**：在夜间和周末自动停止非生产开发/测试实例（约可减半运行时间），并使用 **AWS CloudFormation** 在项目空闲时彻底销毁临时环境。
3. **托管与无服务器服务**：综合比较 AWS 账单与客户工作量。Amazon RDS 可降低数据库管理负担，AWS Fargate 和 AWS Lambda 可免去运行托管执行环境背后的客户机主机，但团队仍需验证恢复能力并计入保留资源成本。

```text
制造企业五年期 TCO 汇总（规划单位）：
- 本地总计（硬件 + 存储 + 电力/空间 + 维保合同 + 硬件人力）：1,200
- AWS 经 right-sizing 总计（稳态计算 + 夜间停机开发 + 存储 + 出站 + RDS）：850
- 关键动作：4 周利用率画像、BYOL 与 RDS License Included 对比、每月审查 Compute Optimizer
```

## 基于明确假设构建估算

CFO 应当能够复现估算过程，而不是只看到一个孤立的月度总数。以下练习费率仅为本课虚构的规划数值，并非 AWS 官方目录价或当前区域报价。真实估算应在 AWS Pricing Calculator 中录入所选 Region、操作系统、实例系列、存储配置、传输目的地、支持计划以及任何适用折扣。

假设 Web 层有 2 台基线实例每月运行 730 小时，并在计划高峰期间增加 6 台实例运行 90 小时。以每实例小时 0.10 规划美元的示例单价计算，计算费用为 (2 × 730 + 6 × 90) × 0.10 = 200 规划美元。如果团队误让全部 8 台实例全年全天候运行，同样单价下为 8 × 730 × 0.10 = 584 规划美元，仅这一项简化算力行就相差 384 规划美元。这直观说明了弹性与调度对成本的影响，但尚未计入 EBS、负载均衡、请求次数、税费和折扣。

再加入 2,000 GB-月的存储（假设 0.02 规划美元/GB-月，共 40 规划美元）和 500 GB 出站传输（假设 0.05 规划美元/GB，共 25 规划美元），简单小计为 265 规划美元。这仍不是完整账单，还须补充数据库、快照、监控、支持等项目。做五年期对比时切勿只将某个淡季月份乘以 60 当作 TCO，而应建立涵盖增长、季节峰值、非生产时间表、数据留存与出站流量的完整模型。

## 将计算购买承诺与工作负载风险匹配

购买方式改变符合条件计算资源的单价，本身不会让应用更可靠。需求不确定或刚启动时，On-Demand 是稳妥起点。待 Cost Explorer 显示出稳定的每小时基线且企业能够承担一年或三年承诺时，可以考虑 Savings Plans。Compute Savings Plan 在 EC2、Fargate 和 Lambda 间提供更大灵活性，而 EC2 Instance Savings Plan 绑定特定实例系列与 Region。Reserved Instances 则绑定一致的 EC2 配置与期限。

Spot 容量仅适合可容忍中断的任务（如支持检查点的渲染批处理或可重试的数据转换）。诊所结账数据库或同步客户会话不应仅依赖 Spot 运行。决策记录应明确中断后如何恢复以及队列最长能等待多久。

:::predict 先预测再查看：一家公司拥有严格绑定在**物理服务器插槽和核心**上的旧版数据库许可。哪一种 Amazon EC2 购买选项能让其合法地在 AWS 上应用 **Bring Your Own License (BYOL)**？
**Amazon EC2 Dedicated Hosts。** 专用主机为您的账号提供物理服务器的独占使用权以及插槽和核心可见性，可满足服务器绑定型 BYOL 的技术要求。请务必由许可负责人确认实际条款允许计划中的用法。
:::

:::warning 云经济学常见陷阱
- **1:1 照搬本地服务器规格**：物理服务器按多年峰值采购，应先采集真实负载并执行 right-sizing。
- **忽略出站数据传输**：向互联网发送大文件或视频是 AWS 三大核心成本驱动因素之一。
- **在 TCO 中漏掉硬件人力时间**：两名工程师每周花一半时间维护硬件，等于在本地基线里隐藏了一整份全职薪资。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.4）检查点
- 熟记 **AWS 成本三大基本驱动因素**：**计算（compute）**、**存储（storage）**和**出站数据传输（outbound data transfer）**（入站通常免费）。
- 比较本地 CapEx 与 AWS OpEx 时要计算完整 **TCO**（电力、制冷、空间、维保合同、硬件人员工时）。
- 将绑定物理插槽/核心的 **BYOL** 直接匹配到 **Amazon EC2 Dedicated Hosts**，并与 **License Included** 区分。
- 记住 **AWS Compute Optimizer**、**right-sizing**、夜间停机调度、**CloudFormation** 销毁临时环境与托管服务是核心降本杠杆。
:::
