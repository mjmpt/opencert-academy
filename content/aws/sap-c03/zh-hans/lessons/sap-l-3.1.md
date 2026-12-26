---
id: sap-l-3.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: zh-hans
title: 围绕 AWS 计算定价模型设计：On-Demand、Reserved、Savings Plans 与 Spot
summary: On-Demand 买灵活性，承诺买折扣基线。 Spot 只在中断已设计时安全。 Savings Plans 承诺计算金额，Reserved Instances 承诺形态。 承诺前必须右尺寸，否则折扣锁定浪费。 覆盖与浪费是反复的治理指标。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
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
一个平台以稳态基线运行 120 台 EC2 实例，夜间批处理突发到 300 台。每台都是 On-Demand，财务问为何稳态基线为多年可预测使用付全价，把一切迁到 Spot 省钱的尝试在容量中断期间引发批处理失败。您需要一种计算采购设计，把承诺匹配到可预测性，把容量风险匹配到工作负载容忍度。
:::

## 核心知识

### 把定价模型看作风险分配

On-Demand 定价按秒或小时收费无承诺，适合不可预测尖峰、短期实验和形态仍待学习的工作负载。Reserved Instances 以区域灵活性选项和可互换家族或尺寸的可转换变体，承诺特定配置一个或三年换取折扣。Savings Plans 不是承诺具体实例形状，而是承诺合格计算用量的每小时金额一或三年，在服务范围内跨家族、尺寸和 Region 自动应用折扣。Spot Instances 以大幅折扣使用闲置容量，容量被回收时给中断通知，适合可检查点或重启的容错、无状态和批处理工作。

架构问题是可预测性。一年每时运行的基线负载是承诺候选，因为未用承诺与闲置实例一样浪费钱。可变负载按中断容忍落在 On-Demand 或 Spot。新或快速变更工作负载承诺前应在 On-Demand 证明形态，因为承诺错误家族三年会锁定浪费。与经典 Reserved Instances 相比，Savings Plans 因计算可在承诺下跨家族和尺寸移动而减少形态风险，但仍需要利用率预测。考试考查这种把工作负载形态匹配到定价模型的匹配，而不是折扣百分比。

承诺覆盖算术值得形成具体习惯，因为不读底层小时百分比会误导。覆盖回答承诺折扣了合格用量的多少份额，浪费回答承诺有多少未用，两数字在赞扬或警报前都需要。覆盖百分之百而浪费百分之二十的计划，为真实基线买了过多承诺，而覆盖百分之九十浪费为零，可能是正确经济点，剩余用量为增长保持灵活。购买后实例家族移动进一步复杂化解读，Savings Plans 跨形态跟随合格计算，而僵硬 Reserved 形态在团队调整尺寸时使折扣搁浅。因此季度评审按账户重算覆盖和浪费，并从容器迁移、新品上市和退役等路线图条目预测来季形态。采购权集中在此重要，因为一笔热情的单账户三年购买，搁浅的钱可能超过勤勉右尺寸计划一年所省。治理工件是与标签绑定的活预测，使产品决定看到的是有效价格而非目录费率。

### 承诺前右尺寸

给过尺寸实例用承诺，就是折扣浪费而非消除。右尺寸用 CloudWatch 利用率和 AWS Trusted Advisor 或 Compute Optimizer 式建议，选匹配 CPU、内存和网络行为的实例家族，ARM Linux 兼容允许处包括 Graviton 实例以更低的每性能成本。存储和网络附加成本随实例选择，因此配正确尺寸 EBS 卷的小实例可跨行项去除浪费。双向预测重要：增长计划提高安全承诺，计划迁容器或无服务器则减少未来 EC2 使用，倾向灵活 Savings Plans 而非僵硬 Reserved 形态。

采购选项与架构模式相互作用。Auto Scaling 组可混 On-Demand 基线容量与 Spot 突发容量，实例类型和区多样化，使一个 Spot 池回收不会掏空组。批处理系统设计检查点和幂等重试，使 Spot 中断浪费分钟而非任务。无状态 Web 层在配 On-Demand 最小值和快速替换时，甚至可大部跑 Spot。场景中的错误模式是单一模型思维：全 Spot 破坏可预测服务，全 On-Demand 基线过付。专业设计按容忍拆分机队，并各自预测每一片。

### 预测和承诺治理

承诺决定需要以使用数据为据的预测。带实例标识的 Cost and Usage Reports 按家族、尺寸、Region 和标签显示实际小时，支持利用率和覆盖计算：拟议承诺会覆盖稳态用量多少百分比，需求下降时出现多少浪费。季度再平衡评审随环境演进调整承诺。自动应用于账单级的所属折扣必须在成本分摊中可见，使团队看到有效价格，否则回收费数字误导产品决定。

护栏防承诺蔓延。采购权归中心平台团队，经 SCP 或 IAM 策略，工作负载账户不能随意买三年承诺。覆盖下降、未用承诺浪费增长、或团队在模型外启动大批 On-Demand 机队时触发告警。架构记录写明假定基线、每工作负载中断容忍和评审日期。考试期待考生推荐 On-Demand 学形状和尖峰，承诺给已证明基线，Spot 只给中断处理已设计处，且任何承诺采购前完成右尺寸。

## 实践运作方式

