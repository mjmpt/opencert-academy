---
id: awsscs-l-007
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-detect-1.3
lang: zh-hans
title: 追踪 CloudTrail 交付路径中缺失的事件
summary: 使用跟踪状态和目标诊断信息，定位审计事件交付路径中的故障环节。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain1.html
  title: 'Content Domain 1: Detection (AWS Certified Security Specialty)'
  checked: '2026-12-13'
  expect:
  - Troubleshoot security monitoring, logging, and alerting solutions
  - Analyze the functionality, permissions, and configuration of resources
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-troubleshooting.html
  title: Troubleshooting issues with an organization trail (AWS CloudTrail)
  checked: '2026-12-13'
  expect:
  - LatestDeliveryError
  - LatestCloudWatchLogsDeliveryError
  - fix the bucket policy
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
一家区域性保险公司报告称，其中央安全账户没有收到新加入成员账户的近期管理事件。组织跟踪已启用，较早加入的账户仍在交付事件。值班分析师必须先区分目标故障与区域启用或组织策略问题，再更改访问控制。
:::

## 需要了解的内容

### 跟踪事件路径

故障排查首先要确定证据应该出现在哪里。CloudTrail 跟踪可以将日志文件交付到 S3 存储桶，也可以将事件交付到 CloudWatch Logs。这是两个彼此独立的目标，各自具有独立的权限和状态字段。S3 交付正常并不能证明 CloudWatch Logs 交付正常，CloudWatch 日志组也不能证明组织中的每个账户都在贡献事件。

SCS-C03 检测目标明确包括分析资源功能、权限和配置，以及修复日志缺失。AWS 任务页面列举了 Lambda 日志记录、API Gateway 日志记录、运行状况检查和 CloudFront 日志记录等示例。相同的严谨方法适用于不同来源：确认事件生成方处于活动状态，检查其目标和角色，验证目标策略，然后检查预期账户或区域是否在范围内。

对于组织跟踪，首先检查跟踪详细信息并运行 `get-trail-status`。`LatestDeliveryError` 报告 S3 目标交付错误。`LatestCloudWatchLogsDeliveryError` 报告 CloudWatch Logs 目标交付错误。这些字段可以缩小故障范围。超时不一定会显示为 S3 `LatestDeliveryError`，因此该字段不存在并不能证明所有交付均已完成。应结合跟踪的实际状态、事件历史记录、交付时间和目标内容进行判断。

### 区分目标故障与覆盖范围故障

当成员账户没有事件时，请检查跟踪的主区域是否为选择加入区域。AWS 文档说明，基于选择加入区域的多区域组织跟踪不会接收尚未启用该区域的成员账户活动。这是范围和启用问题，而不是 S3 存储桶策略问题。还要检查组织资源策略。显式拒绝可以覆盖通过 CloudTrail 服务相关角色授予的权限，因此看似正确的角色仍可能在组织边界处遭到阻止。

当 S3 中缺少文件时，请检查跟踪详细信息中是否有交付警告，并检查存储桶策略。必须允许 CloudTrail 写入指定的存储桶。AWS 还说明，配置错误的跟踪可能会重试交付 30 天，因此让故障目标无人处理可能造成运营后果。修正目标策略或指定合适的存储桶，然后验证新的交付，不要假设旧的缺失数据会立即补齐。

如果 S3 交付正常但 CloudWatch Logs 为空，请检查 CloudWatch Logs 角色策略以及跟踪报告的 CloudWatch 交付错误。不要为独立的 Logs 路径故障修复存储桶策略。反过来，如果只缺少一个成员账户，请在扩大中央目标策略的范围之前，验证该账户的区域启用情况和组织策略。尽可能少地更改配置，可使修复范围限定在故障边界内。

### 修复时保留证据

记录预期的事件来源、账户、区域、时间范围、跟踪 ARN 和目标。将这些信息与最近一次成功交付的时间戳和错误字段进行比较。时间戳不匹配可能意味着搜索窗口或区域有误，而不是管道故障。有效的事件记录应同时写明诊断命令和值班人员观察到的值，因为后续操作人员需要区分字段为空和命令从未运行这两种情况。

## 实际操作方式

对于报告的问题账户，分析师先在跟踪的主区域检查跟踪，然后运行：

```bash
aws cloudtrail get-trail-status --name arn:aws:cloudtrail:us-east-1:111122223333:trail/org-audit --region us-east-1
```

该命令会返回已配置跟踪的交付状态。分析师记录 `LatestDeliveryError`、`LatestCloudWatchLogsDeliveryError` 和最近的交付时间。如果 S3 有错误，则检查存储桶策略和跟踪详细信息。如果 CloudWatch 字段有错误，则检查 Logs 角色策略。如果两个目标路径看起来都正常，但仍缺少成员账户，则验证该账户是否已启用跟踪主区域，以及组织资源策略是否与服务相关角色冲突。

安全的修复顺序如下：

1. 确认跟踪名称、主区域和成员账户 ID。
2. 在修改任何策略之前读取状态。
3. 将发生故障的状态字段与对应目标关联起来。
4. 检查负责该路径的精确策略或区域启用情况。
5. 修正缺陷，然后验证新的事件是否到达预期目标。
6. 在事件记录中保留时间戳和状态输出。

不要把 IAM 策略编辑当作通用的第一步。如果成员账户因未启用选择加入区域而缺失，更改存储桶策略后它仍然会缺失。同样，授予无关交付角色更多权限，也无法解决组织级显式拒绝。在编辑控制项之前，先确定故障环节。

### 诊断对比

