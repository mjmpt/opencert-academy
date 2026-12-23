---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: zh-hans
title: "数据库性能：只读副本、缓存、连接管理与迁移"
summary: "使用查询与连接证据诊断数据库压力，并验证读取路径和迁移割接。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 假日促销开始时票价搜索卡顿
一家旅游网站在促销开始时迎来平时十倍的流量。搜索请求反复获取相同路线，应用不断新建数据库连接。支付团队还发现，购买成功后预订摘要可能短暂显示旧状态。另有一座报表数据库计划从 Oracle 迁移到 Aurora PostgreSQL。变更工单要求为性能改进和迁移提供证据。
:::

## 分别诊断查询、读取路径和连接池

对于受支持的数据库，使用 CloudWatch Database Insights 检查负载何时上升以及哪些操作造成影响。将数据库负载和等待情况与应用延迟及错误率比较。如果某条 SQL 占用的数据库工作量明显偏高，应检查查询计划和数据访问方式。若大量重复票价搜索造成负载，可为允许短暂过期的路线测试有界缓存。若查询读取许多不同记录且能够容忍复制延迟，可将合适工作发送到只读节点。如果数据库实际工作不多，但连接数上升，应先测量连接获取和复用，再考虑扩充计算资源。

| 现象 | 待测变更 | 证据 |
|---|---|---|
| 大量相同读取 | ElastiCache 等应用缓存 | 在可接受陈旧度下读取负载下降 |
| 大量可容忍延迟的不同读取 | 只读副本或 Aurora reader endpoint | 报表吞吐和副本延迟符合要求 |
| 每个请求都创建新的数据库会话 | RDS Proxy 或应用连接池 | 相同应用吞吐下数据库会话减少 |
| 提交后读取摘要时响应迟缓 | 从 writer 读取权威结果 | 确认信息反映已存储预订 |
| 引擎迁移中需要复制变更 | 配合兼容 schema 转换和 CDC 的 DMS | 割接前对账目标数据并测量延迟 |

RDS DB instance read replica 以异步方式接收更新。它可分担读取工作，繁忙时也会产生复制延迟。Aurora reader endpoint 会将连接分发给符合条件的 reader。检查客户端连接池行为，避免少数长连接将大量查询集中到一个 reader。Reader endpoint 不保证预订确认能读到刚写入的数据。应从 writer 读取已提交预订，或返回原始事务中的权威值。对于能容忍实测延迟的搜索和报表，可使用副本。

## 限制缓存过期结果的影响

如果业务允许票价陈旧 120 秒，应按决定结果的请求输入缓存响应。路线缓存键可能要区分舱位、币种和出行日期。缓存中的旧票价过期前若发生调价，搜索仍可能返回旧金额。购买时应确认当前票价，并在收款前向旅客说明变化。测量命中率，以及冷启动后读取源数据的次数。热门缓存条目同时过期时，源端可能突然收到大量读取。

DynamoDB Accelerator（DAX）使用内存缓存重复的 DynamoDB 访问。最终一致请求命中缓存时可降低延迟。DAX 会将强一致读取转发给 DynamoDB，不缓存其响应；它也可能缓存空响应。如果读取者在项目写入前查询到不存在，应测试后续请求何时能看到新项目。根据一致性要求和冷热访问模式选择缓存，并测量端到端响应。

假设预订网站每分钟处理 1,000 次可缓存路线搜索，其中稳定时段有 800 次复用票价响应。加上重载或未缓存操作之前，底层数据存储约需处理 200 次查询。促销开始时冷缓存可能让大多数搜索先访问数据存储，直到填充条目。测试中可预热典型路线，并比较条目过期时的负载。预订确认检查应与票价搜索结果分开，以便区分搜索缓存带来的表面改善和实际预订效果。

## 使用文档化 CLI 示例验证 RDS Proxy 目标

[RDS Proxy 排障指南](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) 使用 `describe-db-proxy-targets` 检查代理与数据库的连接。下面的只读改编选择目标标识、角色和健康状态。将 proxy 名称和 Region 换成 sandbox 中现有的值。

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

