---
id: sap-l-5.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.1
lang: zh-hans
title: 设计基础设施即代码：模板、模块和可复用模式
summary: 模板是可审计事实来源。 参数承载环境变体，模块承载复用。 变更集执行前预览影响。 漂移检测使手工编辑可见。 机密属于机密存储，不属于模板。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
  title: What is CloudFormation (AWS)
  checked: 2026-12-10
  expect:
  - cloudformation
- url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
  title: What is the AWS CDK (AWS)
  checked: 2026-12-10
  expect:
  - aws cdk
  - cloud development kit
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
  title: CloudFormation StackSets concepts (AWS)
  checked: 2026-12-10
  expect:
  - stacksets
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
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
工程师在控制台手工构建每环境。生产在事故中被原地打补丁，预发布以未记录方式不同于生产，新账户要六周工单才达已知状态。您需要基础设施即代码设计，带经评审模板、参数化环境和可复用模块，使环境可复现。
:::

## 核心知识

### 作为事实来源的模板

基础设施即代码以声明式模板描述 AWS 资源，CloudFormation 等服务按依赖顺序配置。模板声明资源、参数、映射、条件和输出，CloudFormation 创建资源作为单元跟踪的堆栈。模板漂移可检测可更正，以手工变更可见为缺陷而非部落知识，解决生产补丁问题。模板属于版本控制，带评审、自动验证和部署流水线，使基础设施变更受与应用变更相同纪律。控制台创建对学习仍有用，但仅控制台生产环境无法可靠审计或重建。

参数化把环境变体与资源逻辑分离。一模板带 CIDR 范围、实例尺寸、合规标签和环境名参数，无模板分叉地以不同方式配置开发、预发布和生产。条件按环境部署可选资源，映射保存必须账户和 Region 正确的 AMI 标识等区域值。输出导出 VPC 标识等共享值供消费堆栈。敏感值从来不是版本控制里落存的普通参数；它们引用 Secrets Manager 或 SSM Parameter Store 安全字符串。考试期待经评审、参数化并漂移管理的模板，而非控制台点击截图一次转文件。

模板测试区分持久 IaC 实践与隔墙扔文件。Lint 捕语法和常见错误配置，政策扫描捕安全缺陷，沙箱账户计划或变更集预览在生产前捕依赖和替换意外。CDK 构件单元式测试和 Terraform 或嵌套堆栈模块契约测试，在团队重构时保护可复用模式，因为网络模块变更破坏子网输出，会在部署时破坏每消费应用堆栈。参数校验属同一门，使无效 CIDR 或环境名在流水线验证失败，而非堆栈创建中途带部分资源失败。从模板生成文档，包括参数描述和输出契约，使消费者无部落知识对齐。每模板所有权元数据，如团队、服务和默认应用的成本分摊标签，使漂移和成本报告自第一天可行动。投资这些流水线门的组织发现基础设施变更速度上升而非下降，因为评审者信任预览和测试，生产堆栈运维成为日常部署而非协商风险。考试期待 IaC 答案在模板编写之外包含此测试和验证层。

### 模块化和堆栈组合

大模板单文件难维护，因此设计按层组合堆栈：网络、共享服务、数据、应用层和可观测。嵌套堆栈和 CloudFormation StackSets 从中心账户把同一模板部署多账户多 Region，这正是组织标准化落地基线和工作负载基线的方式。AWS Cloud Development Kit 让团队以熟悉编程语言定义基础设施并合成到 CloudFormation 模板，以团队须理解控制的合成步骤为价，增加构件、测试和可复用库。Terraform 是多类部署替代，有自有状态和提供商模型，专业设计要点是一致工具、经评审模块和状态纪律，而非工具忠诚。

模块设计有纪律回答复用问题。VPC 模块拥有 CIDR 切分、子网层、路由表和网关放置，应用模块按输出消费子网而非重定义网络。数据库模块拥有加密、备份、Multi AZ 和按环境类参数组选择。变更影响受控，因为模块更新经其所有堆栈以变更集和测试流动。堆栈间循环依赖是设计异味，由按正确方向分层输出解决，通常网络输出向下为应用堆栈消费。场景预发布漂移当两环境是相同模块版本参数实例时防住。