| 症状 | 首要诊断项 | 可能的故障边界 |
|---|---|---|
| 已填入 `LatestDeliveryError` | 跟踪详细信息和 S3 存储桶策略 | S3 目标写入访问权限 |
| 已填入 `LatestCloudWatchLogsDeliveryError` | 跟踪详细信息和 CloudWatch Logs 角色策略 | Logs 目标授权 |
| 缺少一个成员账户 | 主区域和账户区域启用情况 | 组织覆盖范围 |
| 策略看似宽松，但组织活动失败 | 组织资源策略与服务相关角色之间的交互 | 显式拒绝或组织策略 |
| 没有错误，但预期时间范围内没有数据 | 确认事件时间、区域和交付状态 | 搜索范围或证据延迟 |

### 诊断审查：将正常成员与新账户进行比较

两个账户使用相同的事件类别和区域，以便通过对比单独定位加入状态的变化。确认新账户仍是组织成员、组织跟踪包含该账户，并且适用所需的管理事件设置。然后检查跟踪是否报告投递失败，以及中央存储桶策略是否允许预期的组织跟踪写入。缺少对象可能源于覆盖缺口，也可能是目标位置问题，因此在确认跟踪投递状态之前不要修改存储桶策略。检查事件是否在跟踪覆盖的区域中生成，以及时间范围是否包含该事件。在工单中保留跟踪设置、账户状态和投递错误详情，然后再修正某个原因。更改后，核实新的事件已出现在中央位置，并确认其他成员仍能正常投递。这样的受控比较可以降低风险，避免为了修复表象而授予目标位置过宽的写入权限，或不必要地更改组织级设置。

:::predict 较早加入组织的账户会投递管理事件，但新加入的账户在安全账户中没有近期记录。哪些检查可以区分覆盖问题与目标位置投递失败？
检查成员账户是否包含在组织跟踪和区域覆盖范围内，然后查看跟踪最近的投递状态以及安全账户中的目标权限。将已知事件和对象到达情况与正常工作的成员进行比较；在进行范围明确的修正前保留当前配置证据。
:::
```oca-lab
{
  "id": "awsscs-007-member-trail-diagnosis",
  "type": "branch",
  "title": "区分新账户的跟踪覆盖与投递问题",
  "start": "compare",
  "nodes": {
    "compare": {
      "prompt": "新加入的账户没有近期的中央管理事件，但较早加入的成员仍在持续投递。值班分析人员应比较什么？",
      "choices": [
        {
          "label": "在检查跟踪状态前，先授予新账户对安全存储桶的广泛访问权限。",
          "verdict": "avoid",
          "outcome": "尚无证据表明目标位置拒绝了投递，却已经更改了宽泛权限。",
          "explain": "该账户可能未被覆盖，或者相关区域可能不在范围内。应保留当前证据，先确定发生故障的边界。"
        },
        {
          "label": "检查成员状态、组织跟踪覆盖范围和区域范围，然后将该账户最近的投递状态与正常工作的成员进行比较。",
          "verdict": "best",
          "outcome": "分析人员可以判断该账户是否不在跟踪范围内，或其记录是否在投递时失败。",
          "explain": "覆盖问题和投递问题都可能导致对象缺失。将相同设置和状态与正常工作的成员进行比较，有助于缩小原因范围。",
          "next": "repair"
        }
      ]
    },
    "repair": {
      "prompt": "跟踪已覆盖该成员和区域，但其投递状态报告存储桶策略拒绝。接下来应怎么做？",
      "choices": [
        {
          "label": "由于存储桶错误提到了投递，因此更改组织级区域设置。",
          "verdict": "avoid",
          "outcome": "记录的故障发生在目标位置，却对范围设置进行了更改。",
          "explain": "根据错误选择修正措施。存储桶策略拒绝应通过精确修正目标位置来解决，而不是更改无关的覆盖设置。"
        },
        {
          "label": "针对组织跟踪写入方进行范围明确的修正，并确认新的管理事件已到达中央位置。",
          "verdict": "best",
          "outcome": "通过先前缺失成员的新证据验证修复后的策略。",
          "explain": "投递错误指向目标位置边界。只修正所需的写入方条件，并核实新对象已到达且后续投递正常。"
        }
      ]
    }
  }
}
```

:::warning 常见陷阱
- **每次事件缺失都更改 S3 策略。** 区分 S3 状态、CloudWatch Logs 状态和账户覆盖范围。
- **假设多区域意味着所有区域都已启用。** 检查跟踪主区域的选择加入区域启用情况。
- **认为服务相关角色不受显式拒绝影响。** 当角色权限看似充足时，检查组织资源策略。
- **把空错误字段视为已交付的证明。** 综合核对状态、时间戳、跟踪详细信息和目标数据。
- **保留诊断信息之前就更换存储桶。** 先记录错误和跟踪配置，再进行精准修正。
- **仅更改策略就关闭事件。** 确认有新事件到达预期目标。
:::

:::exam-lens 考试重点
- 使用 `get-trail-status` 确定哪个交付通道报告了错误。
- 区分 S3 存储桶权限和 CloudWatch Logs 角色权限。
- 当成员账户缺少组织跟踪活动时，检查选择加入区域的启用情况。
- 考虑可能与 CloudTrail 服务相关角色冲突的组织资源策略。
- 使用新事件和目标证据验证恢复情况。
:::

## 总结

- CloudTrail 的 S3 和 CloudWatch Logs 交付路径具有不同的诊断信息。
- `LatestDeliveryError` 指向 S3 交付问题；CloudWatch Logs 字段标识其独立路径。
- 由于区域启用情况或组织策略，组织跟踪可能会遗漏某个成员账户。
- 成功的新交付比单独更改策略更能有力证明已恢复。
