---
id: awsdop-l-010
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-4
lang: en
title: Promote Lambda versions through a guarded canary
summary: Use a weighted alias, CodeDeploy traffic shifting, CloudWatch alarms, and automatic rollback to limit release risk.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/us_en/lambda/latest/dg/configuring-alias-routing.html
  title: Implement Lambda canary deployments using a weighted alias
  checked: '2026-12-13'
  expect:
  - You can use a weighted alias to split traffic between two different versions
  - Both versions must be published
  - The weighted alias routing configuration is the underlying capability
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-configurations.html
  title: Working with deployment configurations in CodeDeploy
  checked: '2026-12-13'
  expect:
  - CodeDeployDefault.LambdaCanary10Percent5Minutes
  - Shifts 10 percent of traffic in the first increment
  - The remaining 90 percent is deployed five minutes later
- url: https://docs.aws.amazon.com/codedeploy/latest/userguide/deployment-groups-configure-advanced-options.html
  title: Configure advanced options for a deployment group
  checked: '2026-12-13'
  expect:
  - You can create an alarm for errors in a Lambda function
  - Roll back when alarm thresholds are met
  - CodeDeploy will redeploy the last known good revision
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A meal delivery company runs a Lambda function that calculates delivery fees. A new release changes how the function handles remote suburbs and adds a lookup to a pricing table. Unit tests pass, and a staging test succeeds, but production traffic includes unusual address formats and bursts at dinner time. The release manager wants to expose only a small share of production requests to the new code, watch an error signal during the change window, and return traffic to the stable version automatically if the signal crosses its threshold.

The function already has published version 42 behind the `live` alias. The release pipeline will publish version 43, then ask CodeDeploy to shift traffic in a canary. The operational goal is to preserve one stable invocation path for callers, measure the candidate under real load, and make the rollback decision independent of a person watching a dashboard. The team must also know what alarm state means and what CodeDeploy does after it detects that state.
:::

## What you need to know

### Published versions and aliases

An unqualified Lambda function name can refer to `$LATEST`, whose code and configuration can change. A published version is an immutable snapshot. An alias is a named pointer that clients can invoke, such as `live`. Pointing API Gateway, an event source, or another caller at an alias lets the deployment change routing without changing every integration. The alias is the stable contract for production callers; the numbered versions identify the code snapshots being compared.

A weighted alias can route invocations between at most two published versions of the same function. The versions must use the same execution role and the same dead-letter queue configuration, or both have no dead-letter queue. An alias cannot route to `$LATEST`. Those constraints matter during release preparation: configuration drift between candidate and stable versions can prevent routing, and testing mutable `$LATEST` does not exercise the exact published artifact that production will receive.

The weight describes a probabilistic distribution, not an exact request counter. At low invocation volume, a configured ten percent may produce a noticeably different observed share over a short interval. A small canary can therefore limit exposure while still giving weak statistical evidence. For an important metric, observe enough requests and a suitable time window before interpreting a quiet graph as success. Lambda logs include the invoked version in each `START` record; alias metrics can also be separated by the `ExecutedVersion` dimension. These details help distinguish a candidate failure from a baseline failure.

### CodeDeploy controls the traffic shift

For Lambda deployments, CodeDeploy changes the weighted alias as the deployment progresses. A canary has two traffic increments: the initial share goes to the candidate, then the remaining traffic shifts after the configured interval. Linear deployment uses repeated equal increments. All-at-once sends all traffic to the updated version immediately. Choose the pattern based on how quickly the team needs a signal and how much exposure it can tolerate. A canary gives an explicit observation interval; it does not guarantee that the sample contains every input shape.

The predefined `CodeDeployDefault.LambdaCanary10Percent5Minutes` configuration sends ten percent first and the remaining ninety percent five minutes later. Other predefined options use different initial percentages or intervals. A deployment group binds the Lambda application and deployment configuration to operational settings such as alarms and rollback behavior. In an AWS SAM deployment, `AutoPublishAlias` creates and updates a named alias as function code changes, and `DeploymentPreference` selects the CodeDeploy traffic-shifting strategy. A deployment can also be configured through other supported deployment tooling, but the alias and deployment group still need to refer to the intended function and alias.

### Alarms turn observations into a deployment decision

CodeDeploy can monitor CloudWatch alarms associated with a deployment group. For Lambda deployments, the alarm can watch function errors. The alarm itself must be created in CloudWatch before it is attached to the deployment group. Configure a meaningful metric, threshold, evaluation window, and missing-data behavior for the service, then use the exact alarm name when associating it. The threshold should reflect unacceptable impact, not merely any error in a service that already has known background failures.

When a monitored alarm becomes active, CodeDeploy can stop the deployment. Enable the rollback condition for alarm thresholds so the last known good revision is redeployed as a new deployment. A stopped deployment and a rollback are related but distinct actions: monitoring can stop traffic progression, while the rollback setting requests a deployment of the last known good revision. Enabling one does not mean the other is configured. Also decide how the deployment should behave if it cannot retrieve alarm state. Continuing despite an unavailable alarm can let a deployment proceed without its intended safety signal, so that choice should follow an explicit reliability policy.

| Release control | What it changes | Best fit | Limitation to remember |
|---|---|---|---|
| Weighted alias | Splits invocations between two published versions | Gradual exposure behind a stable function alias | Observed share varies, especially at low volume |
| Canary | Moves traffic in an initial increment, then a later increment | A deliberate bake period before full promotion | A short interval can miss delayed or rare failures |
| Linear | Moves traffic in repeated equal increments | Several checkpoints as exposure grows | Requires a useful alarm and enough signal at each step |
| All-at-once | Moves all traffic in one change | Low-risk or tightly controlled changes where immediate cutover is acceptable | Offers no partial production observation |
| Alarm rollback | Stops progression and deploys a known good revision when configured conditions are met | Automated response to measurable regressions | It depends on alarm quality, permissions, and correct rollback settings |

