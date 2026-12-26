---
id: sap-l-2.4b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: zh-hans
title: 受监管工作负载合规架构：框架、数据保护与生命周期
summary: 审计范围跟随受监管数据落到何处。 Macie 回答敏感数据实际所在。 共享中心工具可服务分离受监管范围。 保留和处置是带证据的控制，不是家务。 应急路径需告警和评审才可证明。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
  title: What is Amazon Macie (AWS)
  checked: 2026-12-10
  expect:
  - macie
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: Amazon Inspector (AWS)
  checked: 2026-12-10
  expect:
  - inspector
- url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
  title: What is Amazon GuardDuty (AWS)
  checked: 2026-12-10
  expect:
  - guardduty
- url: https://docs.aws.amazon.com/detective/latest/adminguide/what-is-detective.html
  title: What is Amazon Detective (AWS)
  checked: 2026-12-10
  expect:
  - detective
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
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
一家健康技术提供商和一家卡支付处理商共用一个平台团队。两者都面临外部审计，一为健康数据处理，一为支付卡控制，两者受监管数据都与普通应用数据同账户存储。团队需要分段、敏感数据发现、漏洞证据，以及满足两个不同审计日历的保留。您需要一种在不复制整个平台下分离受监管范围的合规架构。
:::

## 核心知识

### 受监管数据的范围分段

合规范围是架构边界。受监管数据属于带更严格 SCP、仅私有子网、按数据类客户托管 KMS 密钥的专用账户，无与普通数据共享的数据库。持卡人数据环境和健康数据环境可共用中心日志和安全工具，而保持工作负载数据分离，审计范围保持小而证据聚焦。网络设计支持范围：受监管层坐在经负载均衡器和端点到达的私有子网，出口按要求经端点策略和 NAT 检查控制。按法规分账户往往是最便宜可得的审计缩减。

框架映射把法规文本转为云可强制的控制。支付卡要求映射到 MFA、传输和静态加密、日志保留、漏洞扫描和网络分段证据。健康数据要求映射到访问控制、审计跟踪、加密、完整性控制和人员访问评审。设计文档把每要求与 AWS 机制、证明它的 Config 规则或 Security Hub 控制，以及保留期配对。中心日志等共享控制服务两框架，范围专用控制保留在受监管账户。考试期待这种映射纪律，而不是点名框架就停。

共享和范围专用控制显式区分时，框架映射更可信。中心日志、带 MFA 身份和 Config 聚合是证据服务两审计计划的共享控制，而分段、按数据集加密和扫描节奏按范围不同。在一个控制清单把两类混一起，会致团队在无关成本下处处应用更严格的范围控制，或在受监管范围内以审计风险应用较松的共享控制。数据发现发现需要同等严谨的处置工作流：通用存储桶中的 Macie 发现，要么连同其控制移入受监管范围，要么按保留规则掩码或删除，要么作为带负责人的有文档例外接受，每种处置留证据。漏洞扫描节奏同样映射到框架预期，因此扫描范围可证明对范围内资产完整，包括流水线在上次人工清单后创建的容器和实例。持续范围证明、共享控制复用和数据集级保留，共同组成两监管机构可抽样的审计架构。

### 数据发现和保护服务

Amazon Macie 用机器学习和模式匹配发现 S3 中个人信息和支付卡号等敏感数据，按存储桶和对象报告发现。它回答受监管数据实际坐落何处，常比设计假定的更广。然后 AWS Config 和 Security Hub 跟踪那些存储桶的保护状态，例如加密和公开访问设置。Inspector 为实例和容器镜像提供审计计划要求按节奏的漏洞证据。Detective 在事故触及受监管范围时，经关联 GuardDuty 发现、VPC 流日志和 CloudTrail 事件支持调查。

数据保护延伸到生命周期。S3 Object Lock 支持保留和法定保留需求，生命周期规则到期删除保留结束的数据，AWS Backup 下备份计划只把受监管快照复制到批准保管库和 Region。删除也是合规动作：按期到期数据，在设计支持处销毁专用 KMS 密钥的加密粉碎，以及在证据跟踪记录删除。发现、保护、监控和到期是受监管数据设计须覆盖的四动词，每项映射到具名服务和证据。

### 持续证据而非审计季项目

外部审计跨时期抽样证据，因此控制须持续运转并留存证明。Security Hub 标准分数随时间趋势，Config 历史显示任一抽样日期配置状态，日志档案中的 CloudTrail 在窗口外保 API 证据。Audit Manager 评估在审计间保持控制证据有序，流水线变更记录把部署链接到批准。经 Identity Center 输出和 Access Analyzer 未用访问报告的季度访问评审，提供健康和支付审计都要求的人员访问证据。

运维故障模式可预测。受监管数据爬入通用存储桶，在 Macie 发现前击败账户分段，这正是发现持续运行而非审计时运行的原因。绕开 MFA 的紧急访问路径造成不可证明缺口，因此应急访问入保险库、告警，使用后评审。厂商和支持访问进入受监管账户需要带到期的作用域权限集。专业合规设计把审计就绪当作日常架构的副产品：分段范围、中心不可变证据、持续发现和会到期的例外。

## 实践运作方式

