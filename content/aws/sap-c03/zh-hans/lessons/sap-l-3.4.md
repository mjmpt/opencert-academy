---
id: sap-l-3.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.4
lang: zh-hans
title: 优化存储和数据库成本：生命周期、存储类和引擎经济
summary: 存储类价格本身从不决定总成本。 生命周期规则必须尊重最短收费期。 孤儿快照和卷是纯浪费。 Aurora I/O 优化以存储价换零 I/O 费。 DynamoDB 计费模式跟随流量可预测性。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
存储和数据库收费现超计算。一个 S3 存储桶在频繁访问类持有七年对象，数千未附加 EBS 快照累积，DynamoDB 表为平稳流量付按需费率，Aurora I/O 收费让财务评审吃惊。您需要生命周期和引擎经济，把每数据集对齐到最便宜正确存储行为。
:::

## 核心知识

### S3 存储类和生命周期迁移

Amazon S3 沿访问和检索成本线提供存储类。S3 Standard 服务频繁访问数据。S3 Intelligent-Tiering 按访问模式在频繁和低频间自动移动对象，带适合不可预测模式的每对象监控费。S3 Standard-IA 和 S3 One Zone-IA 以跨区弹性换可重建或不需区冗余数据的更低存储价。S3 Glacier Instant Retrieval、Flexible Retrieval 和 Deep Archive 以适合归档访问的检索费和延迟压低冷数据成本。生命周期规则按龄迁移对象、到期已结束保留的数据，并中止否则不可见计费的未完成分段上传。

生命周期设计从访问测量开始。S3 存储类分析和访问日志显示哪些前缀冷却、何时冷却，迁移便发生在数据证明的年龄而非猜的九十天。每类最短收费期惩罚过早迁出，因此用户仍月月取回时三十五天移到归档类的规则，可能比不动更贵。分段上传中止、非现版本清理和复制范围决定，补完整存储账单卫生。考试期待考生计算总成本，包括检索和提前删除影响，而非仅存储价。

检索经济值得显式建模，因为归档类颠倒更便宜存储总是更便宜的常规直觉。大部月读数据集从带检索费的 Glacier 类可能比低频存储更贵，写一次审计时读的数据集则又慢检索也适合深归档。Intelligent Tiering 自动化以每对象监控费免除不可预测模式的预测负担，该费用惩罚许多小对象环境，因此对象尺寸分布加入生命周期决定。版本管理和复制放大每类决定，因为非现版本和副本经自有规则继承存储类行为，可悄然为已迁移主生命周期的数据保留频繁访问定价。分段上传未完成是经典不可见行项，失败任务遗弃上传累积存储费，直到中止规则存在。只按存储桶报成本、无类、版本和上传工件的存储评审，尚未找到账单。专业模式按数据集跨类和副本报总成本，然后从实测访问龄调转移，而非日历猜测。

### 块、文件和快照经济

EBS 卷定价跟类型和尺寸：高 IOPS 工作负载 io2 Block Express 和 io2、平衡价性能带吞吐选项的 gp3、遗留定价 gp2，和 IOPS 不证 SSD 成本处 sc1 或 st1 冷 HDD 选项。未附加卷和老快照是带专用报告的纯浪费，其快照生命周期经 AWS Backup 或 Data Lifecycle Manager 策略按规则到期。向下调整卷尺寸需文件系统工作，因此依据实测吞吐和 IOPS 在创建时右尺寸比事后更正更重要。某些实例包含的实例存储是临时且价在实例内，适合缓存和暂存数据，永不意外作持久存储。

文件系统有自有经济。EFS 按类存储收费并以 Intelligent-Tiering 式行为自动转低频，加预置或弹性模式下吞吐费。FSx for Windows 定价包括文件服务器容量和备份存储。设计杠杆是协议需求匹配服务，测量实际消耗吞吐，并到期陈旧共享。备份经济加入同一评审：保管库中按服务备份存储按 GB 月收费，跨 Region 副本翻倍它们，超法规需要的保留是带审计风险味的已付浪费。

### 数据库引擎经济和容量模式

关系定价分离计算小时、存储 GB 月和 I/O。Aurora 每百万请求加 I/O 费，I/O 优化选项通过抬存储价和免逐请求 I/O 费缓解 I/O 繁重集群。Multi AZ 部署大致翻待机实例成本，按区故障保险定价，须逐工作负载证明而非凭习惯处处应用。预留容量折扣稳态数据库形态。只读副本加全实例和存储成本，因此报表分离须诚实地按仓库副本替代定价。

DynamoDB 经济取决于计费模式和访问形态。按需定价免容量规划，以更高逐请求成本适合尖峰或不可预测流量。带自动扩缩的预置定价适合稳态高量，预置基线经容量预留折扣。DynamoDB 低频访问条目的存储类削减冷表存储成本。ElastiCache 节点小时主导缓存成本，因此节点右尺寸和集群模式决定跟随实测内存和吞吐。Redshift 按节点小时或托管存储用量定价，奖励暂停开发集群，并按工作负载选 RA3 或无服务器工作组形态。引擎经济是逐工作负载计算，专业答案展示计量算术。

