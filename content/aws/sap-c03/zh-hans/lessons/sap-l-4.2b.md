---
id: sap-l-4.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-4.2
lang: zh-hans
title: 灾难恢复实施：DNS 故障转移、跨 Region 数据与恢复手册
summary: DNS TTL 决定客户端多快遵从故障转移。 健康检查须探测真实就绪，而非端口打开。 无隔离提升冒脑裂风险。 变更控制下手册胜过即兴恢复。 返回主 Region 是设计一部分。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
  title: Creating Amazon Route 53 health checks (AWS)
  checked: 2026-12-10
  expect:
  - health checks
  - failover
- url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
  title: Choosing a routing policy (Amazon Route 53)
  checked: 2026-12-10
  expect:
  - routing policy
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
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
一份 warm standby 设计在纸面上存在于第二个 Region。年度演练期间，DNS 仍指向故障主端点二十钟，待机数据库滞后生产模式变更，运维人员从聊天消息即兴提升步骤。您需要流量故障转移、数据提升和自动手册的实施纪律，使恢复成为演练程序。
:::

## 核心知识

### 带健康检查和 TTL 设计的流量故障转移

Route 53 故障转移路由在其健康检查通过时返回主记录，失败时返回次记录。健康检查可经 HTTPS、TCP 或 HTTP 探测端点，阈值和请求间隔决定检测速度。计算健康检查组合子检查，使两 Region 双双故障等特殊条件可表达。顶点 CNAME 扁平和到负载均衡器及分发的别名记录，在端点变更间保持名称稳定。故障转移记录 TTL 值控制客户端缓存主应答多久，因此五分钟 TTL 可在正确 DNS 决定后滞留用户，而极短 TTL 增加 Route 53 查询量。

Global Accelerator 提供不同故障转移形态，带固定任播地址和端点组，权重和健康决定引导而无 DNS TTL 依赖。选 Route 53 故障转移还是 Global Accelerator，是延迟、客户端行为和端点类型决定，考试考查。任一方式，故障转移须以真实客户端演练，因为解析器缓存和应用连接池在 DNS 应答变更后仍可把流量留在故障端点。练习标准应包含连接排空和客户端重试行为。

TTL 和健康检查调优与客户端行为相互作用，演练须测量而非假定。某些堆栈中移动应用和库忽略解析器 TTL 积极缓存 DNS，连接池保持死端点打开，长时间 HTTP 连接完全无视 DNS 变更。以真实客户端和类生产连接模式的故障转移演练可暴露这些行为，随后设计增连接排空超时、客户端重试配置，并工作负载允许处缩短会话。健康检查阈值权衡检测速度与误故障转移，因为短暂丢包事件中激进三次失败规则可不必要把生产流量移到待机 Region，并负载时造脑裂隔离问题。计算健康检查帮助复合情形，如宣告主故障前同时要求应用健康和数据库就绪。提升手册还需中止标准，因为提升至超 RPO 预算的滞后，以数据丢失换停机，主库数分钟后返回时业务可能拒绝。分别记录检测时间、决定时间、提升时长和客户端观测恢复，可显示哪阶段主导每演练，改进工作针对主导阶段而非最显眼屏幕。

### 无即兴的数据提升

跨 Region 数据提升跟每存储复制机制。只读副本提升为独立主，Aurora 全球数据库次集群经故障转移控制管理，S3 复制在恢复 Region 成为读取权威，DynamoDB 全球表写入在幸存 Region 继续。Region 间模式和配置漂移是场景中沉默故障，由从相同基础设施模板和迁移流水线部署两 Region 防范，模式版本同步前进。提升手册写明确切顺序、验证查询、使提升中止的滞后阈值，和回滚意味着重新同步旧主的不可逆点。

脑裂风险须显式处理。若主 Region 是被隔离而非被销毁，两 Region 写入可分叉。提升待机前经 DNS 撤下、安全组隔离和凭证撤销来隔离旧主，防双写。active active 设计中一致性模型按设计接受分叉窗口。专业 DR 实施写明隔离步骤、提升门和返回主 Region 的重新同步程序，因为造双主的恢复以数据损坏换中断。

### 手册、自动化和演练节奏

Systems Manager Automation 手册以批准门、重试和通知编码提升步骤。基础设施流水线以与生产相同方式部署恢复环境，计划演练轮换故障组合：区丢失、Region 丢失、数据损坏恢复和仅 DNS 故障转移。每演练记录检测时间、决定时间、提升时长、提升时数据滞后和面向用户恢复时间，对目标。发现成为带负责人工单，演练所用手册版本记录，使程序本身处于变更控制。

运维就绪还覆盖人员。值班人员需要恢复账户预授权临时凭证，为客户和监管机构演练过的沟通模板，和恢复 Region 仪表板访问。演习日影响半径控制防练习变事故。考试期待 DR 答案把上一课策略选择与这些实施机制结合：健康检查 DNS、已测复制、隔离提升、自动手册和已演练目标。

## 实践运作方式

把提升自动化为手册，隔离旧主，一起演练 DNS 加数据故障转移。命令块创建主端点所用 Route 53 健康检查参数形态。