分段受监管账户，在数据存储桶上运行 Macie 发现，保持 Inspector 漏洞证据最新。命令块为账户启用 Macie，使发现喂入合规评审。

```bash
aws macie2 enable-macie --status ENABLED --region us-east-1
aws macie2 get-macie-session --region us-east-1
```

步骤 1：把受监管数据集移入专用账户，仅私有网络、按类 KMS 密钥和区域限制 SCP。中心日志、Config 聚合和 Security Hub 留在服务两范围的安全账户。

步骤 2：在受监管账户启用 Macie，评审带敏感数据发现的存储桶。经把意外位置数据移入范围或按保留规则删除加以修复，按计划重复发现。

步骤 3：启用 Inspector 扫 EC2 和容器镜像，把发现路由到 Security Hub，并设满足每框架审计节奏的修复到期日。

步骤 4：按数据集应用生命周期和 Object Lock 策略，保留与更严格适用要求对齐，从受监管保管库测试恢复，并从每框架抽样控制组装 Audit Manager 证据。

### 对比

| 控制需求 | 健康数据映射示例 | 支付卡映射示例 |
| --- | --- | --- |
| 访问控制与 MFA | 人员访问评审和独特身份 | 管理和远程访问 MFA |
| 加密 | 托管密钥静态、TLS 传输 | 存储和传输账户数据的强加密 |
| 审计日志 | 保留的信息系统活动记录 | 保留并评审范围内系统日志 |
| 漏洞处理 | 风险分析和补丁证据 | 季度内部和外部扫描证据 |
| 数据生命周期 | 保留和处置程序 | 保留限制和安全处置证明 |

:::predict Macie 发现通用存储桶中含有支付卡号。该存储桶已加密且未公开访问。接下来应采取什么合规措施？
即使已启用加密和隐私控制，也应将此发现视为数据放置范围不符合要求的问题。确定数据集负责人，判断对象是否必须迁移到专用受监管账户，或依据保留策略删除，并记录处置方案、负责人和截止日期。修复后重新执行发现扫描，并保留结果作为证据。加密能降低暴露风险，却不能恢复账户隔离或缩小审计范围。还要确认备份副本和复制副本遵循相同的获批位置规则，并更新数据清单，以便后续扫描验证预期边界。
:::

```oca-lab
{
  "id": "sap-c03-macie-data-disposition",
  "type": "branch",
  "title": "处置敏感数据并证明受监管边界有效",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Macie 在通用 S3 存储桶中发现支付卡号。该存储桶已加密且未公开访问。数据负责人接下来应怎么做？",
      "choices": [
        {
          "label": "将加密和阻止公有访问视为足够的控制，然后以符合要求为由关闭发现项。",
          "verdict": "avoid",
          "outcome": "敏感对象仍留在预期受监管边界之外的账户和存储桶中。",
          "explain": "加密和公有访问控制可以降低暴露风险，却不能解决数据放置或审计范围问题。应确定负责人，并根据策略决定迁移还是删除对象。"
        },
        {
          "label": "确定数据集负责人，根据策略选择迁移或删除，并记录处置方案和截止日期。",
          "verdict": "best",
          "outcome": "该发现项已有明确责任人作出决定，使对象进入获批范围，或按保留规则将其删除。",
          "explain": "Macie 会识别敏感数据所在位置；负责人必须依据保留和账户边界要求作出处理决定。记录处置方案，以便验证修复结果。",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "对象已迁移或删除。合规负责人在关闭发现项前应检查什么证据？",
      "choices": [
        {
          "label": "重新执行发现扫描，并验证备份和复制副本遵循相同的获批位置和保留规则。",
          "verdict": "best",
          "outcome": "负责人要确认原发现已解决，且副本没有保留相同的范围缺口。",
          "explain": "如果备份或复制副本仍将数据放在获批边界之外，处置就不完整。应留存后续发现扫描结果和副本位置证据。"
        },
        {
          "label": "只要原存储桶中不再能看到主要对象，就立即关闭发现项。",
          "verdict": "avoid",
          "outcome": "团队可能遗漏留存的副本，也可能缺少证据证明最终处置符合策略。",
          "explain": "仅检查单个对象无法证明所有副本的扫描结果均无问题，也无法证明已记录要求的保留处理措施。关闭前应验证处置结果并留存证据。"
        }
      ]
    }
  }
}
```

:::warning 常见误区
- 共享存储桶混放受监管和普通数据，把审计范围扩大到一切。
- 审计前只跑一次数据发现，错过后来到达的敏感数据。
- 把漏洞扫描报告当修复，发现老过审计截止日。
- 主副本在范围内而备份和副本在批准 Region 之外。
- 常规使用应急访问，无告警或事后评审。
:::

:::exam-lens 考试重点
- 受监管数据分段进专用账户，控制更严格预防。
- 把每框架要求映射到机制、检测控制和保留证据。
- 持续运行 Macie 发现，修复范围外敏感数据。
- 按数据集治理保留、Object Lock、备份副本和安全删除。
- 保持证据持续，使审计抽样历史而非触发项目。
:::

## 总结

- 审计范围跟随受监管数据落到何处。
- Macie 回答敏感数据实际所在。
- 共享中心工具可服务分离受监管范围。
- 保留和处置是带证据的控制，不是家务。
- 应急路径需告警和评审才可证明。