### 代码中的护栏

代码本身不使基础设施安全，因此 IaC 设计把模板与政策配对。CloudFormation 模板在流水线验证，cfn lint 式检查和 Checkov 或其他工具 tfsec 等价安全扫描器在部署前捕公开存储桶和未加密卷，SCP 加 Config 规则在模板错误达账户时提供运行时后援。变更集执行前预览堆栈更新，是 IaC 等价部署试运行。堆栈策略可在堆栈运维中保护关键资源防意外删除或更新。

所有权和生命周期完成模式。每堆栈有负责人、流水线、漂移评审节奏和尊重数据保留及依赖堆栈的删除程序。退役也是模板变更，快照和导出有意处理。命名和标签标准活在模板和标签策略中，使域 3 课成本分摊在重建后存续。专业 IaC 答案因此是代码库，带评审、模块化、政策检查、流水线和漂移更正，环境重生成而非被记忆。

## 实践运作方式

把环境拆为分层堆栈，每环境参数，经 StackSets 部署到账户。命令块以环境参数从网络模板创建堆栈。

```bash
aws cloudformation create-stack --stack-name prod-network --template-body file://network.yaml --parameters ParameterKey=Environment,ParameterValue=prod ParameterKey=VpcCidr,ParameterValue=10.40.0.0/16 --capabilities CAPABILITY_NAMED_IAM --region us-east-1
```

步骤 1：维修窗口导入或重建，把现有生产资源置于模板控制，导入中发现每手工变更记为缺陷防再发。

步骤 2：模板拆为网络、数据、应用和可观测堆栈，显式输出和每环境参数。从参数移除机密，代以引用机密存储。

步骤 3：经带验证、安全扫描和变更集评审流水线部署堆栈。用 StackSets 从中心账户把基线堆栈滚到新账户。

步骤 4：按计划启用漂移检测，对漂移告警，经模板变更或计划导入更正漂移，绝不接受控制台编辑作新事实。

### 对比

| IaC 要素 | 设计目的 | 防的失败 |
| --- | --- | --- |
| 参数化模板 | 一设计多环境 | 分叉模板漂移分开 |
| 带输出分层堆栈 | 受控变更和明确依赖 | 循环堆栈和意外跨层编辑 |
| 跨账户 StackSets | 标准落地基线和基线 | 手工建账户设置不一致 |
| 变更集和扫描 | 应用前预览和政策检查 | 生产意外破坏性更新 |
| 计划漂移检测 | 控制台编辑成可见缺陷 | 生产原地补丁被忘记 |

:::predict 经过审核的模板变更拟启用存储公开访问，并将数据库密码作为参数默认值嵌入。批准基础设施变更前，审核人员应要求什么？
除非获批需求有充分依据，否则应拒绝公开访问，并从模板中移除密码。将密钥存入受管密钥存储，并仅向部署角色或工作负载角色授予所需权限。检查变更集对资源的实际影响，验证模板和策略检查，然后将同一份已审核构件逐步发布到各环境。参数应表示非敏感的环境差异。模板及其变更历史仍是可审计的事实来源。
:::

:::warning 常见误区
- 控制台建生产，事后凭记忆记录。
- 每环境分叉模板，直至预发布和生产编码不同系统。
- 数据库密码存版本控制中普通模板参数。
- 有状态生产资源不带变更集应用堆栈更新。
- 接受漂移为正常，而非经模板更正。
:::

:::exam-lens 考试重点
- 在经评审、参数化、版本控制的模板中定义基础设施。
- 按层组合堆栈，输出流向消费堆栈。
- 以 StackSets 跨账户 Region 部署基线。
- 应用前以变更集验证、扫描和预览变更。
- 按计划检测和更正漂移。
:::

## 总结

- 模板是可审计事实来源。
- 参数承载环境变体，模块承载复用。
- 变更集执行前预览影响。
- 漂移检测使手工编辑可见。
- 机密属于机密存储，不属于模板。
