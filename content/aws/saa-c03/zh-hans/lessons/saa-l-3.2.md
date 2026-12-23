---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: zh-hans
title: "高性能计算: EC2 实例类型、置放群组与弹性扩缩容"
summary: "识别瓶颈资源，对比 EC2 实例类型，并依据实测性能验证置放策略和扩缩容。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 三个团队报告了不同的 EC2 瓶颈
一家研究实验室在三个作业中使用了同一通用实例系列：内存对比峰值达 600 GiB，64 节点仿真大量时间花在节点间数据交换，状态门户夜间安静但在办公时间突发高流量。容量工单要求为每个工作负载提供候选实例与可重复对比方案。
:::

## 通过代表性运行分类瓶颈

对于内存受限分析，跟踪峰值内存、交换（swap）和运行时长，并为操作系统、并行进程及增长留出余量。仅增加 vCPU 无法保证数据装得下。对于仿真，分别测量计算耗时与通信等待耗时。

对于门户，测量突发期 p95 响应延迟和请求率，对比间歇高 CPU 与可能耗尽 CPU 积分的持续负载。若缓慢源于重连数据库或等待下游 API，扩展 Web 机群只会增大依赖压力。

| 实测瓶颈 | 待评估类别 | 决策前检查 |
|---|---|---|
| CPU 密集型编码或分析 | 计算优化型（C 系列） | 相同输入耗时与可用 vCPU |
| 大型内存工作集 | 内存优化型（R 或 X 系列） | 常驻内存、swap 与系统余量 |
| 临时高吞吐本地工作区 | 支持 instance store 的存储优化型 | 本地数据消失时的恢复方式 |
| GPU 或加速器推理 | 加速计算型（如 Inf2） | 模型与运行时兼容性、吞吐与延迟 |
| 平均低 CPU 伴随短突发 | 突发性能型（T 系列） | 积分余额、基线与超额费用 |
| 紧耦合并行仿真 | 带合适网络支持的 HPC EC2 | 节点间通信耗时与置放可用性 |

EC2 实例类型反映系列、代数、属性与规格。不要假设 x86 二进制文件能原样运行在基于 Arm 的 AWS Graviton 上，请测试构建与基准性能。例如 [AWS Inf2 实例页面](https://aws.amazon.com/ec2/instance-types/inf2/) 介绍了面向文本摘要等推理负载的 AWS Inferentia2。

## 检查文档记录的实例容量

参照 [AWS CLI describe-instance-types 示例 1](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples)，此只读命令为实验室比较两个 R7i 规格。

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

输出投影了文档容量。[R7i 规格](https://aws.amazon.com/ec2/instance-types/r7i/) 以 GiB 列出内存，乘以 1,024 即可与 CLI 的 MiB 对比。

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

256 GiB 选项装不下实测 600 GiB。768 GiB 选项在峰值时留有 168 GiB 余量。请核实生产并发尖峰、单次运行成本、目标 AZ 供给和配额。

## 根据通信与故障边界选择置放策略

集群置放群组将紧耦合节点放在单个 AZ 内的高带宽网络段。Elastic Fabric Adapter（EFA）为受支持的 HPC 应用提供低延迟传输。请将检查点保存在该 AZ 之外。

若仿真从 32 节点 80 分钟缩短到 64 节点 50 分钟，加速比为 1.6 倍，但消耗 3,200 节点分钟对比 2,560 节点分钟。将 EFA 带来的通信缩减单独记录。

分布（spread）置放群组在区域内机架级分布下，每 AZ 每群组最多可将 7 台运行中实例放在不同机架。分区（partition）置放群组在分区间隔离机架，适合分布式数据系统。若需承受整个 AZ 丢失，请使用多 AZ。

## 测试门户对峰值的响应

突发实例在高于基线时消耗 CPU 积分。Standard 模式下积分耗尽后性能受限于基线；Unlimited 模式下持续超基线可能产生超额费用。请在完整需求周期内观察积分与延迟。

对于可预测的办公时间峰值，可提前定时扩容并配合 target tracking。AWS Compute Optimizer 可作参考，但若观测期漏掉季节性峰值或缺少内存指标，请拒绝缩容建议。

在发布记录中保留新旧类型、CPU 架构、软件版本、镜像、输入大小与峰值负载，并在两套配置上重跑相同查询。

:::exam-lens 区分规格、置放与弹性
根据实测瓶颈选择实例类别，针对通信或隔离约束选择置放与合适网络接口，针对波动需求使用弹性容量。变更后在目标区域使用相同测试数据验证性能。
:::
