---
id: sap-l-5.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.4
lang: zh-hans
title: 设计运维自动化和弹性系统：手册、自愈和事件驱动响应
summary: 手册是经评审运维代码。 尝试上限防自愈回路放大中断。 作用域角色界定自动化影响半径。 无诊断替换隐藏缺陷。 人留新颖决定，自动化留重复。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge (AWS)
  checked: 2026-12-10
  expect:
  - eventbridge
- url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
  title: What is AWS Lambda (AWS)
  checked: 2026-12-10
  expect:
  - aws lambda
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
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
运维手工重复同样事故步骤：重启挂起服务、轮换过期证书、排空队列、跨账户给机队打补丁。脚本活在一台笔记本，每执行依赖谁值班。您需要编码手册、安全自愈已知故障、把新颖决定留给人的运维自动化。
:::

## 核心知识

### 已知运维自动手册

AWS Systems Manager Automation 把手册定义为带输入、批准、重试和通知步骤的文档，在作用域 IAM 角色下跨 EC2、混合和现云实例执行。自动化替代机队补丁、轮换泄漏凭证、重启服务、收集诊断和执行域 4 灾难恢复提升步骤的控制台点击。关联调度在业务影响外运行维护窗口，批准步骤为破坏性或客户影响动作插入人工门。手册版本是代码评审基础设施，运维变更继承 IaC 纪律而非笔记本脚本。

事件驱动执行把信号连到手册。CloudWatch 告警、状态变更 EventBridge 规则和 Scheduler 调度触发 Automation 文档或 Lambda 函数做已知修复，如重启不健康目标组成员或扩队列消费者。护栏界定自动化影响半径：按标签作用域目标、最大并发、错误捕获和回滚步骤，修复不改善信号时自动停。无计数器循环重启失败服务的自动化成中断放大器，因此每自愈路径需尝试上限和升级给人。

自动化安全评审应与生产代码评审同严，因为手册以真实权限对真实机队执行。按标签选目标须对标签错误测试，因为误标开发实例入生产补丁手册成意外变更，参数校验必须拒破坏性文档空或通配目标。并发控制防重叠执行抖动告警中竞跑，幂等检查使重复执行在事件双投时安全。通知设计分离例行成功摘要和例外升级，因为被话多自动化条件到忽视的运维会漏掉一次需要他们的执行。回滚步骤需与前进步骤同样测试，包括执行中途手册演练停止。成本护栏闭环，对自动化执行量和所建自愈容量告警，防缺陷把自动化层转为无界扩缩引擎。季度评审手册、修剪过时自动化并演习危险路径的组织保持自动化为资产，而累积未评审脚本的环境终将遇公开授课的自动化事故。

### 自愈和弹性系统行为

弹性系统无需人参与从常见故障恢复。Auto Scaling 替换不健康实例，负载均衡器健康检查排空故障目标，RDS Multi AZ 区丢失故障转移，队列消费者按深度信号扩缩。应用层自愈包括连接池回收、陈旧检测缓存刷新，和无需重新部署即可停坏功能路径的功能开关熔断。基础设施模板原样重建丢失资源，是以替换而非修复恢复。这些机制在健康信号测试真实用户条件时奏效，如可观测课强调，且幸存区有替换容量时。

自动化设计区分自愈与掩盖。坏部署重复实例替换搅动容量而缺陷持续，因此基于健康替换配部署回滚信号。证书轮换自动化在到期前续期并在目标验证新证书，因为沉默轮换失败是明日中断。队列排空自动化按成本告警扩消费者到定义最大值，因为对毒消息无界消费者扩缩烧钱，死信队列却等人工检查。每自动化在 CloudTrail 和 SSM 执行历史记录其动作供事故后评审。

### 自动化之上的人工运维