## How it works in practice

The delivery-fee function's alias `live` currently points to version 42. A pipeline deploys version 43 using the Lambda canary configuration above. The team has already created a CloudWatch alarm named `delivery-fee-candidate-errors` and attached it to the CodeDeploy deployment group. The alarm evaluates the function error metric and transitions to `ALARM` when its configured threshold is breached. The group has rollback enabled for alarm thresholds.

The first stage of the change proceeds like this:

1. The build publishes candidate code and configuration as version 43. The deployment uses the `live` alias and the intended CodeDeploy deployment group. Callers continue invoking `live`; they do not need a new function name.
2. CodeDeploy updates the alias routing so a ten percent share goes to version 43 and the remaining share stays on version 42. This is the canary interval. The team verifies that version 43 is receiving requests by checking version-aware metrics or the `START` log entries.
3. During the interval, operators watch the alarm state and useful application signals, including validation failures and latency where those signals are separately instrumented. The alarm is the automated gate. A dashboard is useful context, but a person clicking a rollback button is not the safety mechanism.
4. If the alarm enters `ALARM`, CodeDeploy stops the deployment. Because alarm rollback is enabled, CodeDeploy starts a new deployment that restores the last known good revision and shifts alias routing back. The team records both deployment IDs and checks that the alarm returns to a healthy state after rollback.
5. If the alarm remains clear through the interval, CodeDeploy shifts the remaining traffic to version 43. The team then verifies the completed deployment and continues monitoring after full promotion. Completion means the shift finished, not that every possible input has been tested.

For a manual weighted-alias experiment outside a managed deployment, AWS CLI can set a candidate weight. This illustrates the routing configuration, but changing the alias manually does not itself configure CodeDeploy alarm monitoring or rollback. For production automation, use the deployment group and deployment preference that own the shift rather than racing a separate script against CodeDeploy.

```bash
aws lambda update-alias \
  --function-name delivery-fee \
  --name live \
  --routing-config 'AdditionalVersionWeights={"43"=0.10}'
```

If the alias primary version is 42, this routes the additional ten percent to 43 and leaves the residual share on 42. During a CodeDeploy deployment, prefer letting CodeDeploy manage this state. To inspect what the alias is configured to do, query it and confirm the primary version and routing weights:

```bash
aws lambda get-alias \
  --function-name delivery-fee \
  --name live
```

The team should agree in advance on what constitutes enough canary evidence. A five-minute interval may be suitable for a high-volume synchronous API with fast error metrics, but it may be too short for a low-volume function or a workload with delayed asynchronous processing. The deployment configuration controls when traffic shifts; the alarm's metric period and evaluation logic control when the signal can fire. Align those clocks so the system can detect the failure before the next shift. If the alarm needs several periods to evaluate, a five-minute canary may complete before the alarm becomes meaningful.

Rollback is a new deployment, so inspect its status and alias routing after the alarm fires. Confirm that the prior version is receiving traffic, that the candidate is no longer receiving the intended production share, and that retries or queued events are not creating a second symptom. Preserve logs, alarm history, and both deployment records for diagnosis. Once the defect is fixed, publish a corrected version and run a new guarded deployment rather than editing the old published version, which cannot be changed.

:::predict Evidence: During a Lambda canary, the configured alarm enters ALARM before the five-minute interval ends. The deployment group has alarm monitoring and threshold rollback enabled. What should the operator verify next?
Verify that CodeDeploy stopped progression and started rollback, then inspect the rollback deployment and alias routing to confirm version 42 is serving the intended traffic.
:::

:::warning Common pitfalls
- **Routing an alias to `$LATEST`.** Publish both versions first. Weighted routing requires published versions and cannot use `$LATEST`.
- **Expecting an exact ten percent sample.** The distribution is probabilistic. Use enough traffic and time to interpret the candidate signal.
- **Adding an alarm but omitting rollback.** Verify that the deployment group has both alarm monitoring and the alarm-threshold rollback condition enabled.
- **Using an alarm that does not represent candidate health.** Choose a metric and threshold tied to unacceptable service impact, and verify its dimensions and evaluation window.
- **Allowing a second process to update the alias during CodeDeploy.** Let one deployment controller own traffic weights to avoid conflicting updates.
- **Treating a stopped deployment as proof of restored service.** Check the rollback deployment and confirm that the alias now routes traffic to the known good version.
:::

:::exam-lens Exam focus
- Choose weighted alias routing when a Lambda release needs partial production exposure between published versions.
- Distinguish canary, linear, and all-at-once traffic patterns by their progression and observation points.
- Connect CloudWatch alarm state to CodeDeploy stopping and the separately configured automatic rollback behavior.
- Recognize the alias prerequisites, including two published versions and compatible execution role and dead-letter queue configuration.
- Account for probabilistic routing and the need for adequate traffic and observation time when evaluating a canary.
:::

## Summary

- A stable alias lets callers continue using one function target while version routing changes.
- Weighted aliases distribute traffic between at most two compatible published versions, not `$LATEST`.
- CodeDeploy can shift Lambda traffic with canary, linear, or all-at-once deployment configurations.
- CloudWatch alarms provide a measurable deployment signal, and automatic rollback must be enabled for alarm thresholds.
- A rollback is a new deployment; verify its status and resulting alias routing before closing the incident.
- Match the canary interval and alarm evaluation window to real traffic volume and detection needs.
