---
id: dva3-l-3.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-3.2
lang: zh-hans
title: 自动化部署测试：测试阶段、CodeBuild 报告和流量前检查
summary: 在交付流水线中运行自动化测试：CodeBuild 测试报告、针对已部署阶段的集成测试、在流量切换前验证新 Lambda 版本的 CodeDeploy 生命周期钩子，以及 API Gateway 金丝雀检查。
sources:
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
  title: Build specification reference for CodeBuild
  checked: 2026-12-13
  expect:
  - buildspec
  - phases
- url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
  title: Test reports in AWS CodeBuild
  checked: 2026-12-13
  expect:
  - test report
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
  title: AppSpec hooks section (CodeDeploy)
  checked: 2026-12-13
  expect:
  - beforeallowtraffic
  - afterallowtraffic
- url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
  title: Deploying serverless applications gradually with AWS SAM
  checked: 2026-12-13
  expect:
  - deploymentpreference
  - canary
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
  title: Set up an API Gateway canary release deployment
  checked: 2026-12-13
  expect:
  - canary
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
  title: 'Content Domain 3: Testing and Deployment (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to generate tests and automate repetitive testing workflows
  - Create application test events
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief 缺乏测试门禁导致损坏构建进入部署阶段
订单服务现在有了流水线，但唯一的测试只是“构建编译通过”。上周五的一次发布通过了流水线却导致结账功能崩溃，因为一个新字段名与 DynamoDB 表属性不匹配。只要对已部署的 API 发起一次调用，就能捕获这个错误。事后复盘提出了三项要求：在流水线中显示单元测试结果、在提升到下一个环境前对已部署的 dev 阶段运行集成测试，以及在任何客户流量到达生产环境的新 Lambda 版本之前执行一次检查。本课介绍如何使用 AWS 服务自动化这些检查。
:::

## 自动化测试阶段、CodeBuild 报告与切流前钩子

### 测试在流水线中的运行位置

| 阶段 | 运行内容 | AWS 工具 | 何时使发布失败 |
|---|---|---|---|
| 构建 | 单元测试、代码检查（linting）、静态分析 | CodeBuild `build` 阶段 | 任何测试失败 |
| 部署到 dev 或 test | 针对真实资源的集成测试和契约测试 | 部署操作之后的 CodeBuild 测试操作 | API 返回错误的数据或状态 |
| 生产流量前 | 新版本接收流量前的冒烟测试 | CodeDeploy `BeforeAllowTraffic` 钩子 | 钩子报告 `Failed` |
| 生产流量切换期间 | 流量移动期间监控告警 | 配合 CloudWatch 告警的 CodeDeploy | 任何告警进入 `ALARM` 状态 |
| 生产流量后 | 流量切换完成后的最终检查 | CodeDeploy `AfterAllowTraffic` 钩子 | 钩子报告 `Failed` |

流水线早期的测试成本低、速度快。流水线后期的测试速度较慢，但能捕获只有真实资源才会暴露的问题：IAM 权限、表属性名称、服务配额、网络访问。

### CodeBuild 和 buildspec

AWS CodeBuild 在托管容器中运行构建和测试命令。`buildspec.yml` 文件定义了**阶段（phases）**（`install`、`pre_build`、`build`、`post_build`）、环境变量（包括来自 Parameter Store 和 Secrets Manager 的值）、传递给下一阶段的**构件（artifacts）**以及**报告（reports）**。如果命令以非零状态退出，该阶段即失败，构建失败也会导致流水线操作失败。

### CodeBuild 测试报告

buildspec 的 `reports` 部分用于收集测试结果文件（如 JUnit XML、Cucumber JSON、TestNG XML 和 NUnit 格式）以及代码覆盖率报告（例如 JaCoCo、Cobertura、Clover、SimpleCov）。CodeBuild 会在控制台中显示每个报告组的通过与失败计数及趋势，以便审核人员无需阅读原始日志即可看到哪个测试失败。

### 部署后的集成测试