下面的模拟投影显示，已注册 writer 对代理可用。健康状态本身不能证明预订客户端能够连接代理，也不能证明 writer 满足查询延迟要求。

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy 维护可复用的数据库连接。应用的某些行为会将会话固定到数据库连接。在依赖连接池吸收峰值前，应使用真实驱动程序和查询模式测量数据库连接数及应用连接等待。在 sandbox 中，用相同突发负载比较直连和预期 proxy endpoint。然后执行有代表性的预订结账，并确认数据库 endpoint 在获批故障转移后变化时，结账仍能完成。

如果数据库有 300 个会话，使用代理后降至 100 个，并且网站完成的预订数相同，应检查连接等待和错误，确认演练全程都维持改善。前层等待时间变长，可能让数据库看起来较空闲，但客户端却超时。若完成预订时连接丢失，应使用稳定预订 ID 检查事务是否已提交，再决定是否重试结账。这一查询决定应用如何回复客户以及是否需要重试。

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "追踪经过 proxy 的预订请求",
  "caption": "基于 AWS RDS Proxy 排障指南的模拟调查。",
  "trademark": "Amazon RDS 和 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关联。",
  "nodes": [
    {
      "id": "app",
      "label": "应用程序",
      "sub": "连接到 proxy endpoint"
    },
    {
      "id": "pool",
      "label": "连接池",
      "sub": "检查等待和会话固定"
    },
    {
      "id": "writer",
      "label": "数据库 writer",
      "sub": "检查 TargetHealth"
    },
    {
      "id": "booking",
      "label": "预订结果",
      "sub": "确认已提交订单"
    }
  ],
  "steps": [
    {
      "label": "检查客户端 endpoint",
      "note": "连接设置必须使用预期的 proxy endpoint。目标有效并不代表此客户端路径一定可达。",
      "activeNodes": [
        "app"
      ]
    },
    {
      "label": "在负载下测量连接池",
      "note": "比较数据库连接数和应用连接等待。更多会话固定会减少可复用连接。",
      "activeNodes": [
        "pool"
      ]
    },
    {
      "label": "读取目标状态",
      "note": "检查 writer 的 TargetHealth。AVAILABLE 表示 proxy 能连接目标。",
      "activeNodes": [
        "writer"
      ]
    },
    {
      "label": "验证事务",
      "note": "使用预订唯一标识，确认应用恰好提交了预期购买。",
      "activeNodes": [
        "booking"
      ]
    }
  ]
}
```

## 停止源库前先验证迁移

Oracle 迁移至 Aurora PostgreSQL 前，应评估 schema 和存储过程兼容性。AWS DMS Schema Conversion 可辅助转换受支持对象，并报告需要手动更改的项目。对于受支持的引擎和配置，全量加载配合变更数据捕获（CDC）可在初始传输后持续应用源端变更。测量源端和目标端延迟。目标 schema 和数据通过割接检查前，保持应用流量在源端。

适用时使用 [AWS DMS 数据验证](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html)，并独立检查业务总额和代表性记录。割接时按约定流程暂停写入，确认变更已到达目标，再使用已知结果测试报表。记录延迟、数据差异和是否继续的决定。如果测试失败，应按已演练的源端恢复计划操作，并核实割接窗口中写入目标的数据如何处理。已配置的复制任务可缩短停机，但割接时间仍取决于验证和重连应用所需的工作。

针对报表数据库，按日期和币种比较售出票数，并对比已确认购买总额。源端测试集中应包含一笔迟到预订和一笔取消预订。检查转换后查询中的等价谓词，并使用相同源端截止时间比较结果。即使副本追上进度后仍有数量差异，也可能说明 schema 转换改变了源端筛选或时区处理。

:::exam-lens 针对观测到的瓶颈选择变更
数据库调优使用查询证据；重复读取使用缓存；能容忍延迟的读取负载使用 reader；连接压力使用 proxy。迁移应区分 schema 转换、记录搬迁、变更应用，以及新读写路径的验证。
:::
