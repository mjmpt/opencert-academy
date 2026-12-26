---
id: sap-l-5.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: zh-hans
title: 运维基础设施即代码：漂移、更新、替换和多账户部署
summary: 漂移是流程信号，不只是资源状态。 有状态资源替换行为必须预览。 百分比推出界定基础设施影响半径。 堆栈删除是数据治理决定。 控制台路径受限时流水线保持权威。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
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
平台团队采用模板，随后发现三大实时问题。事故修复在控制台做，漂移告警周周响，堆栈更新试图替换生产数据库，网络修复滚到 40 账户意味着四十次手工部署。您需要处理漂移、保护有状态资源、并把跨账户部署作一次受控运维的 IaC 运维。
:::

## 核心知识

### 漂移检测和更正纪律

CloudFormation 漂移检测比较实时堆栈资源与模板，逐资源报漂移、同步或未检查状态。漂移经三法更正：更新模板匹配有意实时变更，经堆栈更新回退实时变更，或导入模板外创建资源使模板成其记录。何种更正正确看意图：事故中紧急防火墙开放，事后应评审，有工单编码或变更记录回退。沉默接受漂移会以模板装饰重现控制台管理环境。

一堆栈类型频繁漂移信号是流程缺陷而非操作员错误。成因包括 Auto Scaling 期望容量等自修改资源被扩缩策略管理、第三方控制器写标签、带控制台权限绕过流水线的团队。修复活在限制生产账户变更性控制台访问的 IAM 策略、建模自修改行为的模板设计，和要求在定义窗口内后续模板变更的事故程序。CDK 和 Terraform 环境经计划运维有类似漂移概念，运维纪律跨工具迁移。

替换政策设计保护堆栈运维否则可随意毁掉的数据路径。DynamoDB 表、RDS 实例、S3 存储桶和负载均衡器对替换反应各异，后果范围从客户端须重新发现的端点变更到彻底数据不可用。存储桶 DeletionPolicy retain 在堆栈删除期保对象待日后受治理处置，卷和数据库快照策略在替换前创建恢复点，两选择须逐资源刻意而非复制样板。堆栈内更新顺序也重要，因为安全组引用、IAM 策略和应用配置必须按永不留下应用无法认证或连接窗口的顺序变更。回滚行为完成图景，CloudFormation 回滚许多故障恢复先前资源配置，却无法撤销部分推出应用写入数据。团队在预发布以与部署相同严肃演练堆栈回滚，计时运维并强制失败后验数据状态。多账户推出经百分比部署和中止标准增影响半径控制，把中心流水线转为组织基础设施变更安全系统。

### 安全更新和替换保护

堆栈更新把模板变更应用实时资源。有些原地更新，其他替换资源，数据库、负载均衡器和卷等有状态资源替换可致停机或数据路径变更。变更集执行前逐资源预览动作，这是生产有状态堆栈强制实践。删除政策和更新替换政策控制替换和删除行为，如设计需要处替换前保留存储桶或卷快照。许多错误类失败回滚把堆栈恢复先前状态，但部分推出期间写入数据不回滚，因此应用层回滚规划仍必要。

更新排序保护数据迁移。数据库模式变更经应用流水线以向后兼容步骤部署，而非基础设施堆栈更新意外。维护窗口和更新前快照程序逐有状态堆栈记录。考试期待考生为生产选变更集、替换政策和回滚意识，并拒绝未评审模板直应用于有状态资源。模板参数变更即可替换生产数据库的 IaC 运维，即便模板本身有效也是设计失败。

### 多账户多 Region 部署

CloudFormation StackSets 从管理账户把模板部署多账户多 Region，经目标账户 IAM 角色服务管理权限。部署选项控制故障容忍、并发和顺序，如先部署机队百分比再继续。该百分比推出是基础设施基线金丝雀部署等价物，界定缺陷网络或 IAM 模板影响半径。CDK 流水线和 Terraform 工作空间模式在其生态解决同样扇出问题，远程状态和锁定纪律替代 StackSets 机制。

账户供应在此相连：新账户工作负载落入前收到日志、Config、网络和 IAM 基线 StackSets，这是域 2 落地基线自动化表达为 IaC 运维。StackSets 管理跨账户角色是安全模型中作用域主体，模板变更本身经中心流水线带评审流动。专业 IaC 运维因此覆盖漂移更正、受保护更新和扇出部署作一系统，故障模式得到演练，因为未测替换或扇出缺陷本身是中断类。

## 实践运作方式

开启计划漂移检测，有状态堆栈要求变更集，按 StackSet 百分比滚基线变更。命令块查漂移状态并为评审创建变更集。

```bash
aws cloudformation detect-stack-drift --stack-name prod-network --region us-east-1
aws cloudformation create-change-set --stack-name prod-data --change-set-name review-2026-12 --template-body file://data.yaml --region us-east-1
```

步骤 1：周计划生产堆栈漂移检测，漂移发现路由堆栈负责人带更正截止日，经 IAM 策略限制生产控制台变更，使流水线为正常路径。

步骤 2：每有状态堆栈更新要求变更集评审，逐资源刻意设删除和替换政策，可替换实例更新前快照数据库。

步骤 3：基线账户堆栈转中心账户管理 StackSets，全机队部署前小百分比账户滚模板变更。

步骤 4：每事故控制台修复后，事故后续归档模板更正或回退任务，实时状态和模板按决定记录一致时才关漂移。

### 对比

| 运维 | 防什么 | 机制 |
| --- | --- | --- |
| 计划漂移检测 | 被忘控制台变更 | 逐资源漂移报告到负责人 |
| 变更集评审 | 有状态资源意外替换 | 执行前更新动作预览 |
| StackSets 百分比推出 | 缺陷基线达每账户 | 带故障容忍分阶段机队部署 |
| 删除和替换政策 | 更新或移除意外数据丢失 | 按资源意图保留、快照或阻断 |
| 仅流水线生产访问 | 时间压力绕评审 | IAM 限制加应急日志 |

:::predict 堆栈偏差检查发现生产数据库曾在控制台中被手动调整大小，而拟议的模板更新显示将替换该数据库。应用更新前，运维人员应怎么做？
暂停更新，并将已部署状态与预期模板协调一致。检查变更集以及有状态数据库的替换行为，确认备份和恢复证据，并为任何必要的替换窗口取得负责人批准。通过受治理的模板路径修正偏差，并根据资源情况设置保护措施和分阶段发布。若偏差修正可能替换承载数据的基础设施，不要将其视为无害操作。记录获批的目标状态，并在部署后验证。
:::

:::warning 常见误区
- 接受周漂移为背景噪声，而非更正意图。
- 无变更集预览把模板更新直应用于生产数据库。
- 全并发无金丝雀范围把网络模板部署四十账户。
- 删数据保留和依赖堆栈从未查的堆栈。
- 允许拥有堆栈生产账户例行控制台变更。
:::

:::exam-lens 考试重点
- 按计划检测漂移，按决定而非习惯更正它。
- 以变更集和替换政策预览有状态堆栈变更。
- 分阶段百分比以 StackSets 扇出基线。
- 生产变更限制流水线，带日志应急例外。
- 编码或回退紧急控制台变更闭事故回路。
:::

## 总结

- 漂移是流程信号，不只是资源状态。
- 有状态资源替换行为必须预览。
- 百分比推出界定基础设施影响半径。
- 堆栈删除是数据治理决定。
- 控制台路径受限时流水线保持权威。
