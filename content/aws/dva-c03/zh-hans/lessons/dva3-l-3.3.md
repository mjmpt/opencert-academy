---
id: dva3-l-3.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: zh-hans
title: 使用 AWS CodePipeline、CodeBuild 和 CodeDeploy 实现 CI/CD
summary: 使用经过批准的发布流水线：检查 CodePipeline 阶段和操作，跟进源触发器，构建并测试构件，使用审批，并通过 CloudFormation 或 CodeDeploy 在环境间部署。
sources:
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
  title: What is AWS CodePipeline?
  checked: 2026-12-13
  expect:
  - pipeline
  - stage
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/approvals.html
  title: Add a manual approval action to a stage (CodePipeline)
  checked: 2026-12-13
  expect:
  - manual approval
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
  title: Update CloudFormation stacks using change sets
  checked: 2026-12-13
  expect:
  - change set
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Deploy containerized applications by using AWS container orchestration services
  - Use AWS AI tools to support CI/CD workflows
- url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_definitions.html
  title: Amazon ECS task definitions
  checked: 2026-12-13
  expect:
  - task definition
  - The Docker image
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief 控制台手工部署导致测试与生产配置漂移
变更窗口开始时，开发人员收到订单服务的发布工单。组织已经在 CodePipeline 中运行经过批准的流水线。开发人员需要确认构件已通过测试，遵循现有审批操作，部署获批版本并验证发布。另一个服务现在以容器运行，因此同一发布审查还要在扩大流量前检查其任务定义和运行状况。
:::

## 在 CodePipeline 中衔接 Source、Build、Test 与 Deploy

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

### 容器部署和 AI 辅助发布工作

对于容器工作负载，请选择与现有应用程序匹配的部署目标。Amazon ECS 任务定义描述容器映像、运行时设置和任务资源。Amazon EKS 使用 Deployment、Service 等 Kubernetes 清单。AWS Fargate 提供一种启动类型，无需管理底层服务器即可运行受支持的 ECS 任务或 EKS Pod。滚动更新以受控批次替换任务或 Pod。在扩大流量前，请验证运行状况检查、容量和回滚行为。映像标签和摘要应标识从测试晋级到生产的确切构件。

DVA-C03 还包括可用于支持 CI/CD 工作的 AWS AI 工具。它们可以帮助解释构建失败、起草验证脚本或建议部署后检查。请在现有且已批准的流水线中使用这些建议。针对已部署的版本运行检查，将结果与发布记录一起保存，并由配置的审批操作和服务角色控制晋级。考试指南要求开发人员使用 CI/CD 服务部署代码。指南将设计或创建流水线本身排除在目标角色之外。

AWS Quick 桌面应用可以将编码任务委派给 Kiro。开发人员可以用此工作流起草发布验证脚本，然后在现有流水线中运行经过审查的脚本。

```oca-walkthrough
{
  "id": "dva3-l-3-3-cicd-pipeline",
  "mode": "flow",
  "platform": "AWS CI/CD Services",
  "title": "使用 CodePipeline、CodeBuild 与 CodeDeploy 的自动化 CI/CD 交付",
  "caption": "每个阶段生成不可变工件，并以自动化检查作为晋级门禁。",
  "trademark": "基于 AWS 官方文档的示意图。Amazon Web Services 与 AWS 是 Amazon.com, Inc. 或其关联公司的商标。OpenCert Academy 与 AWS 无隶属关系。",
  "nodes": [
    {
      "id": "src",
      "label": "Source",
      "sub": "提交触发运行"
    },
    {
      "id": "build",
      "label": "CodeBuild",
      "sub": "buildspec.yml 测试"
    },
    {
      "id": "deploy",
      "label": "CodeDeploy",
      "sub": "appspec.yml 发布"
    },
    {
      "id": "verify",
      "label": "Verify & Monitor",
      "sub": "告警与回滚"
    }
  ],
  "steps": [
    {
      "label": "1. 源码变更触发流水线",
      "note": "CodePipeline 检测到提交并打包源工件。",
      "activeNodes": [
        "src"
      ]
    },
    {
      "label": "2. 构建并运行自动测试",
      "note": "CodeBuild 编译代码、运行测试并输出带版本工件。",
      "activeNodes": [
        "build"
      ]
    },
    {
      "label": "3. 带生命周期钩子部署",
      "note": "CodeDeploy 执行切流前校验与受控流量切换。",
      "activeNodes": [
        "deploy"
      ]
    },
    {
      "label": "4. 监控与自动回滚",
      "note": "错误率超过阈值时 CloudWatch 告警触发自动回滚。",
      "activeNodes": [
        "verify"
      ]
    }
  ]
}
```

