---
id: awsdop-l-032
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-2
lang: zh-hans
title: 选择并诊断 EC2 自动恢复
summary: 将 EC2 状态信号与适当的恢复操作匹配，并调查故障。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements
  checked: '2026-12-13'
  expect:
  - Implement configuration changes in response to events
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/cloudwatch-recovery.html
  title: Configure CloudWatch action based recovery on an EC2 instance
  checked: '2026-12-13'
  expect:
  - StatusCheckFailed_System
  - instance is in the running state
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-actions.html
  title: CloudWatch alarm actions
  checked: '2026-12-13'
  expect:
  - actions happen only on state transitions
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
一家媒体公司运行着一个有状态的报告实例，在主机出现问题时必须保留其实例 ID 和网络身份。在一次维护审查中，运维人员发现某个告警监控的是通用 CPU 指标，并且每当主机繁忙时就尝试恢复。他们需要区分主机故障与客户机操作系统故障，并配置与实际信号相匹配的响应。
:::

## 需要了解的内容

### 查看失败的状态检查
EC2 状态检查会显示不同层级的故障。系统状态检查涉及使用实例所需的 AWS 基础设施。实例状态检查评估实例软件以及从实例进行网络访问的情况。附加的 EBS 状态检查报告卷故障。这些信号对应的可能责任方和补救措施各不相同。笼统的“实例运行状况不佳”标签会丢失有用的诊断信息。

基于 CloudWatch 操作的恢复旨在应对导致系统状态检查失败的底层硬件或软件问题。其告警监控 `StatusCheckFailed_System`。如果已配置且受支持，恢复操作会尝试将运行中的实例迁移到其他硬件。它会保留 EC2 文档中所述的实例身份和网络地址，但恢复期间内存中的数据会丢失。

实例状态检查失败表明问题可能出在客户机或其配置上。请调查操作系统的可访问性、启动日志、资源耗尽情况和网络配置。确认是实例运行状况问题时，重启操作可能适用，但不会将实例迁移到其他主机。系统故障和实例故障不能仅仅因为都会影响可用性就视为相同问题。

### 选择清楚了解其限制的响应
恢复有适用条件。实例必须处于运行状态，实例类型必须支持恢复，并且必须有可用的替换容量。服务事件或容量限制可能会阻止恢复。达到每日恢复尝试次数上限也是文档所述的失败条件。因此，已配置的操作只是自动尝试，并不能保证恢复。

CloudWatch 告警操作通常在状态转换时运行。告警持续处于 ALARM 状态时，操作不会因此不断重复。恢复工作流还应通知运维人员并记录结果。EC2 告警操作支持标准指标告警；CloudWatch 文档将其与几种多时间序列和日志告警类型区分开来。

| 信号或症状 | 可能的层级 | 首先考虑的响应 |
|---|---|---|
| `StatusCheckFailed_System` | AWS 主机或底层系统 | 使用受支持的恢复操作，然后检查结果 |
| `StatusCheckFailed_Instance` | 客户机操作系统或实例网络 | 检查日志和配置；适当时考虑重启 |
| 应用程序运行状况端点失败，EC2 检查通过 | 应用程序或依赖项 | 检查应用程序遥测数据和依赖服务 |
| 附加的 EBS 状态检查失败 | 存储路径或卷 | 调查卷故障和替换设计 |

不要将主机恢复操作关联到高 CPU 告警。CPU 压力可能是工作负载问题，迁移主机无法修复错误查询、内存泄漏或容量规划问题。反过来，即使 EC2 状态检查正常，应用程序运行状况检查也可能失败。应监控与预期恢复行为相对应的层级。

## 实际运作方式

对于报告实例，运维工程师会确认其实例类型支持基于操作的恢复，并确认该实例不属于不兼容的服务事件。工程师会针对每实例系统状态检查指标创建标准 CloudWatch 指标告警。告警阈值设为系统检查失败，并选择与响应目标和服务监控配置相匹配的评估周期。告警关联恢复操作，并通过 SNS 主题向运维团队发送结果。

可使用以下命令检查实例状态和计划事件：

```bash
aws ec2 describe-instance-status \
  --instance-ids i-0123456789abcdef0 \
  --include-all-instances
```

该命令会返回状态信息，帮助运维人员确定实例是否正在运行以及哪些检查失败。将其用于运行手册之前，请根据 API 参考和当前账户核对 AWS CLI 输出字段。明确传入实例 ID，不要仅根据显示名称推断生产环境中的实例身份。

