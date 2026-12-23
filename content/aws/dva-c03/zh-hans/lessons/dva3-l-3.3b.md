---
id: dva3-l-3.3b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.3
lang: zh-hans
title: 部署策略：金丝雀、线性、蓝绿、滚动和不可变
summary: 为 Lambda、ECS、EC2 和 Elastic Beanstalk 选择并配置部署策略：CodeDeploy 预定义配置、SAM DeploymentPreference、Elastic Beanstalk 部署策略以及回滚行为。
sources:
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: 2026-12-13
  expect:
  - canary
  - linear
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
  title: Deploying applications to Elastic Beanstalk environments
  checked: 2026-12-13
  expect:
  - rolling
- url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
  title: Deploy an existing application version (Elastic Beanstalk)
  checked: 2026-12-13
  expect:
  - immutable
  - rolling
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
  title: Working with deployments in CodeDeploy
  checked: 2026-12-13
  expect:
  - in-place
  - blue/green
---

:::brief 缺陷版本一次性命中全部用户且缺乏回滚缓冲
三个团队共用同一个发布日历。无服务器订单团队希望新 Lambda 代码先触达一小部分用户。目录团队在 Application Load Balancer 后的 Amazon ECS 上运行容器化服务，如果发布失败，需要在几秒钟内切回旧版本。遗留报表应用运行在包含四个实例的 Elastic Beanstalk 上，上一次全部一次（all-at-once）部署导致了五分钟的服务中断。平台负责人要求每个团队选择一种具备清晰回滚机制的部署策略。本课对比这些策略并说明如何在 AWS 上进行配置。
:::

## 对比 canary、linear、blue/green、rolling 与 immutable 部署

### 策略概览

- **全部一次（All at once）**：一步替换所有实例或版本。速度最快，但所有用户都会遇到故障，且在基于实例的平台上会产生停机时间。
- **滚动（Rolling）**：分批替换实例。除非额外增加实例，否则部署期间容量会下降。
- **带附加批处理的滚动（Rolling with additional batch）**：先启动一个额外的批次，从而使完整容量始终保持可用。
- **不可变（Immutable）**：使用新版本启动一整套新实例，检查通过后将其切入并终止旧实例。速度较慢，但失败仅影响新实例。
- **蓝绿（Blue/green）**：在旧版本（蓝）旁边运行新版本（绿），并在负载均衡器或 DNS 层切换流量。回滚意味着切换回去。
- **金丝雀（Canary）**：在设定时间内将一小部分流量发送到新版本，然后再发送剩余全部流量。
- **线性（Linear）**：按固定时间间隔以相等的步长逐步切换流量。

### 适用于 AWS Lambda 的 CodeDeploy

Lambda 部署在别名背后的两个版本之间切换流量。预定义配置包括：

- `CodeDeployDefault.LambdaCanary10Percent5Minutes`（另有 10、15 和 30 分钟变体）：在指定间隔内发送 10% 流量，随后发送 100%。
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute`（另有每 2、3 和 10 分钟变体）：每个时间间隔增加 10%。
- `CodeDeployDefault.LambdaAllAtOnce`。

在 AWS SAM 中，`DeploymentPreference` 使用简短名称（如 `Canary10Percent5Minutes`、`Linear10PercentEvery1Minute` 或 `AllAtOnce`）设置类型，并可配置 `Alarms` 和 `Hooks`。SAM 会为您创建 CodeDeploy 应用程序、部署组和角色。如果触发告警或钩子失败，CodeDeploy 会将别名移回旧版本。

### 适用于 Amazon ECS 的 CodeDeploy

ECS 蓝绿部署会创建一个**替代任务集（replacement task set）**，并将其注册到负载均衡器背后的第二个目标组。流量会使用金丝雀、线性或全部一次配置（例如 `CodeDeployDefault.ECSCanary10Percent5Minutes`、`ECSLinear10PercentEvery1Minutes`、`ECSAllAtOnce`）从原始目标组迁移到替代目标组。可选的**测试侦听器**（例如端口 8443）允许钩子在生产流量进入之前测试新任务。成功后，原始任务集会在您设定的等待时间后终止，从而保留一个快速回滚窗口。

### 适用于 EC2 和本地部署的 CodeDeploy

就地部署会在每个实例上停止应用、安装新修订版并重新启动，同时遵循最小健康主机规则：`CodeDeployDefault.AllAtOnce`、`HalfAtATime` 或 `OneAtATime`（未指定时的默认值）。EC2 上的蓝绿部署会预置一个替代机群（例如通过复制 Auto Scaling 组），安装修订版，然后重新路由负载均衡器。

### Elastic Beanstalk 部署策略

| 策略 | 停机时间 | 部署期间容量 | 回滚 | 成本 |
|---|---|---|---|---|
| 全部一次（All at once） | 有 | 短时间内无可用容量 | 重新部署旧版本 | 无额外成本 |
| 滚动（Rolling） | 无 | 减少一个批次 | 重新部署旧版本 | 无额外成本 |
| 带附加批处理的滚动（Rolling with additional batch） | 无 | 完整容量 | 重新部署旧版本 | 多一个额外批次 |
| 不可变（Immutable） | 无 | 完整容量外加一套新实例 | 终止新实例 | 短时间内翻倍 |
| 流量拆分（Traffic splitting） | 无 | 完整容量外加一套新实例 | 将流量切回 | 短时间内翻倍 |

要在 Elastic Beanstalk 上实现完整的蓝绿部署，您可以创建第二个环境并**交换环境 URL**（即 DNS CNAME 交换）。

### 如何选择策略

| 场景 | 合适选择 |
|---|---|
| 无服务器函数，希望从真实流量中获得早期预警 | 带告警的 Lambda 金丝雀部署 |
| 负载均衡器背后的容器，需要即时回滚 | ECS 蓝绿部署 |
| Elastic Beanstalk，不允许停机，不能降低容量 | 带附加批处理的滚动或不可变部署 |
| 发布绝不能触碰现有实例 | 不可变部署 |
| 开发环境，速度最重要 | 全部一次 |

### 健康信号与回滚窗口

部署策略控制软件如何迁移。健康信号决定是否继续推进。发布前，请确认负载均衡器目标组使用正确的健康检查路径，并且应用只有在能够处理请求后才报告就绪。容器虽然启动，但无法连接数据库时，不应接收生产流量。对于 ECS 蓝绿部署，请检查两个目标组和测试侦听器。对于 Elastic Beanstalk，请在每个批次后检查环境健康状态。部署状态显示成功，并不能证明客户可以完成事务。

观察期应足以覆盖有代表性的流量，同时在此期间保留旧版本。告警应衡量用户可见的故障和延迟，而不只是进程是否运行。请在非生产环境中验证回滚操作，包括数据库兼容性和外部副作用。回滚可以恢复应用代码或流量路由，但不会自动撤销新版本已经写入的数据。记录部署标识、告警状态和目标版本，以便说明流量为何切换或回退。

## 将流量切换与 CloudWatch 告警回滚绑定

**订单团队（Lambda）**在 SAM 模板中配置：

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent10Minutes
      Alarms:
        - !Ref OrdersErrorsAlarm
        - !Ref OrdersLatencyAlarm
```