流水线 dev 或 test 阶段中的一个独立 CodeBuild 操作会针对已部署的端点运行集成测试。部署操作会导出 API URL（例如作为输出变量传递的 CloudFormation 输出，或通过 `aws cloudformation describe-stacks` 读取）。测试会创建测试数据、调用 API、检查响应并清理数据。它们使用仅具有测试环境访问权限的专用测试角色。

### 适用于 Lambda 的 CodeDeploy 生命周期钩子

当 CodeDeploy（直接调用或通过 SAM `DeploymentPreference`）在 Lambda 别名上切换流量时，AppSpec 文件可以指定两个钩子函数：

- **`BeforeAllowTraffic`**：在新版本发布之后、任何流量移动到它之前运行。测试函数直接用测试事件调用新版本并检查结果。
- **`AfterAllowTraffic`**：在所有流量移动完成后运行，用于最终验证。

每个钩子函数必须通过调用 CodeDeploy API `PutLifecycleEventHookExecutionStatus` 上报 `Succeeded` 或 `Failed` 来报告其结果。返回 `Failed` 结果或超时未响应都会停止部署并将别名回滚。对于 ECS 蓝绿部署，还有更多钩子，包括 `AfterAllowTestTraffic`，它在**测试侦听器**将测试流量发送到新任务集之后运行。

### 将告警用作自动化测试

部署可以列出 CloudWatch 告警（错误率、延迟或结账失败等业务指标）。如果在金丝雀或线性流量切换期间任何告警进入 `ALARM` 状态，CodeDeploy 会停止并回滚。这将生产监控变成了发布门禁。

### API Gateway 金丝雀发布

REST API 阶段可以配置**金丝雀（canary）**：将阶段流量的一个百分比发送给新部署，其余流量留在当前部署上。金丝雀拥有自己的日志和指标，并且可以覆盖阶段变量，从而调用不同的 Lambda 别名。在检查金丝雀的指标后，您可以**提升（promote）**它（使其成为该阶段的正式部署）或将其删除。

### AI 辅助生成测试

DVA-C03 的测试任务新增了使用 AWS AI 工具生成测试和自动化重复测试工作的内容。开发人员可以让已批准的编码助手根据处理函数、验收标准或缺陷报告起草单元测试。请根据实际契约审查建议的测试用例。检查预期行为和失败行为，包括无效输入、重试、重复事件和边界值。在生成构件的同一构建中运行测试，发布测试结果，并检查预期分支的覆盖率。生成的测试可能会重复实现中的假设，因此测试通过本身不能证明断言有用。

使用自动化减少重复手工操作：每次代码更改后运行单元测试和回归测试，部署到测试环境，使用有代表性的事件运行集成检查，并将报告与构建标识符一起保存。测试范围和发布决定应由人员负责批准。不要让助手生成的代码或审批文本绕过现有流水线的权限和审查控制。

Kiro 可以将提示或经过审查的规范转换为代码和功能测试。开发人员可以让它根据处理函数或验收标准起草单元测试，然后审查并运行这些测试。

## 让单元、集成与冒烟测试尽早拦截流水线

构建阶段中的**带报告的单元测试**：

```yaml
version: 0.2
phases:
  install:
    runtime-versions:
      python: 3.13
    commands:
      - pip install -r requirements-dev.txt
  build:
    commands:
      - pytest tests/unit --junitxml=reports/unit.xml --cov=src --cov-report=xml:reports/coverage.xml
      - sam build
reports:
  unit-tests:
    files: [unit.xml]
    base-directory: reports
    file-format: JUNITXML
  coverage:
    files: [coverage.xml]
    base-directory: reports
    file-format: COBERTURAXML
artifacts:
  files: ['**/*']
  base-directory: .aws-sam/build
```

在 dev 部署之后运行的第二个 CodeBuild 项目中的**集成测试**：

```yaml
version: 0.2
phases:
  build:
    commands:
      - export API_URL=$(aws cloudformation describe-stacks --stack-name orders-dev --query "Stacks[0].Outputs[?OutputKey=='ApiUrl'].OutputValue" --output text)
      - pytest tests/integration --junitxml=reports/integration.xml
reports:
  integration-tests:
    files: [integration.xml]
    base-directory: reports
```

