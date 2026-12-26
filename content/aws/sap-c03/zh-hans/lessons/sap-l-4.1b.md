---
id: sap-l-4.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.1
lang: zh-hans
title: 迁移执行：复制工具、数据迁移与切换规划
summary: 测试切换就是迁移，生产切换是重复表演。 DMS 全量后经变更复制保持目标最新。 DataSync 调度保护受限链路。 事实来源切换时恰好移动一次。 回滚在接受记录前保持可用。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/mgn/latest/ug/getting-started.html
  title: AWS Transform MGN getting started (AWS)
  checked: 2026-12-10
  expect:
  - migration
- url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
  title: What is AWS Database Migration Service (AWS)
  checked: 2026-12-10
  expect:
  - database migration service
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/what-is-AWS-Snowball.html
  title: What is Snowball Edge (AWS Snowball Edge Developer Guide)
  checked: 2026-12-10
  expect:
  - snowball edge
- url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
  title: AWS Snowball Edge availability change
  checked: 2026-12-23
  expect:
  - no longer available to new customers
  - Data Transfer Terminal
- url: https://aws.amazon.com/data-transfer-terminal/
  title: AWS Data Transfer Terminal (AWS)
  checked: 2026-12-10
  expect:
  - data transfer terminal
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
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
一家制造商三波次把 40 台服务器和 6 TB 数据库迁移到 AWS。首次复制测试链路饱和，数据库切换计划假定无演练周末，文件共享到达时无完整性校验。您需要服务器复制、数据库迁移和文件数据搬运的执行设计，每波次带演练切换和回滚。
:::

## 核心知识

### 用应用迁移服务复制服务器

AWS 应用迁移复制持续把源服务器复制到 AWS，使切换在测试后以最小停机启动已迁移实例。源服务器上复制代理流块级变更，测试实例在 AWS 网络验证应用，切换提升已测实例，源系统在退役批准前作回滚路径。演练是核心方法：每波次跑测试切换，应用负责人验证功能、性能和集成，然后才生产窗口。带宽限流在复制期间保护生产链路，安静窗口调度初始复制可防场景饱和。

服务器迁移工具适合大体不变移动工作负载的重新置平台模式。目标子网、实例类型、IAM 角色和标签在启动模板中标准化，使波次机械重复。启动后自动化应用落地基线预期的补丁、监控代理和配置标准。商用操作系统和数据库许可约束须每工作负载在复制开始前解决，因为技术成功复制未许可工作负载，在审计发现便是计划失败。

切换演练指标揭示架构图隐藏的风险。切换演练时复制滞后预测生产数据丢失敞口，测试实例性能预测目标形态是否充足，冒烟测试时长预测维护窗口是否现实。记录每波数字的团队可据证据调限流、实例形态和窗口长，只记成功失败的团队在生产规模重复同样意外。模式变更控制应同等严谨，因为截止压力下应用团队要求迁移中途模式变更，会在仅验证时才发现的方式破坏复制任务。作为波次门沟通的变更冻结，带经数据库负责人路由的紧急例外，保护复制投资。许可验证也属演练，确认目标许可状态再切换，而不是生产流量到达时才发现商用约束。回滚演练完成该组，以同样诚实计时返回路径。通过这些门的波次把已测量风险带入生产，这正是迁移工厂与一列满怀希望周末的区别。

### 用持续复制迁移数据库

AWS Database Migration Service 用持续复制把数据库在引擎间、本地到 AWS 迁移，源端点经复制实例到目标。全量加载加变更数据捕获，在源继续服务生产时保持目标最新。异构移动模式转换、行数和校验和验证规则，以及大对象和不支持类型处理，切换前设计和测试。DMS Serverless 许多情形免除操作者复制实例尺寸，目标在 RDS、Aurora 和 DynamoDB 兼容目标的选择跟随评估模式决定。

切换排序保护数据。按计划静默或排空应用写入，把复制滞后驱到零并验证，连接字符串和 DNS 切到目标，跑冒烟测试，源在业务接受通过前保持回滚可用。演练切换测量最大滞后、应用停机和回滚时间，成波次门数字。迁移窗口模式漂移由源模式变更冻结控制，因为中途列变更会在切换时才显形破坏复制任务。

