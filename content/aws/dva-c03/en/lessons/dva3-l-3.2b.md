---
id: dva3-l-3.2b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-3.2]
lang: en
title: "Automating deployment testing: test stages, CodeBuild reports and pre-traffic checks"
summary: "Run automated tests inside the delivery pipeline: CodeBuild test reports, integration tests against a deployed stage, CodeDeploy lifecycle hooks that validate a new Lambda version before traffic, and API Gateway canary checks."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
    title: "Build specification reference for CodeBuild"
    checked: 2026-12-13
    expect: ["buildspec", "phases"]
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/test-reporting.html
    title: "Test reports in AWS CodeBuild"
    checked: 2026-12-13
    expect: ["test report"]
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/reference-appspec-file-structure-hooks.html
    title: "AppSpec hooks section (CodeDeploy)"
    checked: 2026-12-13
    expect: ["beforeallowtraffic", "afterallowtraffic"]
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
    title: "Deploying serverless applications gradually with AWS SAM"
    checked: 2026-12-13
    expect: ["deploymentpreference", "canary"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/canary-release.html
    title: "Set up an API Gateway canary release deployment"
    checked: 2026-12-13
    expect: ["canary"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain3.html
    title: "Content Domain 3: Testing and Deployment (DVA-C03)"
    checked: 2026-12-13
    expect: ["Use AWS AI tools to generate tests and automate repetitive testing workflows", "Create application test events"]
  - url: https://aws.amazon.com/documentation-overview/kiro/
    title: "Kiro Documentation (AWS)"
    checked: 2026-12-13
    expect: ["generating code, tests", "Spec-driven coding"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Broken build passes deploy stage because tests lacked gating
The order service now has a pipeline, but its only test is "the build compiled". Last Friday a release passed the pipeline and broke the checkout because a new field name did not match the DynamoDB table attribute. The bug would have been caught by a single call to the deployed API. The post-incident review asks for three things: unit test results visible in the pipeline, an integration test that calls the deployed dev stage before promotion, and a check that runs against the new Lambda version in production before any customer traffic reaches it. This lesson covers how to automate those checks with AWS services.
:::

## Automate test stages, CodeBuild reports, and pre-traffic hooks

### Where tests run in a pipeline

| Stage | What runs | AWS tool | Fails the release when |
|---|---|---|---|
| Build | Unit tests, linting, static analysis | CodeBuild `build` phase | Any test fails |
| Deploy to dev or test | Integration and contract tests against real resources | CodeBuild test action after the deploy action | API returns wrong data or status |
| Production pre-traffic | Smoke test of the new version before it gets traffic | CodeDeploy `BeforeAllowTraffic` hook | The hook reports `Failed` |
| Production during shift | Watch alarms while traffic moves | CodeDeploy with CloudWatch alarms | An alarm enters `ALARM` |
| Production post-traffic | Final checks after the shift | CodeDeploy `AfterAllowTraffic` hook | The hook reports `Failed` |

Tests early in the pipeline are cheap and fast. Tests late in the pipeline are slower but catch problems only real resources show: IAM permissions, table attribute names, service quotas, network access.

### CodeBuild and buildspec

AWS CodeBuild runs build and test commands in a managed container. The `buildspec.yml` file defines **phases** (`install`, `pre_build`, `build`, `post_build`), environment variables (including values from Parameter Store and Secrets Manager), **artifacts** to pass to the next stage and **reports**. A command that exits with a non-zero status fails the phase, and a failed build fails the pipeline action.

### CodeBuild test reports

The `reports` section of the buildspec collects test result files in formats such as JUnit XML, Cucumber JSON, TestNG XML and NUnit, plus code coverage reports (for example JaCoCo, Cobertura, Clover, SimpleCov). CodeBuild shows pass and fail counts and trends for each report group in the console, so a reviewer can see which test failed without reading raw logs.

### Integration tests after deployment

A separate CodeBuild action in the dev or test stage of the pipeline runs integration tests against the deployed endpoint. The deploy action exports the API URL (for example a CloudFormation output, passed as an output variable or read with `aws cloudformation describe-stacks`). The tests create test data, call the API, check responses and clean up. They use a dedicated test role with access only to the test environment.

### CodeDeploy lifecycle hooks for Lambda

When CodeDeploy (directly, or through SAM `DeploymentPreference`) shifts traffic on a Lambda alias, the AppSpec file can name two hook functions:

- **`BeforeAllowTraffic`**: runs after the new version is published and before any traffic moves to it. A test function invokes the new version directly with a test event and checks the result.
- **`AfterAllowTraffic`**: runs after all traffic has moved, for final validation.

Each hook function must report its result by calling the CodeDeploy API `PutLifecycleEventHookExecutionStatus` with `Succeeded` or `Failed`. A `Failed` result, or no answer before the timeout, stops the deployment and rolls the alias back. For ECS blue/green deployments there are more hooks, including `AfterAllowTestTraffic`, which runs after a **test listener** sends test traffic to the new task set.

### Alarms as automated tests

A deployment can list CloudWatch alarms (error rate, latency, a business metric such as failed checkouts). If any alarm enters the `ALARM` state during a canary or linear shift, CodeDeploy stops and rolls back. This turns production monitoring into a release gate.

### API Gateway canary releases

A REST API stage can have a **canary**: a percentage of the stage's traffic goes to a new deployment, while the rest stays on the current one. The canary has its own logs and metrics, and can override stage variables, so it can call a different Lambda alias. After checking the canary's metrics, you **promote** it (it becomes the stage's deployment) or delete it.

### AI-assisted test generation

The DVA-C03 testing task adds AWS AI tools for generating tests and automating repetitive test work. Kiro can turn prompts or reviewed specifications into working code and tests. A developer can ask it to draft unit tests from the handler or acceptance criteria, then review and run those tests. A developer can ask an approved coding assistant to draft unit tests from a handler, acceptance criteria, or a defect report. Review the proposed cases against the actual contract. Check both expected behavior and failure behavior, including invalid input, retries, duplicate events, and boundary values. Run the tests in the same build that produces the artifact, publish test results, and check coverage against the intended branches. Generated tests can repeat the implementation's assumptions, so a green result alone does not prove that the assertions are useful.

Use automation to reduce manual repetition: execute unit and regression suites after each code change, deploy to a test environment, run integration checks with representative events, and retain reports with the build identifier. Keep a person responsible for approving the test scope and release decision. Never let an assistant's generated code or approval text bypass the pipeline's existing permissions and review controls.

## Fail pipelines early on unit, integration, and smoke checks

**Unit tests with a report** in the build stage:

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

**Integration tests** in a second CodeBuild project after the dev deploy:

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

A test posts an order with the new field, reads it back and checks the stored attribute name. Friday's bug fails here, in dev.

**Pre-traffic hook in production**, declared in the SAM template:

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

The hook function invokes the new version and reports back:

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

SAM sets the new version ARN for the hook through the template (a common pattern is an environment variable that references `CreateOrderFunction.Version`). The hook role needs `lambda:InvokeFunction` on the function and `codedeploy:PutLifecycleEventHookExecutionStatus`.

:::predict Which CodeDeploy hook runs validation against a newly deployed Lambda version before shifting any live traffic?
The BeforeAllowTraffic hook runs pre-traffic checks and stops the deployment if validation fails.
:::

:::warning Avoid ignoring non-zero exit codes in buildspec test commands
- **Hook functions that never report a status.** The deployment waits until the hook times out and then fails. Always call `PutLifecycleEventHookExecutionStatus`, also in error paths.
- **Integration tests against production data.** Use a test stage with its own resources, or dry-run requests with test markers.
- **Test reports configured but files in the wrong folder.** The `base-directory` and `files` patterns must match the paths your test runner writes.
- **No alarms on the deployment.** A canary without alarms only delays a bad release. Attach error and latency alarms.
- **Tests that depend on each other's data.** Parallel runs then fail randomly. Create and delete each test's own records.
- **Skipping tests to save time.** Speed up with parallel CodeBuild batches instead.
:::

:::exam-lens Connect CodeBuild test reports and CodeDeploy lifecycle hooks
- Place unit, integration and smoke tests at the right pipeline stage.
- Configure CodeBuild buildspec phases and the `reports` section for test results and coverage.
- Use CodeDeploy `BeforeAllowTraffic` and `AfterAllowTraffic` hooks for Lambda, and know the hook must report its status.
- Attach CloudWatch alarms so a deployment rolls back automatically.
- Use API Gateway canary releases to test a new deployment with a share of stage traffic.

Key takeaways:

- Automate tests at each stage: unit in build, integration after deploy, smoke tests before production traffic.
- CodeBuild runs tests from the buildspec and publishes JUnit and coverage reports.
- CodeDeploy Lambda hooks validate a new version before and after traffic, and report `Succeeded` or `Failed`.
- Alarms during traffic shifting are an automated production test with rollback.
- API Gateway canaries send part of a stage's traffic to a new deployment before promotion.
:::