测试使用新字段提交订单，将其读回并检查存储的属性名称。周五的那个错误会在这里（dev 环境中）被捕获。

在 SAM 模板中声明的**生产环境流量前钩子**：

```yaml
CreateOrderFunction:
  Type: AWS::Serverless::Function
  Properties:
    AutoPublishAlias: live
    DeploymentPreference:
      Type: Canary10Percent5Minutes
      Alarms:
        - !Ref CheckoutErrorsAlarm
      Hooks:
        PreTraffic: !Ref PreTrafficCheckFunction
```

钩子函数调用新版本并回传状态：

```python
import boto3, json, os
cd = boto3.client("codedeploy")
lam = boto3.client("lambda")

def handler(event, context):
    status = "Succeeded"
    try:
        r = lam.invoke(FunctionName=os.environ["NEW_VERSION_ARN"],
                       Payload=json.dumps({"body": json.dumps({"items": [{"sku": "TEST", "qty": 1}], "dryRun": True})}))
        body = json.loads(r["Payload"].read())
        if r.get("FunctionError") or body.get("statusCode") != 200:
            status = "Failed"
    except Exception:
        status = "Failed"
    cd.put_lifecycle_event_hook_execution_status(
        deploymentId=event["DeploymentId"],
        lifecycleEventHookExecutionId=event["LifecycleEventHookExecutionId"],
        status=status)
```

SAM 通过模板为钩子设置新版本 ARN（常见模式是引用 `CreateOrderFunction.Version` 的环境变量）。钩子角色需要对函数拥有 `lambda:InvokeFunction` 权限，并拥有 `codedeploy:PutLifecycleEventHookExecutionStatus` 权限。

:::predict 哪个 CodeDeploy 钩子会在切入任何真实流量前验证新的 Lambda 版本？
BeforeAllowTraffic 钩子负责切流前校验，失败时会中止部署。
:::

:::warning 避免忽略 buildspec 测试命令的非零退出码
- **钩子函数从未报告状态。** 部署会一直等待直到钩子超时，然后失败。请务必调用 `PutLifecycleEventHookExecutionStatus`，在错误分支中也一样。
- **针对生产数据运行集成测试。** 请使用具有独立资源的测试阶段，或使用带有测试标记的空跑（dry-run）请求。
- **配置了测试报告但文件放在错误目录。** `base-directory` 和 `files` 模式必须与测试运行器写入的路径相匹配。
- **部署未配置告警。** 没有告警的金丝雀只是推迟了不良版本的上线。请附加错误和延迟告警。
- **测试之间相互依赖数据。** 并行运行会随即出现随机失败。每个测试应创建并清理自己的记录。
- **为节省时间而跳过测试。** 可以通过并行的 CodeBuild 批次来提速。
:::

:::exam-lens 衔接 CodeBuild 测试报告与 CodeDeploy 生命周期钩子
- 将单元测试、集成测试和冒烟测试安排在正确的流水线阶段。
- 配置 CodeBuild buildspec 阶段和 `reports` 部分，以收集测试结果和覆盖率。
- 为 Lambda 使用 CodeDeploy `BeforeAllowTraffic` 和 `AfterAllowTraffic` 钩子，并知道钩子必须上报其状态。
- 附加 CloudWatch 告警，使部署能够自动回滚。
- 使用 API Gateway 金丝雀发布，以部分阶段流量测试新部署。

核心要点：

- 在每个阶段自动化测试：构建时运行单元测试，部署后运行集成测试，生产流量前运行冒烟测试。
- CodeBuild 根据 buildspec 运行测试并发布 JUnit 和覆盖率报告。
- CodeDeploy Lambda 钩子在流量前后验证新版本，并报告 `Succeeded` 或 `Failed`。
- 流量切换期间的告警是带有回滚能力的自动化生产测试。
- API Gateway 金丝雀在正式提升前将阶段的部分流量发送给新部署。
:::