```bash
aws route53 create-health-check --caller-reference payments-primary-2026 --health-check-config Type=HTTPS,FullName=payments.example.com,ResourcePath=/health,Port=443,FailureThreshold=3,RequestInterval=30,MeasureLatency=true
```

步骤 1：发布三十到六十秒 TTL 故障转移记录，健康检查探测真实就绪端点，健康检查状态变更告警进事故渠道。

步骤 2：从一流水线部署两 Region，按相同时间表对待机数据存储应用模式迁移，持续告警相对 RPO 预算的复制滞后。

步骤 3：把提升编码进 Systems Manager Automation 手册：隔离主库，验证滞后，提升数据存储，扩待机层，切 DNS 权重，跑冒烟测试，每门通知相关方。

步骤 4：季度以轮换情形演练，计时每阶段，把缺口归档为流水线或手册变更。演练后演练返回主 Region，包括待机 Region 所取写入重新同步。

### 对比

| 恢复要素 | 防的故障 | 演练证据 |
| --- | --- | --- |
| 短 TTL 故障转移记录 | 用户缓存故障主端点 | 客户端测故障转移时长 |
| 计算健康检查 | 单探测路径误故障转移 | 健康检查状态时间线 |
| 提升前隔离 | 两 Region 脑裂写入 | 旧主隔离记录 |
| 两 Region 同流水线 | 待机模式漂移 | 部署版本平价报告 |
| 自动提升手册 | 压力下即兴步骤 | 计时手册执行日志 |

:::predict 区域演练期间，Route 53 运行状况检查因备用端口开放而通过，但应用是否就绪尚不清楚，复制延迟为 22 分钟，超过 15 分钟的 RPO。运维人员是否应提升备用环境？
不应。端口开放不能证明应用已就绪，而且实测延迟超过了可接受的数据丢失目标。主环境应继续作为权威数据源，同时由团队验证应用就绪情况并调查延迟。遵循运行手册中的中止阈值，在任何提升操作前隔离旧主环境；只有数据负责人接受实测状态符合 RPO 门槛后才可提升。分别记录检测、决策、提升和客户端恢复时间。仅更改 DNS 无法让不安全的数据提升变得安全。
:::

```oca-lab
{
  "id": "sap-c03-dns-recovery-gate",
  "type": "branch",
  "title": "以就绪状态和数据安全作为区域提升的门槛",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "备用端口有响应，但尚未检查就绪端点，复制延迟为 22 分钟，超过 15 分钟的 RPO。事件负责人应怎么做？",
      "choices": [
        {
          "label": "让主环境继续作为权威数据源，验证应用就绪情况，并解决延迟，或明确接受符合 RPO 门槛的延迟。",
          "verdict": "best",
          "outcome": "团队在检查服务就绪情况和实测恢复点时，仍保留已知的数据权威源。",
          "explain": "提升操作必须同时满足应用就绪和数据状态可接受。将实测延迟与 RPO 阈值比较，并在继续操作前记录负责人的决定。",
          "next": "second"
        },
        {
          "label": "现在就提升，因为 DNS 运行状况检查发现端口开放。",
          "verdict": "avoid",
          "outcome": "流量可能会到达尚未就绪的应用，同时提升操作超出可接受的数据丢失时限。",
          "explain": "端口探测不能证明应用已就绪，22 分钟的延迟也超出 15 分钟的 RPO。应暂停提升，直到满足运行手册中的门槛。"
        }
      ]
    },
    "second": {
      "prompt": "运维人员准备备用环境时，主区域又开始响应。在备用环境接受写入前必须做什么？",
      "choices": [
        {
          "label": "按照获批的隔离步骤隔离旧主环境，然后遵循提升运行手册并验证新的写入端。",
          "verdict": "best",
          "outcome": "转换期间只能有一个区域获准接受写入。",
          "explain": "重新接入但仍处于网络分区状态的主环境可能产生分歧写入。运行手册必须要求在提升备用环境前隔离旧写入端，然后验证选定的写入端和应用路径。"
        },
        {
          "label": "让两个区域都接受写入，等 DNS 缓存过期后再比较记录。",
          "verdict": "avoid",
          "outcome": "恢复过程可能在客户端统一到一个端点前产生脑裂数据。",
          "explain": "DNS TTL 不能隔离数据库写入端。提升前应执行获批的隔离步骤，防止并发写入。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 故障转移记录设长 TTL，用户滞留故障端点却怪 DNS。
- 提升模式滞后未应用迁移的生产的待机。
- 未隔离被分区主就提升，造分叉写入。
- 提升步骤留在聊天消息，而非版本化手册。
- 只演数据库恢复，DNS 和应用扩缩未测。
:::

:::exam-lens 考试重点
- 以健康检查和短 TTL 值驱动流量故障转移。
- 从一流水线部署迁移两 Region 防漂移。
- 待机提升前先隔离旧主。
- 在自动手册中编码提升、冒烟测试和通知。
- 演练全路径并记录逐阶段达成目标。
:::

## 总结

- DNS TTL 决定客户端多快遵从故障转移。
- 健康检查须探测真实就绪，而非端口打开。
- 无隔离提升冒脑裂风险。
- 变更控制下手册胜过即兴恢复。
- 返回主 Region 是设计一部分。
