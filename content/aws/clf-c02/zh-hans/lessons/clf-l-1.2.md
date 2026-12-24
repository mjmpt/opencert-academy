---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: zh-hans
title: "在 AWS 上做好架构设计：Well-Architected Framework 的六大支柱"
summary: "卓越运营、安全性、可靠性、性能效率、成本优化和可持续发展，以及它们背后的设计原则和 Well-Architected 审查如何将发现转化为改进。"
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief 牙科预约平台故障复盘
一个面向牙科诊所的 SaaS 预约平台在一个季度内发生了两次重大故障：一名疲劳的工程师在凌晨 02:00 手动点击控制台弄坏了负载均衡器，另一台没有备用节点的单机数据库发生故障，导致耗时五小时从备份恢复。与此同时，尽管流量持平，每月的 AWS 账单却上涨了 40%。运行一次 **AWS Well-Architected Framework** 审查可以将每个缺口归类到**六大支柱**，并把架构权衡转化为有优先级的修复项。
:::

## AWS Well-Architected Framework 的六大支柱

**AWS Well-Architected Framework** 指导团队构建**安全、可靠、高效、经济且可持续**的云系统。请熟记全部六大支柱，并能判断每项故障或最佳实践归属哪一支柱：

| 支柱 | 核心关注点 | 典型设计原则与实践 | 牙科预约平台发现 |
|---|---|---|---|
| **1. Operational Excellence（卓越运营）** | 运行和监控系统；持续改进流程 | 运维即代码、**频繁、小型、可逆的变更**、完善运行手册、从无指责的事后复盘中学习 | 凌晨 02:00 在控制台手动修改生产负载均衡器 |
| **2. Security（安全性）** | 保护数据、身份与系统 | 稳固的身份基础（最小权限、MFA）、通过日志实现可追溯性、多层防护、传输与静态加密 | 三名工程师共用同一个管理员登录账号 |
| **3. Reliability（可靠性）** | 从故障中自动恢复并满足需求 | 测试恢复流程、**自动从故障中恢复**、跨多 AZ 水平扩展、停止猜测容量 | 单机数据库无 Multi-AZ 备用；从未测试备份恢复 |
| **4. Performance Efficiency（性能效率）** | 随需求演进高效利用计算资源 | 普及先进技术（托管/无服务器）、几分钟内全球化部署、试验合适的资源类型 | 为降低延迟选择最优计算与存储层级 |
| **5. Cost Optimization（成本优化）** | 避免不必要支出并交付业务价值 | 实施云财务管理、采用消费模式、衡量整体效率、right-sizing 并停止空闲资源 | 开发/测试实例 24x7 运行；流量持平但账单上涨 40% |
| **6. Sustainability（可持续发展）** | 最小化云工作负载对环境和能源的影响 | 最大化资源利用率、采用托管/共享服务、选择高效硬件、删除无用数据与日志 | 将原始日志无限期保留在热存储中 |

## 跨支柱的核心云设计原则

- **面向故障设计**：假定磁盘、实例和 AZ 都会发生故障，并在架构中加入自动故障转移。
- **解耦组件**：在各层之间放置队列（如 Amazon SQS），防止慢速消费者拖垮前端。
- **实现弹性并并行思考**：使用多台尺寸合适的实例水平扩展，而不是购买一台超大服务器。
- **自动化**：通过 Infrastructure as Code 和 CI/CD 流水线部署，确保每次变更都可重复、可回滚。

## 使用免费的 AWS Well-Architected Tool 开展审查

AWS Management Console 中的 **AWS Well-Architected Tool** 是**免费**的，并支持专门的 **Lenses**（如 Serverless、SaaS 或 Generative AI）。审查是一种建设性的架构对话，而非通过/失败的审计，它会识别**高风险问题（HRIs）**，记录有意的支柱权衡，并通过已保存的 **milestones** 跟踪进展。

```text
预约应用 Well-Architected 审查前三项修复：
1. Reliability:            启用 Multi-AZ 备用数据库并每季度开展恢复演练（权衡：接受更高的数据库成本）
2. Operational Excellence: 用经过审查的 Infrastructure as Code 流水线替代控制台手动操作
3. Cost Optimization:      在非工作时间自动停止开发/测试环境
下一冲刺（Security）：      停用共享管理员登录 -> 个人 IAM Identity Center 账号 + MFA
```

## 在确定修复优先级前先核实诊所审查记录

