---
id: sap-l-2.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.3
lang: zh-hans
title: 用 AWS Organizations 与 Control Tower 落地多账户治理
summary: AWS Organizations 把账户置于受 SCP 治理的 OU 下分组。 Control Tower 自动化落地基线护栏和基线配置。 预防控制拒绝，检测控制报告漂移。 账户供应必须自动应用日志、身份和标签。 管理账户是组织中最敏感的账户。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/organizations/latest/userguide/what-is-aws-organizations.html
  title: AWS Organizations (AWS)
  checked: 2026-12-10
  expect:
  - aws organizations
- url: https://docs.aws.amazon.com/controltower/latest/userguide/welcome.html
  title: AWS Control Tower (AWS)
  checked: 2026-12-10
  expect:
  - control tower
- url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
  title: Service control policies (AWS Organizations)
  checked: 2026-12-10
  expect:
  - service control polic
- url: https://docs.aws.amazon.com/ram/latest/userguide/what-is.html
  title: AWS Resource Access Manager (AWS)
  checked: 2026-12-10
  expect:
  - resource access manager
  - ram
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-10
  expect:
  - policy evaluation logic
  - explicit deny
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
一个集团在两年内由不同团队创建，从一个账户扩展到 40 个账户。无人能说清哪些账户持生产数据，各账户日志不同，三个团队各发明了自己的标签和命名规则。管理层想要一个落地基线：有中心护栏、委派管理和可重复创建已合规账户的方法。您需要一种围绕组织单元和预防控制构建的组织设计。
:::

## 核心知识

### 组织结构和组织单元

AWS Organizations 把多个 AWS 账户置于管理账户之下，以组织单元（organizational unit，OU）嵌套在组织根下分组。服务控制策略附加于根、OU 或账户级，影响范围内每个主体。共享资源经 AWS Resource Access Manager 跨账户授予，例如中转网关、Route 53 解析器规则和许可配置。委派管理员让成员账户为组织管理特定服务，例如 IAM Identity Center 或 CloudTrail 组织跟踪，无需交出管理账户。管理账户本身不放工作负载，因为其根用户绕开多数 SCP 限制，其被攻破影响全组织。

OU 应镜像治理意图，而不只是组织架构图。常见形态分离安全和日志档案账户、网络账户、共享服务、按业务单元的生产工作负载 OU，以及控制较松但仍有界限的沙箱 OU。SCP 在树高处附加组织范围拒绝，在低处附加沙箱区域限制等环境约束。单纯创建账户在 Identity Center 权限集、日志和护栏落入之前不授予有用访问，这正是账户供应必须成为带基线检查的自动化流水线，而不是每团队重复手工控制台操作的原因。

组织设计也有只在大规模才出现的故障模式。按当前团队图构建的 OU 树，在团队重组时会成为策略紧箍咒，因为 SCP 附加于 OU，重组后需细心排序地在 OU 间搬账户，避免错误控制窗口。围绕生产、非生产、安全工具和沙箱等治理类别设计 OU，因类别持续存在而经得起团队变化。委派管理员选择需类似谨慎：委派到日后退役的工作负载账户会使管理搁浅，直到迁移委派，因此安全工具属于有负责人的持久成员账户。账户关闭和离开约束、标签策略和权限集生命周期，都受益于被当作落地基线代码库中的版本化基础设施，而非控制台设置。最后，管理账户需要继任纪律，因为其根用户绕开多数护栏，其凭证是组织灾难性被攻破的单点，这正是硬件 MFA、保险库存储和具名保管人成为落地基线要求而非良好意图的原因。

### Control Tower 落地基线护栏

AWS Control Tower 从组织设计构建并治理落地基线。它为日志档案和审计配置管理和成员账户，以 SCP 应用预防性护栏，以 AWS Config 规则应用检测性护栏，并在账户注册时创建标准账户基线。护栏按行为分类，例如必须做和应当做控制，强制要求 CloudTrail、拒绝根用户使用和强制加密等强制护栏随每个注册账户同行。注册现有账户把它置于这些控制之下，并报告基线漂移。

Control Tower 不取代设计判断。OU 结构、区域限制、默认之外的检测规则和例外流程，仍是架构决策。经 Control Tower 定制和账户工厂模式的定制，提供组织专用基线，例如批准的 AMI、标签策略和 VPC 基线。考试期待考生把落地基线自动化与 SCP 护栏和 Config 检测控制相连，并把中心日志和安全账户置于工作负载 OU SCP 覆盖之外。只画账户却无护栏类别的落地基线是不完整的。

