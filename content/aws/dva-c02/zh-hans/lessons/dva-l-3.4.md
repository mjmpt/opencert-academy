---
id: dva-l-3.4
exam: dva-c02
lang: zh-hans
title: "使用 AWS CodePipeline、CodeBuild 和 CodeDeploy 实现 CI/CD"
summary: "构建发布流水线：CodePipeline 阶段和操作、源触发器、CodeBuild 项目、手动审批、CloudFormation 和 CodeDeploy 部署操作、构件以及跨账户部署。"
---

## 场景

一个六人团队每天向订单服务代码库合并大约十个拉取请求（pull request）。但由于需要由一名成员在笔记本电脑上运行脚本，而且没有其他人知道具体步骤，因此每周只在周四晚上发布一次。CTO 希望每次合并到 `main` 分支后都能自动部署到测试环境，而生产发布需要产品负责人点击一次批准，并记录是谁批准了什么内容。本课将介绍 AWS CodePipeline、CodeBuild 和 CodeDeploy 如何协同工作来实现这一目标。

## 核心知识

### CodePipeline 概念

AWS CodePipeline 将发布建模为一条由**阶段（stages）**（Source、Build、Test、Deploy-Dev、Approve、Deploy-Prod）组成的**流水线（pipeline）**。每个阶段包含一个或多个按顺序或并行运行的**操作（actions）**。操作类别包括 **source**（源）、**build**（构建）、**test**（测试）、**deploy**（部署）、**approval**（审批）和 **invoke**（调用，例如调用 Lambda 函数或 Step Functions 状态机）。操作之间通过由 KMS 密钥加密的 S3 构件存储桶传递**构件（artifacts）**。一次**流水线执行（pipeline execution）**就是一次运行，可由源更改、计划任务、手动启动或 EventBridge 规则触发。每个阶段一次只能容纳一个执行，因此新的更改会根据执行模式（superseded 取代、queued 排队或 parallel 并行）等待或取代较旧的执行。

### 源操作和触发器

源提供程序包括通过 **AWS CodeConnections**（原名 AWS CodeStar Connections）连接的 GitHub、GitLab 和 Bitbucket 上的 Git 存储库、Amazon S3 对象和 Amazon ECR 镜像。流水线触发器可以按分支、标签和文件路径进行筛选，因此修改 `docs/` 不会触发发布。

### CodeBuild 项目

CodeBuild 项目定义了构建环境（托管镜像或来自 ECR 的自定义镜像、计算规模、构建需要访问私有资源时的 VPC 访问配置）、服务角色、环境变量以及 `buildspec.yml` 所在位置。构建按分钟计费。可使用**本地缓存**或 S3 缓存来加快依赖项下载速度。

### 部署操作

- **CloudFormation**：创建或更新堆栈，或者先创建**变更集（change set）**并在后续操作中执行。变更集会在实际发生之前显示将添加、修改或替换哪些资源，非常适合需要审核的生产部署。模板参数可以来自每个环境的配置文件。
- **CodeDeploy**：使用部署配置（全部一次、金丝雀、线性、蓝绿）部署到 EC2 和本地实例、Lambda 别名以及 ECS 服务。
- **ECS** 标准部署操作、**Elastic Beanstalk**、**S3**（静态网站）等。

对于无服务器应用，常见模式是：CodeBuild 运行 `sam build` 和 `sam package`，然后由 CloudFormation 部署操作创建并执行变更集；SAM 的 `DeploymentPreference` 会让 CloudFormation 将 Lambda 流量切换交给 CodeDeploy 处理。

### CodeDeploy 部署类型

| 平台 | 类型 | 说明 |
|---|---|---|
| EC2 / 本地 | 就地（In-place）或蓝绿（blue/green） | 实例上安装 CodeDeploy 代理，`appspec.yml` 包含 `BeforeInstall`、`AfterInstall`、`ApplicationStart`、`ValidateService` 等钩子 |
| AWS Lambda | 在别名上进行流量切换：金丝雀、线性、全部一次 | 钩子 `BeforeAllowTraffic`、`AfterAllowTraffic` |
| Amazon ECS | 负载均衡器后端配两个目标组的蓝绿部署 | 可选的测试侦听器，钩子如 `AfterAllowTestTraffic` |

### 手动审批