告警操作触发后，请查看告警历史记录和 EC2 状态。如果恢复成功，请确认应用程序层面的运行状况，而不只是实例状态。即使实例处于运行状态，服务仍可能因进程未重启或依赖项运行状况不佳而不可用。如果操作失败，请检查 AWS Health Dashboard、实例类型支持情况、当前状态和恢复容量条件。不要在未查明哪个前提条件失败时反复更改告警阈值。

实例状态检查失败时，请通过可用的访问路径获取系统日志和应用程序日志。重启可能会清除暂时性问题，但也可能抹去有价值的内存诊断信息。在运维条件允许时，应在重启前捕获相关遥测数据。如果无法访问客户机，请检查启动输出和近期配置更改，然后使用能够保留证据并满足数据要求的恢复流程。

### 依赖告警前先验证

测试计划应确认指标命名空间、实例维度、阈值、评估周期、缺失数据处理方式和操作目标。实例维度错误的指标可能会在错误资源上产生有效告警。即使实例运行正常，缺失数据也可能暂时使状态告警进入 INSUFFICIENT_DATA。不要将此状态配置为会触发破坏性响应的故障信号。

记录恢复目标以及该操作会保留或丢失的内容。恢复会保留 AWS 所述的实例身份和地址，但内存中的数据会丢失。对于有状态工作负载，请确认持久性存储和应用程序恢复流程已妥善应对这一后果。如果工作负载位于 Auto Scaling 组中，请考虑是否已提供替换行为，以及单实例恢复操作是否会与集群设计冲突。

:::predict 实例必须保留身份；系统状态异常，实例状态健康。哪个信号应触发恢复？
使用系统状态检查失败。CPU 压力并不能证明主机发生故障。
:::
```oca-lab
{
  "id": "awsdop-32-branch-01",
  "type": "branch",
  "title": "检查 EC2 恢复",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "主机出现问题时，实例必须保留身份。哪种信号适合触发恢复？",
      "choices": [
        {
          "label": "根据 CPU 负载触发恢复。",
          "verdict": "avoid",
          "outcome": "健康的主机可能会在繁忙时段重启。",
          "explain": "CPU 压力并不能证明主机状态异常。"
        },
        {
          "label": "使用系统状态检查失败。",
          "verdict": "best",
          "outcome": "恢复依据主机信号进行，并保留实例身份。",
          "explain": "系统状态是匹配的主机信号。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "恢复后系统检查通过。操作员应如何验证应用已恢复？",
      "choices": [
        {
          "label": "CPU 图表恢复正常后就关闭工单。",
          "verdict": "avoid",
          "outcome": "工作负载可能仍不可用。",
          "explain": "仅凭 CPU 使用率无法证明预期实例正在处理请求。"
        },
        {
          "label": "将实例 ID 与原实例匹配并运行应用健康检查。",
          "verdict": "best",
          "outcome": "实例身份和服务行为均已验证。",
          "explain": "健康的主机仍可能运行未能启动的应用。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **使用 `StatusCheckFailed_Instance` 进行主机恢复。** 选择系统状态指标来执行主机级恢复。
- **将 CPU 饱和视为主机故障的证据。** 应分别调查工作负载压力和应用程序指标。
- **假设恢复一定成功。** 验证支持情况、运行状态、服务事件、容量和尝试次数限制。
- **将运行中的实例视为运行正常的服务。** 恢复后确认应用程序端点和依赖项。
- **将缺失指标视为检查失败。** 配置缺失数据处理方式，避免数据缺口触发有风险的操作。
- **忽略内存数据丢失。** 规划主机迁移和重启期间易失性应用程序状态的处理方式。
:::

:::exam-lens 考试重点
- 将系统状态指标与 EC2 恢复操作相匹配。
- 区分主机、客户机、存储和应用程序故障。
- 识别适用条件以及自动恢复的限制。
- 基础设施操作完成后验证服务运行状况。
:::

## 总结

- 系统状态检查涉及基础设施；实例检查指向客户机或其网络路径。
- 对于受支持的实例，恢复会使用针对 `StatusCheckFailed_System` 设置的 CloudWatch 告警。
- 前提条件或替换容量不可用时，恢复可能失败。
- EC2 操作成功后，仍需进行应用程序层面的验证。
- 保留诊断证据，并考虑内存状态丢失的问题。
