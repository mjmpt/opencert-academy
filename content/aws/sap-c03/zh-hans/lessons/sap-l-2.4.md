---
id: sap-l-2.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.4
lang: zh-hans
title: 为满足合规要求而设计架构：日志、驻留与证据
summary: 中心跟踪在工作负载账户被攻破后仍存续。 预防、检测和证据是三个独立层。 驻留涵盖数据每份副本，不只是主副本。 数据事件作用域限于敏感存储以控制成本。 保留须覆盖审计窗口，否则证据消失。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/what_is_cloudtrail.html
  title: What is AWS CloudTrail (AWS)
  checked: 2026-12-10
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
  title: Blocking public access to Amazon S3 storage (AWS)
  checked: 2026-12-10
  expect:
  - block public access
- url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
  title: VPC endpoints and PrivateLink concepts (Amazon VPC)
  checked: 2026-12-10
  expect:
  - vpc endpoints
  - privatelink
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
一家支付公司必须向监管机构证明：管理员以 MFA 验证、API 活动在 Region 内记录一年、持卡人数据永不离开批准 Region、存储公开暴露在政策上不可能。审计员会无预警抽样账户。您需要一种合规控制同时是预防性、检测性和证据性的架构。
:::

## 核心知识

### 在账户被攻破后仍存续的日志

AWS CloudTrail 默认在跟踪中把 AWS API 调用记录为管理事件，并可选以更高数量和成本为 S3、Lambda 等服务记录数据事件。从管理账户或委派管理员创建的组织跟踪，把每成员账户日志记入日志档案账户的中心 S3 存储桶，工作负载管理员无法停日志或删历史。日志文件完整性校验使用摘要文件，使篡改可检测。CloudTrail Lake 和送往 CloudWatch Logs 或 EventBridge 支持查询和告警，例如根用户使用告警和无 MFA 控制台登录告警。

合规日志设计一并指定范围、保留和保护。管理事件覆盖审计员抽样的控制平面。数据事件选择性为必须证明对象访问的敏感存储启用。S3 中保留在热期后经生命周期规则转入归档类，法规要求不可变时以 Object Lock。SCP 在安全角色之外拒绝 cloudtrail:StopLogging 和跟踪删除。工作负载管理员能在其监控账户中关闭的跟踪，无论运行期记录什么，都使证据要求失败。

证据保留与事故和法律流程的相互作用，隐藏在一个简单保留数字之后。一年日志保留满足监管最低要求，然而第十三月开启的、调查第十一月活动的调查需要被生命周期规则移入归档类、带检索延迟的日志，这必须规划进调查手册。Object Lock 保留模式不同在连账户根是否能缩短保留，模式选择是与律师记录的法律架构决策，而非默认。保留到期后删除须达派生副本，如 CloudTrail Lake 事件数据存储、Athena 查询结果导出和 SIEM 摄取副本，否则组织在分析层超政策保留受监管记录。全球服务事件的区域投递又带来另一细微性，因为配置为本 Region 的跟踪，可能错过审计员在另一上下文抽样的事件，除非组织跟踪范围经过设计和测试。这些边缘正是合规答案与清单答案分开之处。

### 经 SCP、端点和加密策略的预防性合规

预防控制使不合规状态难以创建。SCP 限制 Region，在条件支持处拒未加密存储创建路径，并对敏感资源策略要求 aws:PrincipalOrgID 等批准条件。账户级 S3 Block Public Access 使公开暴露成为不可达状态。VPC 端点策略和带 aws:SourceVpce 及组织条件的 S3 存储桶策略，阻止绕过网络周界的外流路径。KMS 策略和授权按数据类限制解密主体。这些控制组成审计员可作为策略检查而非口头访谈答案的合规边界。

数据驻留是放置和复制决策。区域限制 SCP 把资源留在批准 Region，S3 存储桶和 KMS 密钥是区域性构件，必须有意复制，每备份副本、日志和副本都是要治理的数据位置。进入未批准 Region 的跨 Region 备份副本，即便主副本合规也可使驻留失败。全球服务使图景复杂化，因为有些报告主 Region 并全球存储元数据，设计须向监管机构承认而非隐藏。驻留答案写明每副本：主、副本、备份、日志档案和支持工件。

### 检测控制和审计证据

