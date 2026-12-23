---
id: dva3-l-3.3b
exam: dva-c03
exam_version: "DVA-C03, in use beginning 2026-12-01"
objective_ids: [dva3-3.3]
lang: en
title: "Deployment strategies: canary, linear, blue/green, rolling and immutable"
summary: "Choose and configure a deployment strategy for Lambda, ECS, EC2 and Elastic Beanstalk: CodeDeploy predefined configurations, SAM DeploymentPreference, Elastic Beanstalk deployment policies and rollback behavior."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
    title: "Working with deployment configurations in CodeDeploy"
    checked: 2026-12-13
    expect: ["canary", "linear"]
  - url: https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/automating-updates-to-serverless-apps.html
    title: "Deploying serverless applications gradually with AWS SAM"
    checked: 2026-12-13
    expect: ["deploymentpreference", "canary"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.rolling-version-deploy.html
    title: "Deploying applications to Elastic Beanstalk environments"
    checked: 2026-12-13
    expect: ["rolling"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/using-features.deploy-existing-version.html
    title: "Deploy an existing application version (Elastic Beanstalk)"
    checked: 2026-12-13
    expect: ["immutable", "rolling"]
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployments.html
    title: "Working with deployments in CodeDeploy"
    checked: 2026-12-13
    expect: ["in-place", "blue/green"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bad release hits 100 percent of users with no rollback buffer
Three teams share one release calendar. The serverless order team wants new Lambda code to reach a small share of users first. The catalog team runs a containerized service on Amazon ECS behind an Application Load Balancer and needs to switch back in seconds if a release fails. The legacy reporting app runs on Elastic Beanstalk with four instances, and the last all-at-once deployment caused a five-minute outage. The platform lead asks each team to pick a deployment strategy with a clear rollback. This lesson compares the strategies and how to configure each on AWS.
:::

## Compare canary, linear, blue/green, rolling, and immutable deploys

### The strategies in plain terms

- **All at once**: replace everything in one step. Fastest, but every user sees a failure, and there is downtime on instance-based platforms.
- **Rolling**: replace instances in batches. Capacity drops during the deployment unless you add extra instances.
- **Rolling with additional batch**: launch an extra batch first, so full capacity stays available.
- **Immutable**: launch a full new set of instances with the new version, check them, then swap them in and terminate the old ones. Slow, but a failure only touches new instances.
- **Blue/green**: run the new version (green) next to the old one (blue) and switch traffic, usually at the load balancer or DNS level. Rollback means switching back.
- **Canary**: send a small percentage of traffic to the new version for a set time, then the rest.
- **Linear**: shift traffic in equal steps at fixed intervals.

### CodeDeploy for AWS Lambda

Lambda deployments shift traffic between two versions behind an alias. Predefined configurations include:

- `CodeDeployDefault.LambdaCanary10Percent5Minutes` (also 10, 15 and 30 minute variants): 10 percent for the interval, then 100 percent.
- `CodeDeployDefault.LambdaLinear10PercentEvery1Minute` (also every 2, 3 and 10 minutes): 10 percent more each interval.
- `CodeDeployDefault.LambdaAllAtOnce`.

In AWS SAM, `DeploymentPreference` sets the type with short names such as `Canary10Percent5Minutes`, `Linear10PercentEvery1Minute` or `AllAtOnce`, plus `Alarms` and `Hooks`. SAM creates the CodeDeploy application, deployment group and role for you. If an alarm fires or a hook fails, CodeDeploy moves the alias back to the old version.

### CodeDeploy for Amazon ECS

ECS blue/green deployments create a **replacement task set** and register it with a second target group behind the load balancer. Traffic moves from the original target group to the replacement with canary, linear or all-at-once configurations (for example `CodeDeployDefault.ECSCanary10Percent5Minutes`, `ECSLinear10PercentEvery1Minutes`, `ECSAllAtOnce`). An optional **test listener** (for example port 8443) lets hooks test the new tasks before production traffic. After success, the original task set is terminated after a wait time you set, which keeps a fast rollback window.

### CodeDeploy for EC2 and on-premises

In-place deployments stop the app, install the new revision and restart it on each instance, with a minimum healthy hosts rule: `CodeDeployDefault.AllAtOnce`, `HalfAtATime`, or `OneAtATime` (the default when you do not choose one). Blue/green on EC2 provisions a replacement fleet (for example by copying an Auto Scaling group), installs the revision and reroutes the load balancer.

### Elastic Beanstalk deployment policies

| Policy | Downtime | Capacity during deploy | Rollback | Cost |
|---|---|---|---|---|
| All at once | Yes | None for a short time | Redeploy old version | No extra |
| Rolling | No | Reduced by one batch | Redeploy old version | No extra |
| Rolling with additional batch | No | Full | Redeploy old version | One extra batch |
| Immutable | No | Full plus a new set | Terminate new instances | Double for a short time |
| Traffic splitting | No | Full plus a new set | Move traffic back | Double for a short time |

For full blue/green on Elastic Beanstalk, you create a second environment and **swap environment URLs** (a DNS CNAME swap).

### Choosing a strategy

| Situation | Good choice |
|---|---|
| Serverless function, want early warning from real traffic | Lambda canary with alarms |
| Containers behind a load balancer, instant rollback | ECS blue/green |
| Elastic Beanstalk, no downtime, cannot reduce capacity | Rolling with additional batch or immutable |
| Release must not touch existing instances | Immutable |
| Dev environment, speed matters | All at once |

### Health signals and rollback windows

A deployment policy controls how software moves. Health signals decide whether it should keep moving. Before a release, confirm that the load balancer target group uses the correct health check path and that the application reports ready only after it can serve requests. A container that starts but cannot reach its database should not receive production traffic. For ECS blue/green, check both target groups and the test listener. For Elastic Beanstalk, verify the environment health after each batch. A green deployment status alone does not prove that customers can complete a transaction.

Set the bake or wait period long enough to observe representative traffic, but keep the prior version available during that interval. Alarms should measure user-visible failures and latency, not only whether a process is running. Confirm the rollback action in a nonproduction environment, including database compatibility and any external side effects. A rollback restores application code or traffic routing; it does not automatically undo data already written by the new version. Record the deployment identifier, alarm state and target version so the team can explain why traffic shifted or reverted.

## Pair traffic shifting with CloudWatch alarm rollback triggers

**Order team (Lambda)**, in the SAM template:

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

On each release, 10 percent of invocations of the `live` alias go to the new version for 10 minutes. With no alarm, the rest follows. You can watch the weights on the alias:

```bash
aws lambda get-alias --function-name orders --name live \
  --query "RoutingConfig.AdditionalVersionWeights"
# {"9": 0.1}
```

**Catalog team (ECS)**, AppSpec for a blue/green deployment:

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

The deployment group uses `CodeDeployDefault.ECSLinear10PercentEvery1Minutes` and keeps the original task set for 30 minutes after success, so rollback is a traffic switch.

**Reporting team (Elastic Beanstalk)** sets the policy in `.ebextensions` or the console:

```yaml
option_settings:
  aws:elasticbeanstalk:command:
    DeploymentPolicy: RollingWithAdditionalBatch
    BatchSizeType: Fixed
    BatchSize: 1
```

Four instances stay in service. One extra instance is launched first, then batches of one are replaced.

:::predict In a canary deployment of 10 percent for 5 minutes, what happens if a linked CloudWatch alarm enters ALARM state?
CodeDeploy stops the rollout and routes traffic back to the previous healthy version automatically.
:::

:::warning Avoid all-at-once shifts for high-impact customer endpoints
- **Canary without alarms.** Traffic shifts after the wait even if errors rise. Always attach alarms.
- **Confusing canary and linear.** Canary is two steps (small share, then all); linear is many equal steps.
- **Rolling deployments on a fleet already at capacity.** Users see slow responses. Use an additional batch or immutable.
- **Terminating the blue environment too soon.** You lose the fast rollback. Keep it for a wait period.
- **Database changes that only the new version understands.** Blue/green and canary run both versions at once. Make schema changes backward compatible first.
- **Assuming all at once is free of risk in dev for production-like tests.** It hides problems a gradual rollout would show; test the real strategy in a staging environment.
:::

:::exam-lens Pick the rollout strategy that balances risk, speed, and cost
- Match a requirement (no downtime, fast rollback, full capacity, lowest cost, small blast radius) to a strategy.
- Know CodeDeploy predefined configurations for Lambda, ECS and EC2, and the default `OneAtATime` for EC2.
- Configure SAM `DeploymentPreference` with type, alarms and hooks.
- Compare Elastic Beanstalk policies, including immutable, traffic splitting and URL swap for blue/green.
- Plan backward-compatible data changes when two versions run together.

Key takeaways:

- Strategies trade speed against risk: all at once, rolling, rolling with batch, immutable, blue/green, canary, linear.
- Lambda traffic shifting runs on aliases with CodeDeploy canary, linear or all-at-once configurations.
- ECS blue/green uses two target groups, an optional test listener and a wait before old tasks end.
- Elastic Beanstalk offers five deployment policies, plus environment URL swap for blue/green.
- Alarms and hooks turn any gradual strategy into an automatic rollback.
:::