### 预防和检测治理并用

预防控制在不良动作发生前阻止：SCP 拒绝未批准 Region、根用户使用和日志篡改，权限边界封顶委派管理员。检测控制事后发现漂移：AWS Config 规则评估资源配置，Security Hub 聚合发现，一致性包把基线表达为可按账户部署的 Config 规则集。治理成熟意味着两层都存在，因为预防控制无法覆盖每个配置错误，检测控制单独则在错误配置窗口后才到达。

标签和策略治理补全画面。Organizations 中的标签策略约束允许的标签键和值，服务控制策略可经创建资源条件要求标签，成本分摊依赖标签纪律。账户关闭和离开约束、按服务选委派管理员、经 Identity Center 定期访问评审，使组织随增长保持可运维。专业答案写明拥有每项功能的账户、作用域每个 SCP 的 OU、证明合规的检测基线，以及使新账户天生合规而非事后修复的自动化。

## 实践运作方式

以安全、网络和工作负载 OU 构建落地基线骨架，再在 Control Tower 护栏下注册账户。命令块经沙箱 OU 策略所用 Organizations CLI 形态附加 SCP 式拒绝。

```bash
aws organizations describe-organization
aws organizations list-organizational-units --parent-id r-ab12
```

步骤 1：用 MFA、无工作负载和最少主体保护管理账户。创建日志档案和审计成员账户，把 CloudTrail、Config 和 Security Hub 管理委派给安全账户。

步骤 2：为安全、网络、共享服务、按业务单元生产和沙箱设计 OU。在根附加组织范围 SCP 防离开和保护日志，再向下作用域区域和服务限制。

步骤 3：启用 Control Tower 或复制其基线，注册现有账户，修复强制护栏漂移，例如根上缺 MFA、停用 CloudTrail 或未加密存储。

步骤 4：实现带 Identity Center 权限集、基线 Config 一致性包和标签策略的账户工厂供应，使新账户无需手工步骤便带着日志、扫描和成本标签到达。

### 对比

| 治理要素 | 拥有 | 示例控制 |
| --- | --- | --- |
| 管理账户 | 组织存在 | 无工作负载、根 MFA、最少访问 |
| 安全与日志档案账户 | 中心检测证据 | 组织 CloudTrail 跟踪和 Config 聚合 |
| 组织单元 | SCP 作用域 | 生产、沙箱和共享服务分离 |
| Control Tower 护栏 | 基线预防和检测控制 | 每注册账户的必须做控制 |
| 账户工厂 | 可重复合规账户创建 | 供应时应用权限集、日志和标签 |

:::predict 发布后，应用团队报告出现间歇性超时。CloudWatch 显示目标响应时间急剧上升，但 CPU 保持稳定，目标运行状况检查也通过。事件负责人接下来应检查什么？
检查受影响时段的请求跟踪和依赖项指标，再将负载均衡器的目标响应时间与应用程序及下游服务延迟进行比较。运行状况检查正常且 CPU 稳定，并不能排除数据库调用缓慢、连接池耗尽或依赖项队列积压。使用关联日志和跟踪定位等待环节，并在调整容量前查看发布变更记录。如果证据指向下游瓶颈，就扩展或修复该依赖项，并端到端验证延迟。将告警、跟踪样本和恢复耗时写入事件记录，让后续容量决策依据实测行为，而不是只看 CPU。
:::

:::warning 常见误区
- 因根用户绕开多数护栏而在管理账户运行生产工作负载。
- OU 按团队名设计，而 SCP 需求实际遵循风险和环境。
- 把 Control Tower 注册当自动合规，无定制或漂移修复。
- 每次手工建账户，日志和标签各不相同。
- 部署检测 Config 规则却无预防 SCP 护栏。
:::

:::exam-lens 考试重点
- 按治理范围把账户组织为 OU，管理账户保持空。
- 按服务委派到成员账户，例如安全账户管理。
- 用 Control Tower 护栏和账户工厂供应实现天生合规账户。
- 预防性 SCP 叠加检测性 Config 和 Security Hub 基线。
- 经 RAM 中心共享资源，而不是每账户复制。
:::

## 总结

- AWS Organizations 把账户置于受 SCP 治理的 OU 下分组。
- Control Tower 自动化落地基线护栏和基线配置。
- 预防控制拒绝，检测控制报告漂移。
- 账户供应必须自动应用日志、身份和标签。
- 管理账户是组织中最敏感的账户。