检测控制证明预防控制奏效。AWS Config 规则持续评估加密、公开访问和日志设置，Security Hub 按监管机构认可的标准给账户评分，GuardDuty、Macie 和 Inspector 添加威胁、数据和漏洞证据。Audit Manager 评估从这些自动源加经评审人工证据组装控制证据，按框架控制整理。只要保留期覆盖审计窗口且证据账户防篡改，抽样便成为对保留证据的查询而非慌乱。

例外处理是合规设计一部分。无豁免路径的失败控制鼓励沉默变通。在治理系统记录例外，含负责人、到期日和补偿控制，例外活跃期间让 Config 公开记录不合规状态。事故证据进入同一跟踪：CloudTrail 捕获响应动作，时间线重构依赖中心日志在被攻破账户存续。因此专业合规答把每需求与预防机制、检测机制和证据位置配对，并写明各自保留。

## 实践运作方式

创建进入日志档案账户的组织跟踪，锁定公开访问，并限制 Region 与端点外流路径。命令块以完整性校验投递形态创建多 Region 跟踪。

```bash
aws cloudtrail create-trail --name org-trail --s3-bucket-name audit-log-archive-111122223333 --is-multi-region-trail --enable-log-file-validation --include-global-service-events --region us-east-1
```

步骤 1：从委派日志档案账户投递组织跟踪到其 S3 存储桶，带日志文件校验、法规期 Object Lock 保留，热窗口后生命周期转入归档存储。

步骤 2：经账户基线在每工作负载账户应用账户级 S3 Block Public Access，在例外未批准处以 SCP 拒公开 ACL 和策略变更。

步骤 3：以 aws:RequestedRegion 上 SCP 把工作负载账户限制在批准 Region，经网关端点路由 S3 与 DynamoDB 流量，端点策略仅限组织，敏感存储桶和密钥策略要求组织条件。

步骤 4：在委派安全账户启用 Config 一致性包和 Security Hub 标准，为框架构建 Audit Manager 评估，并在审计员到来前对一账户跑一次样本证据拉取。

### 对比

| 需求 | 预防机制 | 检测与证据机制 |
| --- | --- | --- |
| 不可变记录全部 API 活动 | SCP 拒跟踪篡改、委派日志档案 | 带校验和 Object Lock 的组织跟踪 |
| 无公开存储暴露 | 账户 Block Public Access 和 SCP 拒绝 | 公开访问设置的 Config 规则 |
| 数据留在批准 Region | 区域限制 SCP 和驻留感知副本 | 资源 Region 的 Config 评估 |
| 无外流绕过路径 | 按组织的端点和存储桶策略 | 敏感存储上 CloudTrail 数据事件 |
| 无慌乱审计抽样 | 与审计窗口对齐的保留 | 用自动证据构建的 Audit Manager 评估 |

:::predict 审计员要求提供证据，证明某存储桶整个季度都保持私有。当前配置符合要求，但有一个账户没有留存配置历史。还缺少什么证据？
当前状态只能证明现在的配置。没有留存历史，就无法证明此前抽查日期的存储桶状态。启用 AWS Config 对相关资源类型的记录，并集中汇总历史；同时在日志归档中保留 API 更改的 CloudTrail 证据。使用 SCP 或 Block Public Access 等预防性控制降低意外公开的可能，并通过检测规则报告偏移。验证证据存储本身的保留期限和访问控制。这样，审计员就能将抽查时的配置状态与变更事件进行比较，证明一段时间内既有预防也有检测。
:::

:::warning 常见误区
- 把日志记入被调查管理员可更改的同工作负载账户存储桶。
- 按主资源 Region 计数驻留，忘记备份、副本和日志副本。
- 启用检测规则却无预防 SCP，不合规状态自由创建后才发现。
- 高成本对每存储开启数据事件，而非限定敏感数据。
- 例外活在聊天线程，无负责人、到期日或 Config 可见性。
:::

:::exam-lens 考试重点
- 在委派管理下中心记日志，完整性校验加不可变保留。
- 以 SCP、Block Public Access 和端点政策防不合规状态。
- 治理包括备份和日志在内每数据副本的驻留。
- 以 Config、Security Hub 和 Audit Manager 证据证明控制。
- 把例外处理为已记录、会到期、带补偿控制的豁免。
:::

## 总结

- 中心跟踪在工作负载账户被攻破后仍存续。
- 预防、检测和证据是三个独立层。
- 驻留涵盖数据每份副本，不只是主副本。
- 数据事件作用域限于敏感存储以控制成本。
- 保留须覆盖审计窗口，否则证据消失。