Well-Architected Tool 会为指定工作负载记录审查答案。只读检查可以先确认诊所团队查看的是目标工作负载，再仅检查 Reliability 支柱的答案摘要。以下 fixture 使用虚构 ID 和本地模拟输出。这些命令不会更新工作负载、修改答案、创建 milestone 或向 AWS 发送请求。在真实账号中，请使用获批的只读身份并在依赖结果前核对 Region 和负责人。

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "检查诊所的 Well-Architected 审查记录",
  "prompt": "确认 us-east-1 中的 Dental Booking Platform 工作负载与负责人。随后仅列出 Well-Architected lens 下 Reliability 支柱的答案摘要。",
  "trademark": "基于 AWS CLI 文档的本地模拟 AWS CLI fixture。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 Amazon Web Services 无关，亦未获其背书。",
  "promptText": "aws-cloudshell$",
  "hostTitle": "AWS CloudShell 只读审查",
  "envBadge": "本地模拟 fixture",
  "welcome": "诊所审查快照。预期工作负载：Dental Booking Platform，负责人 Clinic Cloud Team，Region 为 us-east-1。不会发送任何 AWS 请求。",
  "helpText": "任务 1 确认工作负载名称、负责人和部署 Region。任务 2 读取当前审查中的 Reliability 答案。两个任务都不会创建 milestone 或修改 AWS。",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "任务 1：识别诊所工作负载。确认 WorkloadId 为 fixture ID，WorkloadName 为 Dental Booking Platform，ReviewOwner 为 Clinic Cloud Team，且 AwsRegions 包含 us-east-1。",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "工作负载名称、负责人、ID 和 Region 与诊所工单一致。这确认了查询对象，但并不证明架构已经符合相应支柱的最佳实践。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "请先验证工作负载名称和审查负责人，再查询该 ID 和 Region 下的支柱答案。"
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "请保持准确的工作负载 ID、us-east-1 Region 和查询字段，以便核对名称、负责人和范围。"
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "任务 2：完成身份核对后，列出该工作负载在 Well-Architected lens 下 Reliability 支柱的答案并查看返回的风险值。",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "查询范围已限定在 Reliability 并返回两条模拟答案摘要。HIGH 和 MEDIUM 是审查风险评级，并非停机概率、测试结果或控制有效性的证明。设定修复优先级前请先阅读完整答案与佐证材料。",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "该工作负载 ID 属于 us-east-1。us-west-2 的 ResourceNotFoundException 无法说明正确 Region 中的 Reliability 答案。"
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security 是另一个支柱。本任务需要 Reliability 证据，请使用 --pillar-id reliability。"
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "请保留已验证的工作负载 ID、Region、官方 wellarchitected lens 别名、reliability 支柱及五个所需摘要字段。"
        }
      ]
    }
  ]
}
```

这两个命令回答的问题不同。`get-workload` 核对工作负载记录，包括名称、审查负责人及关联的 AWS Regions。`list-answers` 返回所选 lens 的摘要，含 `PillarId`、`QuestionTitle`、适用性及 `HIGH` 或 `MEDIUM` 等风险值。模拟输出中的 `QuestionId` 为虚构诊所 fixture ID，而非 AWS 官方最佳实践 ID。`HIGH` 评级提示需要深入调查，但不是故障概率，也不替代恢复测试。对于数据库问题，诊所仍需开展受控恢复演练，记录恢复时间并验证示例预约数据。

## 将六大支柱发现转化为有序变更计划

诊所团队不应将每条审查答案都视为同等紧急的任务，而应按客户影响、发生概率和降低风险所需时间排序，并为每项指定负责人和验收证据。本次故障的第一冲刺聚焦可靠性，因为耗时五小时的数据库恢复直接阻断预约。团队在隔离环境中测试从近期备份恢复，确认示例预约与审计记录完整后，再安排 Multi-AZ 架构变更。备用节点可以减轻单个 AZ 故障的影响，但不能替代备份和恢复测试。

第二优先级是卓越运营。造成凌晨 02:00 故障的负载均衡器变更应迁移到经过审查的 Infrastructure as Code 流水线，并在测试环境验证后发布，同时保留回滚至上一个已知良好版本的能力。第三优先级是调查流量持平却上涨 40% 的账单，借助 Cost Explorer 按服务、账号或标签分组排查空闲开发实例、存储增长和异常数据传输。

安全性与可持续发展同样需要跟踪行动项：安全方面用个人身份、MFA 和最小权限角色替换共享管理员账号，并通过 CloudTrail 验证不同身份的操作记录；可持续发展方面为原始日志设定保留期限，确认旧数据转移或过期后查询仍满足需求；性能效率方面针对代表性预约搜索开展负载测试，避免仅凭 CPU 指标盲目升级实例。

:::predict 先预测再查看：团队新增了一台 Multi-AZ 备用数据库以提高实例或可用区故障后的恢复能力，同时接受估算成本翻倍。这是哪两个支柱之间的有意权衡？哪个免费 AWS 控制台工具可记录该决策与后续 milestones？
**Reliability（提升）**与 **Cost Optimization（权衡牺牲）**，可通过免费的 **AWS Well-Architected Tool** 进行记录与里程碑跟踪。
:::

:::warning Well-Architected 常见考试陷阱
- **将加密或 IAM 归入 Reliability**：身份、日志和加密属于 **Security**；故障转移、备份和恢复属于 **Reliability**。
- **遗忘 Sustainability**：它是第六大支柱，常出现在最大化利用率、删除陈旧数据或选择节能实例的题目中。
- **混淆 Performance Efficiency 与 Cost Optimization**：为降低延迟选择更快或更合适的计算/无服务器资源属于 **Performance Efficiency**；在同等业务产出下降低支出属于 **Cost Optimization**。
:::

:::exam-lens CLF-C02 第 1 域（clf-1.2）检查点
- 熟记全部**六大支柱**：**Operational Excellence**、**Security**、**Reliability**、**Performance Efficiency**、**Cost Optimization** 和 **Sustainability**。
- 准确匹配实践：运维即代码/小型可逆变更 -> **Operational Excellence**；经过测试的故障转移与 Multi-AZ -> **Reliability**；最小权限与加密 -> **Security**；提高利用率与清理无用数据 -> **Sustainability**。
- 牢记 **AWS Well-Architected Tool** **免费**，支持 **Lenses**，可识别高/中风险问题并记录权衡与 milestones。
:::