拆分机队：以 Savings Plans 承诺已证明基线，突发留 On-Demand，可检查点批处理移到多样化 Spot。命令块创建经容量提供商式设置混采购选项的 Auto Scaling 组形态。

```bash
aws autoscaling create-auto-scaling-group --auto-scaling-group-name orders-web --min-size 20 --max-size 120 --desired-capacity 40 --vpc-zone-identifier subnet-111aaa,subnet-222bbb --region us-east-1
```

步骤 1：从成本报告按家族、尺寸和标签导出九十天实例用量。识别持续运行的稳态基线、可预测批处理模式，和持续数小时的真尖峰。

步骤 2：先右尺寸基线，包括兼容 Linux 工作负载的 Graviton 试点，并在预发布确认性能。按已证明基线定 Savings Plans 承诺，覆盖目标容忍预测误差。

步骤 3：无状态 Web 层保持承诺基线容量加 On-Demand 突发混合，按目标跟踪扩缩。重置失败的全 Spot 实验：批处理仅带检查点、多样化实例池和重试逻辑才移 Spot，截止关键任务用 On-Demand 后备。

步骤 4：集中采购权，对覆盖和浪费告警，并对容器或无服务器迁移改变 EC2 形态季度评审承诺。

### 对比

| 工作负载形态 | 定价模型 | 设计要求 |
| --- | --- | --- |
| 未知或尖峰、短期 | On-Demand | 形态证明前无承诺 |
| 一年以上稳态基线 | Savings Plans 或 Reserved Instances | 带覆盖目标的右尺寸预测 |
| 可中断无状态或批处理 | Spot Instances | 检查点、重试和多样化池 |
| 混合 Web 层 | 承诺基线加 On-Demand 突发 | 无状态层跨区 Auto Scaling |
| 快速变更实例形态 | Savings Plans 而非僵硬 Reserved 形态 | 跨家族、尺寸、Region 灵活 |

:::predict 调整规模检查显示，计算集群六个月来都在相近的基准水平运行，但建议的承诺涵盖峰值需求，而近期实例规格也预计变更。采购人员现在应承诺哪一部分？
只有在完成调整规模与兼容性检查后测得的稳定基准用量才纳入承诺。不确定的峰值改用弹性的按需容量，并在实例变更后重新评估覆盖率，不要把目前的峰值固定下来。
:::

```oca-lab
{
  "id": "sap-l-3.1-branch",
  "type": "branch",
  "title": "选择承诺范围",
  "prompt": "阅读各决策点的证据，选择符合证据的行动。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "成本数据显示稳定基准用量、季节性峰值，以及即将变更的实例系列。FinOps 负责人本次评估应批准哪项采购决策？",
      "choices": [
        {
          "label": "只承诺调整规模后的稳定基准用量；在测得系列变更的影响前，弹性处理不确定的峰值需求。",
          "verdict": "best",
          "outcome": "采购涵盖已测得的稳定需求，不必为季节性峰值支付承诺费率。",
          "explain": "先让不确定的峰值保持弹性，再于测得实例系列变更后重新检查承诺。",
          "next": "second"
        },
        {
          "label": "在验证规划中的系列变更前，先以固定实例预留承诺目前的峰值容量。",
          "verdict": "avoid",
          "outcome": "需求和实例系列是否适用都尚未确定，预留却会先固定峰值容量。",
          "explain": "调整规模或迁移后，固定规格可能留下未使用的承诺容量；先确认基准用量和兼容性。"
        }
      ]
    },
    "second": {
      "prompt": "调整规模后，稳定基准用量已下降，使用量也持续低于原先预测。负责人在续约覆盖量前应检查什么？",
      "choices": [
        {
          "label": "根据目前使用量与兼容性重新计算覆盖率，并且只承诺已验证的基准用量。",
          "verdict": "best",
          "outcome": "调整后的采购反映较小的稳定基准用量与目前的系列兼容性。",
          "explain": "续约承诺前先使用目前的使用量和兼容性证据；不确定的需求维持弹性。"
        },
        {
          "label": "不检查目前使用量或实例系列适配情况，就续约原先预测的承诺。",
          "verdict": "avoid",
          "outcome": "这会续约一部分已经由调整规模结果显示可能不需要的容量。",
          "explain": "原先预测早于已测得的用量下降与规划中的系列变更，因此不适合作为续约依据。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 向过尺寸实例承诺三年，大规模折扣浪费。
- 可预测有状态服务跑 Spot 且无中断处理。
- 为即将迁容器的机队买僵硬 Reserved 形态。
- 不从成本数据读家族和标签利用率就混采购模型。
- 任账户无中心覆盖或浪费评审地买承诺。
:::

:::exam-lens 考试重点
- 按可预测性和中断容忍匹配定价模型。
- 兼容处含 Graviton 选项，承诺前右尺寸。
- 灵活基线承诺用 Savings Plans，设计容错用 Spot。
- 从成本和使用数据预测覆盖，季度评审。
- 集中采购权，对覆盖和浪费告警。
:::

## 总结

- On-Demand 买灵活性，承诺买折扣基线。
- Spot 只在中断已设计时安全。
- Savings Plans 承诺计算金额，Reserved Instances 承诺形态。
- 承诺前必须右尺寸，否则折扣锁定浪费。
- 覆盖与浪费是反复的治理指标。
