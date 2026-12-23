---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: zh-hans
title: "成本优化的存储：S3 生命周期、归档、EBS 与快照"
summary: "按访问模式和恢复时限选择存储层，调整在线 EBS 容量，并通过实际恢复验证整体成本。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 旧影像存储成本高，但编辑仍需要访问
一家媒体公司将近期编辑素材和长期原始素材保存在同一个 S3 bucket 中。随着存储费用上升，六个月以上的大多数对象却很少被访问。编辑需要立即访问最近两个月的素材。较早的项目可以等待归档恢复，但必须记录恢复延迟。同一账户中还有为数据库工作负载预置的 EBS 卷，实际需求已经变化。团队需要比较总成本，并在迁移归档前测试恢复。
:::

## 按预期读取频率和恢复时限分组对象

| 访问模式 | 可评估的 S3 存储类 | 费用或时间注意事项 |
|---|---|---|
| 新项目频繁编辑，访问情况难以预测 | S3 Standard | 可立即访问，且无按 GB 检索费 |
| 发布后访问模式变化 | S3 Intelligent-Tiering | 符合条件的对象会产生监控与自动化费用；可选归档层有恢复延迟 |
| 旧项目偶尔访问，但要立即读取 | S3 Standard-IA | 按 GB 检索费，以及最短存储期限或对象大小费用 |
| 可重建且很少使用的数据集 | S3 One Zone-IA | 存储费用较低，但数据边界为单个 AZ |
| 归档对象偶尔读取且需要立即恢复 | S3 Glacier Instant Retrieval | 最短期限、最低计费对象大小和检索费用 |
| 原始素材可以等待恢复 | S3 Glacier Flexible Retrieval 或 S3 Glacier Deep Archive | 考虑恢复时间、检索选项和最短存储期限 |

询问法务或记录负责人哪些对象必须保留以及保留多久，并询问编辑可接受的最旧素材恢复时间。这些答案决定哪些数据可以迁移、过期或恢复。应按对象组计算成本，而不是用整个 bucket 的单一存储价格。分别统计存储字节数、对象数、写入和转换请求、检索量、最短存储期限，以及保留的非当前版本。每 GB 存储价格较低，并不代表总成本一定较低；对象较小、访问频繁或在最短期限前删除时，实际成本可能更高。

例如，两条策略可能以相近幅度降低旧素材的月存储费。如果素材进入 S3 Glacier Flexible Retrieval，编辑必须等待恢复后才能读取原件。如果编辑每周需要多次立即打开旧文件，即时访问层可能更适合运营。使用上一阶段的实际访问记录进行比较，并纳入异常繁忙的恢复月份。在隔离演练中测量素材的摄取、查找、恢复和打开时间。

## 为符合条件的前缀改编 Lifecycle 规则

AWS 提供了用于转换对象和中止未完成分段上传的 [Lifecycle 配置示例](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html)。下面的示例 JSON 将其改编到训练前缀，并表示两个独立操作。请将其作为审查材料。天数是训练设置，修改现有 bucket 前应检查完整配置。

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

转换天数从对象创建时开始计算。到第 180 天时，符合条件且在第 60 天进入 Standard-IA 的对象已在该层存储约 120 天。根据所选存储类验证允许的转换和提前删除费用，包括可能在保留目标之前删除当前对象的规则。中止操作会在指定时间后删除未完成上传的分段，不会删除已完成素材。选择 7 天前，应检查活跃上传的持续时间。AWS 文档还指出，中止操作不能使用基于标签的筛选器。

S3 会对新建或修改的 Lifecycle 转换配置应用默认的最小对象大小。默认情况下，小于 128 KB 的对象不会转换。部分旧配置可能有不同默认值，显式大小筛选器也会依照文档规则改变行为。应单独统计小对象。一百万个小型 sidecar 文件带来的节省，可能远低于同数量的大型素材文件。若启用版本控制，应分别检查当前和非当前数据。根据业务策略定义非当前版本的保留期，并确认变更后仍有可恢复版本。

[AWS CLI get-bucket-lifecycle-configuration 参考](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) 列出了检查已安装设置的只读操作。使用已配置 sandbox profile 和现有训练 bucket。

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

确认目标前缀不包含活跃素材，并且团队希望保留的数据有对应保留规则。转换符合条件后，可检查训练 bucket 中样本对象的存储类。配置有效只能证明规则存在，不能证明预期对象已经处理。在之后核对账单前，先在工单中记录预期日期边界和观察到的变化。

## 根据实测使用情况调整块存储和文件存储

针对候选 EBS 卷，收集峰值和典型 IOPS、吞吐量、延迟以及连接实例的限制。在降低 io2 预置性能前，先检查 gp3 是否满足实测要求。卷类型变化可能影响延迟，应在测试环境确认。符合支持条件的卷可以通过 Elastic Volumes 修改卷类型、容量或性能，而无需替换实例。它不能原地缩小 EBS 卷。若预置空间未使用，应规划迁移到较小卷，或依据当前规格评估兼容的自适应卷类型。

应将备份与在线存储分别统计。标准 EBS snapshot 是增量的。归档 snapshot 在归档层会转换为完整快照，日常使用前必须恢复到标准层。针对很少恢复的长期快照，应与原本计划保留的增量快照比较，并考虑归档层适用的最短期限。用有代表性的恢复测试测量等待时间，并从已恢复快照创建一个可丢弃卷。在操作人员能够找到正确快照并验证数据前，不要关闭恢复策略评审。

:::exam-lens 选择满足访问要求的最低成本
纳入请求与检索费用、最短期限和恢复时限。Lifecycle 规则应针对一组符合条件的数据，并验证转换和保留版本。根据实测调整在线 EBS 性能，同时单独测试备份恢复路径。
:::

## 按访问模式测量实际节省

首月审查时选择有代表性的一组对象，记录原始对象数、字节数、已转换对象、检索请求和检索字节数。新旧时期应按保留字节数和服务请求数归一化，以便比较。将较低的存储单价视为最终结果前，先检查转换和检索费用。

若启用版本控制，应分别抽查旧版本和当前版本。匹配当前 key 的筛选器可能会让早期非当前版本继续累积，而没有任何非当前操作。保留版本变为非当前状态的日期，方便审查者预测资格。修改过期策略前，应与数据负责人确认允许的生命周期。如果检索测试无法满足时限，就让时间敏感的对象留在适当层，并为其余对象重新建模。