### 大规模文件和对象数据搬运

AWS DataSync 在本地存储和 AWS 服务间以调度、带宽限制、传输加密和完整性验证搬运文件和对象数据。它适合经现有链路持续同步和计划大批量搬运。网络传输时间和成本不实际的极大一次移动，历史 AWS Snow 系列物理转移设备曾离线搬数据，现行 AWS 指引指示新客户在线传输用 DataSync、安全物理转移用 Data Transfer Terminal，因此可用性和正确物理选项须设计时确认，不从旧学习材料假定。S3 清单和批操作验证对象迁移到达数和校验和。

数据搬运设计写明每阶段事实来源。切换前源为权威，目标是经计数和样本验证的副本。切换期间写入一次性移目标，源冻结。接受后目标为权威，源退役跟随保留批准。带宽预算是计划部分：初始加载、持续变更率和切换增量分别测量，因为能处理每日增量的链路仍可能失败初始加载窗口。完整性验证闭环，因为仅报告成功、无行、对象或校验和验证的转移，未证明迁移。

## 实践运作方式

演练每波次：复制，按计划带负责人测试切换，测量滞后和回滚，再切生产。命令块描述 DMS 复制任务，使滞后和状态可在切换前设门。

```bash
aws dms describe-replication-tasks --filters Name=replication-task-status,Values=running --region us-east-1
aws datasync list-task-executions --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

步骤 1：测量每波次初始加载大小、每日变更率和可用带宽。安静窗口调度初始复制，限流保护生产流量，确认链路能带余量维持持续增量。

步骤 2：配置服务器复制和验证启用 DMS 任务。跑隔离目标子网测试切换，与负责人验证应用，记录每波次复制滞后、测试时长和缺陷。

步骤 3：切换窗口内冻结源模式变更，按手册排空写入，把复制滞后驱零，切 DNS 和连接配置，按商定检查跑冒烟测试。

步骤 4：回滚保持到业务接受通过且回滚窗口按决定记录到期。保留和许可义务满足后才退役源，并对就绪门归档波次证据。

### 对比

| 搬运需要 | 工具模式 | 切换前门 |
| --- | --- | --- |
| 服务器搬迁并运行 | 持续服务器复制到测试实例 | 应用负责人验证测试切换 |
| 数据库引擎移动 | DMS 全量加持续复制 | 零滞后且验证规则通过 |
| 文件共享和对象大批量 | 带验证计划 DataSync 同步 | 对象数和校验和匹配 |
| 极大离线转移 | 确认当前物理转移选项 | 设计时查设备可用性 |
| 波次回滚 | 源保留到接受通过 | 计时步骤演练回滚 |

:::predict 数据库演练记录到非零复制延迟，应用程序负责人尚未完成目标端冒烟测试，而源端仍可用。团队应切换正式流量吗？
不应。保持源端为正式权威来源，处理或纳入复制延迟的考量，并在演练中完成负责人的冒烟测试。只有在约定的延迟、验证与回滚关卡都通过后才切换，并保留源端直到验收完成。
:::

:::warning 常见误区
- 未带负责人演练就按周末计划把生产切走。
- 业务时段无限流初始复制饱和生产链路。
- 迁移中途改源数据库模式，破坏复制任务。
- 凭任务状态宣称转移成功，无计数或校验和验证。
- 新设计从旧材料假定物理转移设备可用。
:::

:::exam-lens 考试重点
- 持续复制，并逐波次演练测试切换。
- 数据库用 DMS 全量加变更捕获并验证。
- 初始加载带宽与持续增量分开预算。
- 以计数、校验和和负责人冒烟测试验证完整性。
- 按滞后、演练和回滚证据设切换门。
:::

## 总结

- 测试切换就是迁移，生产切换是重复表演。
- DMS 全量后经变更复制保持目标最新。
- DataSync 调度保护受限链路。
- 事实来源切换时恰好移动一次。
- 回滚在接受记录前保持可用。
