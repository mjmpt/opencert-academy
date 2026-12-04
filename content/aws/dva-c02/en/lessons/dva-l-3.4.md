---
id: dva-l-3.4
exam: dva-c02
exam_version: "exam guide version 2.1 (2024-12-12)"
objective_ids: [dva-3.4]
lang: en
title: "CI/CD with AWS CodePipeline, CodeBuild and CodeDeploy"
summary: "Build a release pipeline: CodePipeline stages and actions, source triggers, CodeBuild projects, manual approvals, CloudFormation and CodeDeploy deploy actions, artifacts and cross-account deployment."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
    title: "What is AWS CodePipeline?"
    checked: 2026-11-24
    expect: ["pipeline", "stage"]
  - url: https://docs.aws.amazon.com/codepipeline/latest/userguide/approvals.html
    title: "Add a manual approval action to a stage (CodePipeline)"
    checked: 2026-11-24
    expect: ["manual approval"]
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/build-spec-ref.html
    title: "Build specification reference for CodeBuild"
    checked: 2026-11-24
    expect: ["buildspec", "phases"]
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
    title: "Working with deployments in CodeDeploy"
    checked: 2026-11-24
    expect: ["in-place", "blue/green"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-11-24
    expect: ["change set"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A team of six merges about ten pull requests a day into the order service repository. Releases happen once a week, on Thursday evening, because one person runs a script from their laptop and nobody else knows the steps. The CTO wants every merge to `main` to reach a test environment automatically, and production releases to need one click from the product owner, with a record of who approved what. This lesson covers how AWS CodePipeline, CodeBuild and CodeDeploy fit together to do that.

## What you need to know

### CodePipeline concepts

AWS CodePipeline models a release as a **pipeline** made of **stages** (Source, Build, Test, Deploy-Dev, Approve, Deploy-Prod). Each stage has one or more **actions** that run in sequence or in parallel. Action categories are **source**, **build**, **test**, **deploy**, **approval** and **invoke** (for example a Lambda function or Step Functions state machine). Actions pass **artifacts** to each other through an S3 artifact bucket, encrypted with a KMS key. A **pipeline execution** is one run, triggered by a source change, a schedule, a manual start or an EventBridge rule. Stages can only hold one execution at a time, so newer changes wait or supersede older ones depending on the execution mode (superseded, queued or parallel).

### Source actions and triggers

Source providers include Git repositories on GitHub, GitLab and Bitbucket through **AWS CodeConnections** (formerly AWS CodeStar Connections), Amazon S3 objects and Amazon ECR images. Pipeline triggers can filter on branches, tags and file paths, so a change in `docs/` does not start a release.

### CodeBuild projects

A CodeBuild project defines the build environment (a managed image or a custom image from ECR, compute size, VPC access when the build must reach private resources), the service role, environment variables and where the `buildspec.yml` lives. Builds are billed by the minute. Use **local caching** or S3 caching to speed up dependency downloads.

### Deploy actions

- **CloudFormation**: create or update a stack, or create a **change set** and then execute it in a later action. Change sets show what will be added, modified or replaced before it happens, which suits a reviewed production deployment. Template parameters can come from a configuration file per environment.
- **CodeDeploy**: deploys to EC2 and on-premises instances, Lambda aliases and ECS services with deployment configurations (all at once, canary, linear, blue/green).
- **ECS** standard deploy action, **Elastic Beanstalk**, **S3** (static sites) and others.

For serverless apps the common pattern is: CodeBuild runs `sam build` and `sam package`, then CloudFormation deploy actions create and execute a change set; SAM's `DeploymentPreference` makes CloudFormation hand the Lambda traffic shift to CodeDeploy.

### CodeDeploy deployment types

| Platform | Types | Notes |
|---|---|---|
| EC2 / on-premises | In-place or blue/green | CodeDeploy agent on instances, `appspec.yml` with hooks such as `BeforeInstall`, `AfterInstall`, `ApplicationStart`, `ValidateService` |
| AWS Lambda | Traffic shifting on an alias: canary, linear, all at once | Hooks `BeforeAllowTraffic`, `AfterAllowTraffic` |
| Amazon ECS | Blue/green with two target groups behind a load balancer | Optional test listener, hooks such as `AfterAllowTestTraffic` |

### Manual approvals

An **approval action** pauses the pipeline until an authorized person approves or rejects it in the console or CLI. It can send an SNS notification with a review URL (for example the change set or a test report) and comments. The IAM permission `codepipeline:PutApprovalResult` controls who can approve. Approvals time out after seven days if nobody acts. Every approval or rejection is recorded with the user and comment, which answers the audit question.

### Cross-account and multi-Region pipelines

Many companies keep tools, dev and prod in separate AWS accounts. A pipeline in the tools account deploys to other accounts by assuming a **cross-account role** in each target account. The artifact bucket's KMS key must be a **customer managed key** whose key policy lets those roles decrypt, because the AWS managed S3 key cannot be shared across accounts. Actions can also run in other Regions, with an artifact store per Region.

## How it works in practice

The team's pipeline:

```
Source (GitHub main via CodeConnections)
  -> Build (CodeBuild: unit tests, sam build, sam package)
  -> Deploy-Dev (CloudFormation: create + execute change set, stack orders-dev)
  -> Test (CodeBuild: integration tests against orders-dev)
  -> Approve (manual approval, SNS to product owner, link to the change set)
  -> Deploy-Prod (CloudFormation: create change set, execute; CodeDeploy shifts Lambda traffic)
```

Part of the build buildspec that hands artifacts to the deploy actions:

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

`config/prod.json` holds the stack parameters for production, in the CloudFormation action's template configuration format:

```json
{ "Parameters": { "Stage": "prod" }, "Tags": { "app": "orders" } }
```

The production stage's two CloudFormation actions use the modes `CHANGE_SET_REPLACE` and then `CHANGE_SET_EXECUTE`. Between them, the approval action lets the product owner read the change set. When it executes, the `DeploymentPreference` in the template starts a CodeDeploy canary on the `live` alias.

To inspect a run from the CLI:

```bash
aws codepipeline get-pipeline-state --name orders-pipeline \
  --query "stageStates[].{stage:stageName,status:latestExecution.status}"
aws codepipeline put-approval-result --pipeline-name orders-pipeline \
  --stage-name Approve --action-name ProductOwner \
  --result summary="Release 2026-11-24 approved",status=Approved \
  --token <token-from-get-pipeline-state>
```

## Common pitfalls

- **Rebuilding in each stage.** Build once and pass the artifact. A rebuild in production may not match what was tested.
- **Cross-account deploys failing with access denied on artifacts.** The artifact key must be customer managed and its key policy must allow the target account roles; the bucket policy too.
- **No approval record.** Use a manual approval action with limited approvers instead of a chat message.
- **Running CloudFormation directly in production without a change set.** A replaced resource (for example a renamed DynamoDB table) can delete data. Review change sets for production.
- **CodeBuild cannot reach a private database.** Configure the project to run in the VPC with subnets and security groups.
- **Long-lived access keys for the pipeline.** Use service roles and connections, never IAM user keys in build variables.

## Exam focus

- Design a pipeline with source, build, test, approval and deploy stages using CodePipeline, CodeBuild and CodeDeploy.
- Choose CloudFormation change sets for reviewed production changes.
- Know CodeDeploy deployment types per platform and their AppSpec hooks.
- Use manual approval actions with SNS notifications and IAM control.
- Know what cross-account deployment needs: assumed roles and a customer managed KMS key for artifacts.

## Summary

- CodePipeline orchestrates stages and actions, passing artifacts through an encrypted S3 bucket.
- CodeBuild runs builds and tests from a buildspec; CodeDeploy deploys to EC2, Lambda and ECS.
- CloudFormation actions create and execute change sets; SAM hands Lambda traffic shifting to CodeDeploy.
- Manual approvals give a recorded, permission-controlled production gate.
- Cross-account pipelines assume roles in target accounts and use a customer managed key for artifacts.