## 跨阶段规范使用 buildspec.yml 与 appspec.yml

该团队的流水线如下：

```
Source (GitHub main via CodeConnections)
  -> Build (CodeBuild: unit tests, sam build, sam package)
  -> Deploy-Dev (CloudFormation: create + execute change set, stack orders-dev)
  -> Test (CodeBuild: integration tests against orders-dev)
  -> Approve (manual approval, SNS to product owner, link to the change set)
  -> Deploy-Prod (CloudFormation: create change set, execute; CodeDeploy shifts Lambda traffic)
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
APPROVAL_TOKEN=$(aws codepipeline get-pipeline-state --name orders-pipeline \
  --query 'stageStates[?stageName==`Approve`].actionStates[?actionName==`ProductOwner`].latestExecution.token | [0][0]' \
  --output text)
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result 'status=Approved,summary=Release reviewed' \
  --token "$APPROVAL_TOKEN"
```

:::predict 哪个文件定义了 AWS CodeBuild 的阶段、命令与输出工件？
`buildspec.yml` 文件定义了 CodeBuild 的阶段、命令、报告与输出工件。
:::

:::warning 避免偏离版本控制的手工控制台热修复
- **在每个阶段重新构建。** 应只构建一次并传递构件。在生产阶段重新构建的结果可能与测试过的内容不一致。
- **跨账户部署因访问构件被拒而失败。** 构件密钥必须是客户管理型密钥，且其密钥策略必须允许目标账户角色访问；存储桶策略也同样需要允许。
- **没有审批记录。** 应使用受限审批人的手动审批操作，而不要依赖聊天消息口头确认。
- **在生产环境不使用变更集直接运行 CloudFormation。** 被替换的资源（例如重命名的 DynamoDB 表）可能会删除数据。请为生产环境审核变更集。
- **CodeBuild 无法访问私有数据库。** 请配置项目使其在 VPC 中运行，并指定子网和安全组。
- **在流水线中使用长期有效的访问密钥。** 请使用服务角色和连接（connections），切勿在构建变量中存放 IAM 用户密钥。
:::

:::exam-lens 明确 CodePipeline、CodeBuild 与 CodeDeploy 的职责
- 使用现有流水线检查和执行 CodePipeline、CodeBuild 和 CodeDeploy 中的源、构建、测试、审批和部署操作。
- 为需要审核的生产变更选择 CloudFormation 变更集。
- 了解各平台的 CodeDeploy 部署类型及其 AppSpec 钩子。
- 使用结合了 SNS 通知和 IAM 控制的手动审批操作。
- 明确跨账户部署所需条件：代入角色以及用于构件的客户管理型 KMS 密钥。

核心要点：

- CodePipeline 编排阶段和操作，并通过加密的 S3 存储桶传递构件。
- CodeBuild 根据 buildspec 运行构建和测试；CodeDeploy 部署到 EC2、Lambda 和 ECS。
- CloudFormation 操作创建并执行变更集；SAM 将 Lambda 流量切换交给 CodeDeploy 处理。
- 手动审批提供有记录且受权限控制的生产发布门禁。
- 跨账户流水线在目标账户中代入角色，并使用客户管理型密钥加密构件。
:::