每次发布时，`live` 别名的 10% 调用会在 10 分钟内流向新版本。若无告警触发，剩余流量随后切换。您可以查看别名上的权重：

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**目录团队（ECS）**用于蓝绿部署的 AppSpec：

```yaml
version: 0.0
Resources:
  - TargetService:
      Type: AWS::ECS::Service
      Properties:
        TaskDefinition: "arn:aws:ecs:eu-west-1:111122223333:task-definition/catalog:42"
        LoadBalancerInfo:
          ContainerName: "catalog"
          ContainerPort: 8080
Hooks:
  - AfterAllowTestTraffic: "CatalogSmokeTest"
```

部署组使用 `CodeDeployDefault.ECSLinear10PercentEvery1Minutes`，并在成功后将原始任务集保留 30 分钟，因此回滚只需切换流量即可。

**报表团队（Elastic Beanstalk）**在 `.ebextensions` 或控制台中设置策略：

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

四个实例保持服务状态。系统先启动一个额外实例，然后以每次一个实例的批次进行替换。

:::predict 在 5 分钟内切流 10% 的 canary 部署中，关联的 CloudWatch 告警进入 ALARM 状态后会怎样？
CodeDeploy 会停止发布并自动将流量切回上一个健康版本。
:::

:::warning 避免在高影响客户接口上使用 all-at-once 切换
- **没有配置告警的金丝雀部署。** 即使错误率上升，流量仍会在等待期结束后继续切换。务必附加告警。
- **混淆金丝雀与线性部署。** 金丝雀分两步（先小部分流量，再全部）；线性分为多个等步长阶段。
- **在已满负荷运行的机群上执行滚动部署。** 用户会遇到响应变慢。请使用附加批处理或不可变部署。
- **过早终止蓝色环境。** 这会失去快速回滚能力。请将其保留一段等待期。
- **只有新版本才能理解的数据库变更。** 蓝绿部署和金丝雀部署会同时运行两个版本。请先进行向后兼容的模式变更。
- **以为在类似生产的开发测试中使用“全部一次”毫无风险。** 它会掩盖渐进式发布才会暴露的问题；请在预发布（staging）环境中测试实际采用的策略。
:::

:::exam-lens 在风险、速度与成本之间选择部署策略
- 将需求（零停机、快速回滚、完整容量、最低成本、小爆炸半径）匹配到对应策略。
- 熟记 Lambda、ECS 和 EC2 的 CodeDeploy 预定义配置，以及 EC2 的默认配置 `OneAtATime`。
- 配置包含类型、告警和钩子的 SAM `DeploymentPreference`。
- 对比 Elastic Beanstalk 策略，包括不可变、流量拆分以及用于蓝绿部署的 URL 交换。
- 当两个版本同时运行时，规划向后兼容的数据变更。

核心要点：

- 策略在速度与风险之间权衡：全部一次、滚动、带附加批处理的滚动、不可变、蓝绿、金丝雀、线性。
- Lambda 流量切换在别名上运行，配合 CodeDeploy 金丝雀、线性或全部一次配置。
- ECS 蓝绿部署使用两个目标组、一个可选的测试侦听器以及终止旧任务前的等待期。
- Elastic Beanstalk 提供五种部署策略，外加用于蓝绿部署的环境 URL 交换。
- 告警和钩子可以将任何渐进式策略转化为自动回滚机制。
:::