**审批操作**会暂停流水线，直到授权人员在控制台或 CLI 中批准或拒绝。它可以发送带有审核 URL（例如变更集或测试报告链接）和备注的 SNS 通知。IAM 权限 `codepipeline:PutApprovalResult` 控制谁可以批准。如果无人操作，审批将在七天后超时。每次批准或拒绝都会连同用户和备注一起被记录，从而满足审计要求。

### 跨账户和多区域流水线

许多公司将工具账户、dev 账户和 prod 账户分开。位于工具账户中的流水线通过在每个目标账户中代入**跨账户角色（cross-account role）**来向其他账户部署。构件存储桶的 KMS 密钥必须是**客户管理型密钥（customer managed key）**，且其密钥策略允许这些角色解密，因为 AWS 托管的 S3 密钥无法跨账户共享。操作也可以在其他区域运行，只需为每个区域配置一个构件存储。

## 实践运作方式

该团队的流水线如下：

```
Source (通过 CodeConnections 连接 GitHub main)
  -> Build (CodeBuild：单元测试，sam build，sam package)
  -> Deploy-Dev (CloudFormation：创建 + 执行变更集，堆栈 orders-dev)
  -> Test (CodeBuild：针对 orders-dev 的集成测试)
  -> Approve (手动审批，向产品负责人发送 SNS，附带变更集链接)
  -> Deploy-Prod (CloudFormation：创建变更集并执行；CodeDeploy 切换 Lambda 流量)
```

构建 buildspec 中将构件传递给部署操作的部分：

```yaml
version: 0.2
phases:
  build:
    commands:
      - sam build
      - sam package --s3-bucket "$ARTIFACT_BUCKET" --output-template-file packaged.yaml
artifacts:
  files:
    - packaged.yaml
    - config/dev.json
    - config/prod.json
```

`config/prod.json` 以 CloudFormation 操作的模板配置格式保存生产环境的堆栈参数：

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

生产阶段的两个 CloudFormation 操作依次使用 `CHANGE_SET_REPLACE` 和 `CHANGE_SET_EXECUTE` 模式。在两者之间，审批操作允许产品负责人审阅变更集。执行变更集时，模板中的 `DeploymentPreference` 会在 `live` 别名上启动 CodeDeploy 金丝雀部署。

通过 CLI 检查运行状态并提交审批：

```bash
aws codepipeline get-pipeline-state --name orders-pipeline \
  --query "stageStates[].{stage:stageName,status:latestExecution.status}"
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result summary="Release 2026-11-24 approved",status=Approved \
  --token <token-from-get-pipeline-state>
```

## 常见误区

- **在每个阶段重新构建。** 应只构建一次并传递构件。在生产阶段重新构建的结果可能与测试过的内容不一致。
- **跨账户部署因访问构件被拒而失败。** 构件密钥必须是客户管理型密钥，且其密钥策略必须允许目标账户角色访问；存储桶策略也同样需要允许。
- **没有审批记录。** 应使用受限审批人的手动审批操作，而不要依赖聊天消息口头确认。
- **在生产环境不使用变更集直接运行 CloudFormation。** 被替换的资源（例如重命名的 DynamoDB 表）可能会删除数据。请为生产环境审核变更集。
- **CodeBuild 无法访问私有数据库。** 请配置项目使其在 VPC 中运行，并指定子网和安全组。
- **在流水线中使用长期有效的访问密钥。** 请使用服务角色和连接（connections），切勿在构建变量中存放 IAM 用户密钥。

## 考试重点

- 使用 CodePipeline、CodeBuild 和 CodeDeploy 设计包含源、构建、测试、审批和部署阶段的流水线。
- 为需要审核的生产变更选择 CloudFormation 变更集。
- 了解各平台的 CodeDeploy 部署类型及其 AppSpec 钩子。
- 使用结合了 SNS 通知和 IAM 控制的手动审批操作。
- 明确跨账户部署所需条件：代入角色以及用于构件的客户管理型 KMS 密钥。

## 总结

- CodePipeline 编排阶段和操作，并通过加密的 S3 存储桶传递构件。
- CodeBuild 根据 buildspec 运行构建和测试；CodeDeploy 部署到 EC2、Lambda 和 ECS。
- CloudFormation 操作创建并执行变更集；SAM 将 Lambda 流量切换交给 CodeDeploy 处理。
- 手动审批提供有记录且受权限控制的生产发布门禁。
- 跨账户流水线在目标账户中代入角色，并使用客户管理型密钥加密构件。