自动化处理已知重复，使运维处理新颖重要事务。值班人员收到带链接仪表板执行，批准把关步骤，自动化尝试上限跳时升级。ChatOps 和事故工具以与计划自动化相同角色作用域调用手册，保持一条已审计执行路径。培训和演习日演练自动化故障模式：目标错手册、坏部署自愈回路、无关事故中 EventBridge 规则触发。调用破坏性手册访问是特权权限集，如生产访问审查。

卓越运维指标证明系统改善。度量包括平均检测时间、已知故障平均修复时间、自动化成功率、人工干预数和重复事故率。季度评审退役与环境不再匹配自动化，第二次发生后把事故手工步骤晋级手册。考试期待运维自动化答案合并 SSM Automation 和 EventBridge 触发、作用域角色、尝试上限、批准门和执行审计，人保留判断调用。该组合是具体化的卓越运维支柱。

## 实践运作方式

把前五手工事故程序编码为告警和调度触发 Automation 手册。命令块启动机队补丁手册 Automation 执行形态。

```bash
aws ssm start-automation-execution --document-name AWS-RunPatchBaseline --parameters InstanceIds=tag:LogicalEnv=prod --region us-east-1
aws events put-rule --name checkout-auto-remediation --event-pattern file://pattern.json --region us-east-1
```

步骤 1：从事故工单清点重复手工程序，按频率和风险选前五。每改写为版本化 Automation 手册，带作用域角色、目标标签、批准门和回滚步骤。

步骤 2：经 EventBridge 从 CloudWatch 告警触发已知安全修复，带尝试上限、并发上限，信号不恢复时升级值班。

步骤 3：添加自愈配对：健康基实例替换配部署回滚信号、带验证告警证书轮换、带死信检查任务队列消费者扩缩。

步骤 4：每月测自动化成功、平均修复时间和人工干预数，季度演戏危险自动化，第二次发生后把每重复手工事故步骤晋级手册。

### 对比

| 自动化模式 | 处理 | 护栏 |
| --- | --- | --- |
| 计划 Automation 手册 | 补丁、轮换和维护窗口 | 批准门和作用域目标标签 |
| 告警触发修复 | 已知服务故障恢复步骤 | 尝试上限加人工升级 |
| 基于健康替换 | 故障实例和目标 | 部署回滚信号停搅动回路 |
| 事件驱动扩缩 | 队列深度和计划需求 | 最大并发和成本告警 |
| 熔断功能开关 | 生产坏功能路径 | 标志变更审计和负责人评审 |

:::predict 告警触发的修复操作每分钟重启一次故障服务，但错误率没有下降，替换实例数量还在不断增加。自动化负责人应做什么调整？
停止重复操作，并为运行手册设置尝试次数上限、并发上限和明确的升级处理条件。在继续重启更多实例前，检查健康信号是否由部署缺陷或依赖项故障引起。使用权限范围受限的角色和目标标签，在审计历史中记录每次执行，并明确回滚或停止行为。将尚未解决的事件连同相关仪表板和运行手册信息转交人工处理。自动修复应处理已知故障模式，而不是放大未知问题。
:::

:::warning 常见误区
- 坏部署无尝试上限自动化重启回路。
- 每账户宽泛管理员角色运行手册。
- 自愈实例而隐藏持续健康检查失败的部署缺陷。
- 手册作笔记本脚本版本控制和审计外保留。
- 无批准或停条件从告警触发破坏性自动化。
:::

:::exam-lens 考试重点
- 重复程序编码为带作用域角色版本化 Automation 手册。
- 经 EventBridge 从告警和调度触发安全修复。
- 每自动化以尝试上限、并发上限和升级界定。
- 自愈配回滚信号，使缺陷浮现而非搅动。
- 测修复时间，把重复手工步骤晋级手册。
:::

## 总结

- 手册是经评审运维代码。
- 尝试上限防自愈回路放大中断。
- 作用域角色界定自动化影响半径。
- 无诊断替换隐藏缺陷。
- 人留新颖决定，自动化留重复。