## 实践运作方式

应用来自实测访问的生命周期规则，删除孤儿快照和卷，为稳态 DynamoDB 表重新定价。命令块在档案存储桶放生命周期转移和到期规则。

```bash
aws s3api put-bucket-lifecycle-configuration --bucket example-archive --lifecycle-configuration file://lifecycle.json
```

步骤 1：从清单和存储类分析按存储桶、前缀、类和龄报存储。识别证明 Standard 正确的热点，和以年为期付频繁访问价的冷数据。

步骤 2：按已证明模式写生命周期规则，转移尊重最短收费期、已结束保留数据到期、非现版本清理和分段中止规则。首月后重测检索费。

步骤 3：按报告删除未附加 EBS 卷和到期快照，把快照创建置于带到期的 Data Lifecycle Manager 或 AWS Backup 策略下，按实测 IOPS 和吞吐右尺寸 gp3 卷。

步骤 4：数据库重新定价：测 I/O 繁重集群的 Aurora I/O 优化，评稳态表带自动扩缩和容量预留的 DynamoDB 预置模式，工作负载允许处报表窗口外停报表副本。

### 对比

| 数据集 | 成本杠杆 | 注意点 |
| --- | --- | --- |
| Standard 类冷对象 | 生命周期转 IA 或 Glacier 类 | 最短收费期和检索费 |
| 不可预测访问模式 | S3 Intelligent-Tiering | 小对象数下每对象监控费 |
| 孤儿卷和快照 | 清单报告和生命周期到期策略 | 删除恢复仍需的快照 |
| I/O 繁重 Aurora 集群 | I/O 优化定价选项 | 存储价升与 I/O 省交叉点 |
| 稳态高量 DynamoDB | 带自动扩缩预置模式 | 无余量规划时尖峰节流 |

:::predict S3 清单显示许多对象数月未读取，但应用程序团队没有量测恢复时间需求，有些对象也可能在审计时被检索。转换之前，存储负责人应怎么做？
与应用程序及审计负责人量测访问与保留需求，再比较候选存储类别，包括检索费用和最低存储期间。先试点范围受限的生命周期规则，确认检索行为后再广泛套用。
:::

```oca-lab
{
  "id": "sap-l-3.4-branch",
  "type": "branch",
  "title": "检查生命周期提案",
  "prompt": "阅读各决策点的证据，选择符合证据的行动。",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "清单显示一组对象很少读取，但审计检索需求与恢复时间尚未记录。存储负责人应怎么做？",
      "choices": [
        {
          "label": "因为对象年代久远，立即将整个存储桶转换为归档存储类别。",
          "verdict": "avoid",
          "outcome": "整个存储桶的变更可能增加检索费用，或无法满足尚未确认的审计访问需求。",
          "explain": "只看对象年限，无法得知检索频率、保留义务或恢复时间需求；选择类别前应先确认。"
        },
        {
          "label": "确认保留和检索需求，比较完整的存储与检索成本，再试点范围受限的生命周期规则。",
          "verdict": "best",
          "outcome": "有限范围试点可依已知需求检验成本与检索行为，再决定是否扩大转换。",
          "explain": "纳入存储、检索、最低期间和提前删除成本，再于范围受限的对象群验证规则。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "数个快照没有列出负责人，但一份恢复计划依赖最近的快照链。到期任何快照之前，负责人应先采取哪项行动？",
      "choices": [
        {
          "label": "删除没有列出负责人的快照，立即降低存储成本。",
          "verdict": "avoid",
          "outcome": "没有负责人的快照仍可能支持工作负载恢复计划，立即删除可能失去必要的恢复点。",
          "explain": "将快照对应到工作负载与恢复目标，验证必要恢复点，并在让孤立候选到期前确认负责人。"
        },
        {
          "label": "将快照对应到工作负载与恢复目标，验证必要恢复点，并在让孤立候选到期前确认负责人。",
          "verdict": "best",
          "outcome": "恢复所需的快照链会受到保护，真正孤立的候选快照则可进一步检查是否到期。",
          "explain": "套用到期政策前，依据恢复计划验证恢复点并确认负责人。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 按猜测时间表把对象移归档类，检索费超过节省。
- 忘记未完成分段上传和非现版本，它们不可见计费。
- 因删除感风险永远保留每快照，无到期策略。
- 平稳流量付按需 DynamoDB 费率，容量预留本可折扣。
- 凭习惯把 Multi AZ 和副本应用于不需要的开发工作负载。
:::

:::exam-lens 考试重点
- 写生命周期转移前测量访问模式。
- 存储计算纳入检索费、最短收费期和提前删除影响。
- 按策略到期孤儿卷、快照、版本和分段上传。
- 按实测 I/O 和流量形态选数据库定价选项。
- 按利用率数据右尺寸块卷和缓存节点。
:::

## 总结

- 存储类价格本身从不决定总成本。
- 生命周期规则必须尊重最短收费期。
- 孤儿快照和卷是纯浪费。
- Aurora I/O 优化以存储价换零 I/O 费。
- DynamoDB 计费模式跟随流量可预测性。
