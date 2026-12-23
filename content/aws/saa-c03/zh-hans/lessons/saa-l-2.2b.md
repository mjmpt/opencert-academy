---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: zh-hans
title: "灾难恢复策略：RPO、RTO 与四种 DR 模式"
summary: "选择恢复策略，并在区域级演练中验证其恢复点和服务恢复时间。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---



:::brief 预约服务必须在一小时内恢复
一家医院集团在法兰克福区域运行患者预约系统。对于区域级中断，业务部门将恢复点目标设为五分钟，将恢复时间目标设为一小时。目前，系统每晚运行备份，并将备份保存在法兰克福。恢复负责人需要选择一个策略，端到端验证一次恢复的预约，并通知接待人员何时可以接受新预约。
:::

## 设计恢复环境之前明确两个时间目标

恢复点目标 (RPO) 衡量业务可以接受的数据丢失量，以中断之前的一段时间表示。如果模拟中断开始于 14:00 UTC，五分钟的目标要求至少能恢复到 13:55 的数据变更。如果更早的事务也完整保留，恢复数据库中一条创建于 13:57 的记录才有证明价值。在测试数据中按顺序写入标记记录，检查最后一个可恢复的时间点，并确认中间是否有缺失。检查范围应包括预约详情和完成预约所需的相关事件。

恢复时间目标 (RTO) 是从中断到恢复约定服务水平所允许的时间。即使操作人员在 14:06 才看到告警，也要从 14:00 开始计时。这个时间包括检测、决策、资源准备、应用程序检查，以及客户端重新获得服务。记录系统在恢复区域以约定负载首次完成预约流程的时间。数据库进入可用状态是其中的一个环节。

为各个目标明确适用范围。预约服务可以将提醒邮件推迟半天，同时只允许一小时的预约中断。在这种情况下，提醒队列需要单独的恢复要求和重放步骤。为应对整个区域的中断，应将基础设施定义、应用程序镜像、身份配置和运行手册放在恢复环境可以访问的位置。

## 确定哪些组件必须提前运行

[AWS 灾难恢复白皮书](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) 对比了四种模式。实际的 RTO 和 RPO 因工作负载而异。通过演练测量实施方案是否满足目标。

| 策略 | 中断前准备的内容 | 恢复用户服务所需的操作 |
|---|---|---|
| 备份与恢复 | 可恢复的数据，以及重建环境的方式 | 恢复数据，部署环境，并在引导用户访问之前测试应用程序 |
| Pilot light | 复制的数据和接收数据所需的核心基础设施 | 部署或启动应用程序组件，启用恢复的数据并扩展容量 |
| Warm standby | 以较低容量运行的完整环境 | 根据恢复场景调整数据访问，并扩展到生产需求所需的容量 |
| 多站点双活 | 多个站点已处理生产流量 | 按现有写入和一致性设计调整容量及流量 |

Pilot light 在站点可以处理请求之前需要启动应用程序组件。Warm standby 已经可以在较低容量下处理请求。在单 writer 数据库设计中，只要 writer 仍在主区域，备用环境就可能执行读取与运行状况检查。分类时还要确认工作负载需要的写入路径如何恢复。如果必须提升副本才能接收预约，这一步也需要计时。多站点双活架构需要明确管理写入的站点或提供支持应用程序并发模式的数据层。把流量发往两个区域本身无法解决同一条预约被并发修改的问题。

比较低容量备用系统的成本与 pilot light 的演练结果。假设已经复制了数据，准备计算资源需要二十分钟，还要计入其余步骤。十分钟用于决策、十分钟用于恢复数据、二十分钟用于客户端检查，合计正好一小时。将这些时间写进运行手册，并明确每一步的负责人。如果 pilot light 在多次演练中的启动时间过长或不稳定，可以保留一个以较低容量运行的备用环境。

AWS Elastic Disaster Recovery 持续将源服务器数据复制到暂存区域，并可按需启动恢复实例。以服务器为恢复单位时，可以使用该服务。测量恢复后服务器使用的依赖项，包括对共享服务的访问和流量进入系统的方式。AWS Backup 可以自动执行计划备份，以及受支持的副本复制或恢复操作。复制让副本保持较新，同时也可能传播误删操作。恢复点提供可供检查和恢复的历史数据状态。

## 查阅恢复测试记录并检查应用程序

[AWS Backup 恢复测试](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) 支持按计划将适用资源从恢复点还原，并记录恢复任务和完成时间。可选的独立验证可以记录恢复数据是否通过检查。如果测试环境中已经有恢复测试任务，请在任务所在的区域进行查询。以下只读命令从 [AWS CLI 参考](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html) 定义的响应中选择部分字段。将示例任务 ID 替换为实际值。

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

记录任务创建和完成的时间。验证结果存在时，将它与实际的数据检查一起查看。在验证窗口结束、测试资源可被清理之前，在隔离的恢复资源上进行检查。使用虚构的预约数据。确认已知的标记记录都存在，预约程序可以打开记录，而且在测试资源支持的情况下能够创建并读取一条可丢弃的预约。保留恢复数据的时间和成功预约的时间。

如果任务成功但验证失败，请检查数据选择、缺少的依赖项和应用程序配置。如果恢复任务在验证应用程序之前就失败了，请获取任务错误。再次测试之前，核对资源要求和恢复点。

## 计算区域级演练的结果

这个模拟演练将 AWS 灾难恢复模式应用到医院的需求。时间戳是虚构的练习观测值。要了解自己的恢复时间，需要在适用的环境中测量。

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "测量两个恢复目标",
  "caption": "根据 AWS 灾难恢复白皮书改编的医院模拟演练。",
  "trademark": "AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无关联。",
  "nodes": [
    {
      "id": "outage",
      "label": "中断",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "验证恢复点",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "启用恢复端点",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "通过客户端完成预约",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "开始计算 RTO",
      "note": "中断于 14:00 UTC 开始。将检测和批准所需的时间计入测量。",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "测量恢复的数据",
      "note": "验证的恢复点为 13:56 UTC。相差四分钟，满足五分钟的 RPO。",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "验证恢复端点",
      "note": "团队于 14:46 UTC 验证在恢复区域写入数据，并启用流量切换。",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "测量服务恢复时间",
      "note": "外部探测端于 14:52 UTC 以约定的服务水平完成预约。52 分钟的 RTO 满足一小时的目标。",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

切换用户流量前，检查选定的时间点、可写入的端点以及仍可用的依赖项。通过使用日常 DNS 解析器的客户端演练 Route 53 变更。一些客户端可能仍缓存之前的 DNS 应答。还要检查操作人员如何阻止向原主区域写入，以及在恢复原有流量前如何核对已经接受的写入。确认恢复环境中的应用程序容量、相关区域服务配额，以及合作方访问控制。

如果之后的一次演练在 43 分钟内恢复服务，却只能恢复到 13:52，就满足了一小时的 RTO，但超出五分钟的 RPO 三分钟。团队应该调查最新可用副本和中断之间的差距。增加 Web 层容量可以缩短恢复服务的时间。减少数据丢失则要改进数据捕获与恢复过程。

:::exam-lens 根据要求衡量成本和恢复工作
如果题目允许用几小时重新部署环境，请检查定期创建的恢复点能否满足数据丢失目标。如果服务要更快恢复，请确认哪些组件已在恢复站点运行，哪些仍需启动或扩容。分别对照目标测量数据恢复点和完成客户端操作所需的时间。
:::
