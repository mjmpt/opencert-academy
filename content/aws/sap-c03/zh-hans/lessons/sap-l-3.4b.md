---
id: sap-l-3.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.4
lang: zh-hans
title: 存储和数据库成本架构：端到端分层系统
summary: 分层把保留时间与访问频率结合。 每副本位置属于同一矩阵。 闲置仓库和开发容量是调度浪费。 备份副本像主副本一样需要生命周期和到期。 按期删除是成本和风险控制。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
  title: What is Amazon Redshift (AWS)
  checked: 2026-12-10
  expect:
  - redshift
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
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
一个数据平台把原始文件落到 S3，热存七年，每夜复制到始终开启集群的 Redshift，跨 Region 双重备份每快照，自事务数据库服务报表 API。总存储和数据库支出增长，却无人能说每数据集保留需要。您需要端到端分层设计，每层以所述保留和访问需要赚得其成本。
:::

## 核心知识

### 按保留和访问共同分层数据

存储分层结合两轴：数据须保留多久、访问多频繁。热点运营数据现服务用户，属于快速定价层且短保留。温暖分析数据服务报表数月，属于低频存储类或存储优化仓库容量。冷档案数据服务审计和法律保留，属于接受检索延迟的 Glacier 类，或带生命周期到期的备份保管库。过期数据无处可放，其删除须计划，因为超需要保留付存储成本，同时增大泄露和发现范围。

端到端分层先在选工具前给每数据集的保留和访问矩阵一行。法规保留记录在需要不可变处得到归档层加 Object Lock。遥测和日志先短热保留，转低频，再到期，因为日志价值衰减快于日志量增长。媒体原片留更便宜类，衍生件和热点代理服务剪辑。该矩阵是工程以生命周期规则、备份计划和仓库调度实现的财务与合规工件，业务保留规则变更时评审，而不是平台上线时一次。

保留矩阵当以业务语言描述、工具无法执行的数据集时会失败。每矩阵行必须转为可强制设置：具名桶前缀的 S3 生命周期规则、按标签选备份计划、仓库暂停调度，和驻留允许的目的 Region 复制规则。自动验证闭合回路，因为矩阵声称三十天日志到期而生命周期规则只覆盖三日志桶中一，产生不合规存储上的合规文书。按数据集成本报告于是证明矩阵节省如其声称，存储类和备份副本经矩阵分配的相同标签归因。评审触发也需要运行定义，如以存储类分析测量的访问模式转移，而非年度意见调查。删除验证属同一周期，抽样主、副本、备份和分析副本上的过期数据集，证明到期确实处处发生。运行此季度回路的环境把分层当活控制系统，而上线时设一次生命周期规则的环境，随每原设计外到达的新数据集累积昂贵例外。

### 仓库和数据库容量调度

Amazon Redshift 成本在预置集群下随节点小时变化，在无服务器模式下随托管存储和计算用量变化，因此始终开启开发或夜间报表集群每夜为闲置小时付费。使用窗口外暂停集群，把负载排进批处理窗口，分离生产服务容量和开发容量，是直接架构节省。RA3 实例带托管存储层和稠密计算形态的选择，跟系统表测量的数据量和查询模式。并发扩缩和工作负载管理设置影响给定查询模式需要多少容量，在不改变保留下改变账单。

运营数据库循同样调度诚实。全月全时运行的开发测试实例按生产定价，服务却只一小部分价值。工作时间外启停调度、非生产小形态、用生产快照刷新代替永久只读副本，大幅削减非生产环境。Aurora 无服务器版本和 DynamoDB 低频访问表把模式扩展到可变工作负载。考试期待成本答案点名调度实际减少的计量，如节点小时，而非把生命周期当通用咒语。

### 作为定价分层决定的备份副本

备份是带恢复目的的存储，因此备份分层跟每数据集恢复目标。AWS Backup 计划表达保留、转更冷保管库存储的生命周期，以及跨账户或跨 Region 复制规则。每备份复制到第二 Region 使备份存储成本翻倍，并支持 Region 丢失恢复，这是恢复目标要求数据集正确、能重建的开发数据浪费。EBS 卷快照副本、RDS 自动备份、DynamoDB 时间点恢复窗口和 S3 复制各带独立收费，分层矩阵须承认。恢复测试反馈进分层。从 Glacier 类保管库季度恢复的数据集有已证明冷路径，恢复将错过目标的数据集需要更温暖副本或复制。删除调度必须对齐副本：到期主副本而被遗忘跨 Region 备份副本残留，使受监管数据超政策保留并持续付费。因此专业存储成本设计维护一张矩阵，覆盖主存储类、仓库容量调度、备份保留和副本、复制范围和到期，由财务、合规和平台负责人共同评审。

## 实践运作方式

按数据集构建分层矩阵，以生命周期规则、备份计划和仓库调度强制。命令块列出 Redshift 集群以便调度或暂停闲置容量。

```bash
aws redshift describe-clusters --region us-east-1
aws backup list-backup-plans --region us-east-1
```

步骤 1：清点数据集，包括负责人、所需保留、实测访问频率、恢复目标和当前层位置，包括每备份和副本。

步骤 2：按数据集行设 S3 生命周期转移和到期，冷母带移到已证明档案类，计划自动结束热保留的日志到期。

步骤 3：把 Redshift 开发和报表容量排进使用窗口，窗口外暂停集群，按仓库系统表查询历史右尺寸生产容量。

步骤 4：把 AWS Backup 保管库生命周期和复制规则对齐同一矩阵，跨 Region 删除过期副本，按调度启停非生产数据库，并演练一次冷恢复证明档案路径。

### 对比

| 数据集类 | 分层模式 | 评审触发 |
| --- | --- | --- |
| 热点运营记录 | 频繁访问类配短运营保留 | 访问模式可测冷却 |
| 温暖报表数据 | 低频访问或计划仓库容量 | 报告节奏或保留规则变更 |
| 冷审计档案 | Glacier 类，需要处 Object Lock | 法律保留到期 |
| 逐数据集备份 | 与恢复目标匹配的保管库生命周期 | 恢复测试证明更冷路径可行 |
| 过期数据 | 每副本位置计划删除 | 无需评审，删除即政策 |

:::predict 备份检查发现数个旧快照没有连结的工作负载负责人，但一个生产系统的恢复计划仍需要近期恢复点。安全的成本措施是什么？
将每个快照对应到工作负载与恢复需求，保留批准政策要求的恢复点，并在让未连结副本到期前请负责人确认。先以恢复测试确认保留的快照链符合恢复目标，再套用生命周期控制。
:::

:::warning 常见误区
- 分层主存储桶，而被遗忘跨 Region 备份副本持续计费。
- 夜间报表集群全天候运行，包括闲置夜晚。
- 非生产数据库因惯性按生产尺寸和调度保留。
- 从未在任何位置计划删除，超保留期保留数据。
- 选归档层，却不证明恢复路径和检索时间。
:::

:::exam-lens 考试重点
- 建一张保留和访问矩阵，覆盖主、仓库、备份和副本。
- 以生命周期规则、备份保管库策略和容量调度强制层。
- 按实际使用窗口为仓库和数据库容量定价。
- 保留结束时每位置到期数据。
- 证明冷恢复，使归档节省真实。
:::

## 总结

- 分层把保留时间与访问频率结合。
- 每副本位置属于同一矩阵。
- 闲置仓库和开发容量是调度浪费。
- 备份副本像主副本一样需要生命周期和到期。
- 按期删除是成本和风险控制。
