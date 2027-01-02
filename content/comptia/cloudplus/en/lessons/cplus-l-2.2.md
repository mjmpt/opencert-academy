---
id: cplus-l-2.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.2]
lang: en
title: "Blue-green, canary, rolling and in-place releases in a change window"
summary: "Compares four release strategies by the risk each one removes, shows how traffic is shifted in each, and ties rollback speed to the choice of pattern."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-deployment-options/bluegreen-deployments.html
    title: "Blue/green deployments (AWS)"
    checked: 2027-01-02
    expect:
      - "blue/green deployments can mitigate common risks associated with deploying software, such as downtime and rollback capability."
      - "the blue/green deployment technique enables you to release applications by shifting traffic between two identical environments that are running different versions of the application."
  - url: https://learn.microsoft.com/en-us/azure/app-service/deploy-staging-slots
    title: "Set up staging environments in Azure App Service (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "to swap a staging slot with the production slot, make sure that the production slot is always the target slot."
      - "when auto swap is enabled from a slot into production, every time you push your code changes to that slot, app service automatically swaps the app into production after it's warmed up in the source slot."
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2027-01-02
    expect:
      - "a deployment provides declarative updates for pods and replicasets ."
      - "you can define deployments to create new replicasets, or to remove existing deployments and adopt all their resources with new deployments."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief A release that broke Friday dinner orders

Marrow Lane Restaurants runs the ordering site for 260 franchised locations. Last month the platform team released a new checkout service by updating the production servers in place during Friday service. A missing configuration key took the checkout offline for 22 minutes at the start of the dinner rush, and two hundred orders were lost. The franchise council has demanded a written release plan for every future change. The platform lead now has four candidate strategies for the next release, blue-green, canary, rolling and in-place, and must explain to non-engineers what each one would have prevented last month.

:::

## Four strategies and the risk each removes

The four patterns differ in how many copies of the service exist during a release and how much traffic the new version can receive before it is trusted.

Blue-green keeps two identical environments, one live and one idle. You deploy the new version to the idle side, test it, and shift traffic between two identical environments in one step. The old environment stays untouched, so recovery is a traffic switch, not a redeploy. The pattern needs double the capacity during the release, which is its price.

Canary sends the new version to a small share of real users first, watches error rates and latency, and widens the share in steps. It catches problems that only real traffic finds, such as a cache pattern that misbehaves at scale. It needs monitoring that can tell the two versions apart, and a controlled way to widen or stop the split.

Rolling replaces instances of the service in batches. A controller can keep enough healthy instances available while it replaces the old ones, but the result depends on readiness checks, capacity limits, and the rollout settings. A rolling strategy does not mean zero downtime by itself. It usually avoids a full duplicate environment, although a surge setting can temporarily add instances. Recovery means stopping the rollout and restoring a known revision or applying a tested reverse change.

In-place updates the running instances directly. It can use the fewest extra resources, but a failure can affect the instances being changed and recovery can require a redeploy or restore. It is a reasonable fit for a single host that is rebuilt from a template, or a low-impact service with an approved maintenance window and a tested recovery path. Do not select it for a customer-facing service solely because the tool offers it as the first button.

| Strategy | Extra capacity during release | Traffic control | Fast rollback | Best fit |
|---|---|---|---|---|
| Blue-green | Double for the duration | One switch between environments | Yes, a switch back | Releases that must have one-step recovery |
| Canary | One small copy plus its share | Percentage split by version | Stop and drop the small copy | Changes whose risk shows only under real traffic |
| Rolling | Usually limited, configured surge may add instances | Usually one service endpoint, routing depends on platform | Stop and restore a known revision or reverse change | Services that can tolerate batches and have health checks |
| In-place | None or minimal | None, instances are updated directly | Redeploy or restore if prepared | Single hosts, internal services, approved maintenance windows |

## How each pattern shifts traffic

The mechanics differ by platform, and the platform pages show three implementations. On Azure App Service, a deployment slot is a live app with its own host name. You can deploy to a staging slot, validate it, and swap the slot with the production slot. A swap prepares the source slot before the routing change, but do not describe the operation as an unconditional guarantee that no request is dropped. The documentation says production should be the target of the swap. Afterward, the old version occupies the staging slot, which can support a swap back if the application and its data changes remain compatible.

In Kubernetes, a Deployment manages Pods and a rolling update replaces old Pods with new ones at a controlled rate. Two settings govern the rollout: `maxUnavailable`, the allowed unavailable replicas relative to the desired count, and `maxSurge`, the allowed extra replicas above that count. These values can be integers or percentages. The Kubernetes documentation specifies defaults of 25 percent for both in a RollingUpdate strategy. A 30 percent `maxUnavailable` setting therefore permits up to roughly that fraction to be unavailable, with integer rounding applied by the controller. Check the actual manifest and platform version rather than treating an example as a service guarantee.

```yaml
kind: Deployment
apiVersion: apps/v1
metadata:
  name: checkout
spec:
  replicas: 12
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 2
  template:
    metadata:
      labels: { app: checkout }
    spec:
      containers:
      - name: checkout
        image: registry.marrowlane.internal/checkout:2027.02
```

## Rollback speed is the real deliverable

Last month's outage took 40 minutes to repair because recovery meant rebuilding the previous state by hand. Compare the rollback paths the strategies offer. Blue-green rolls back by pointing traffic at the old environment, which is minutes of work because the old version never stopped running. App Service makes this concrete: if the swapped-in version misbehaves, you swap the same two slots again to get the last known good site back. Kubernetes keeps revision history and can roll a deployment back to an earlier revision with one command. Canary rolls back by closing the small traffic split. In-place rollback means redeploying an older build, which is only fast if the older build was kept and tested. Where no second copy can exist, in-place is the only option left, and even then it earns its place only for a small change to an internal service inside an agreed maintenance window.

The franchise council asked for a written release plan. Its key line is the rollback trigger: the metric that must stay within bounds, and the action taken when it does not. The plan should name the role authorized to stop the rollout and the signal that triggers a pause. For example, the team might choose an error rate above its agreed baseline for five minutes. Set the threshold from the service's own operating data.

## A worked rollout with the arithmetic shown

For the checkout service the team runs 12 desired replicas. With `maxUnavailable: 1` and `maxSurge: 2`, the rollout settings permit at least 11 available replicas and up to 2 new replicas above the desired count. The nominal rollout target is therefore 14 active replicas. This is not a hard bound on every Pod object or on instantaneous resource use: terminating Pods can remain until their grace period ends while replacements start. Capacity planning must account for that overlap, readiness behavior, and application resource requests.

```text
availability floor = desired replicas - maxUnavailable = 12 - 1 = 11
nominal active target = desired replicas + maxSurge = 12 + 2 = 14
illustrative replacement waves = 12 old replicas / 2 new replicas per wave = 6
```

The six waves are a planning illustration, not a controller guarantee. The controller advances based on readiness and termination, and real rollout timing can vary. The team pairs the rollout with a canary stage at the entry point: first route 5 percent of live sessions to the new version, observe errors and latency for one hour, then proceed with the rolling update only if the release criteria pass. A staging slot is an isolated validation destination, not itself proof of a canary receiving real user traffic. Combining patterns is possible when routing and platform behavior support it, but the plan must say which stage receives live traffic and what stops progression.


## Try the rollout decision

Use this simulated branch exercise to separate rollout safety from the arithmetic of surge capacity. The first decision asks whether the service is ready to receive real traffic. The second asks whether the rollout may proceed when the configured capacity is not the whole resource picture. A blue-green environment can make the first validation step safer, but it does not remove shared database compatibility or health-check requirements. The labels below describe this exercise only. They are not vendor controls.

```oca-lab
{
  "id": "cloudplus-22-rollout-guard-v1",
  "type": "branch",
  "title": "Gate a checkout rollout",
  "start": "validation",
  "nodes": {
    "validation": {
      "prompt": "The new checkout build passes staging tests. Its health signal is still above the agreed error threshold. What should the release lead do?",
      "choices": [
        {
          "label": "Send the remaining traffic to the new version because staging passed.",
          "verdict": "avoid",
          "outcome": "The release expands while its stated health condition is failing.",
          "explain": "A successful staging check is not evidence that the live error threshold has recovered."
        },
        {
          "label": "Keep production traffic on the known version, investigate, and rerun the release checks before widening traffic.",
          "verdict": "best",
          "outcome": "The current customer path stays on the known version while the failed signal is investigated.",
          "explain": "A staging pass does not override an unhealthy release signal. Canary traffic should not widen while its stop condition is true.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "The Deployment requests 12 replicas, maxUnavailable is 1, and maxSurge is 2. During a wave, old Pods are terminating after their grace period while replacements start. What should the capacity plan assume?",
      "choices": [
        {
          "label": "Use 14 as the nominal active target, then budget for terminating Pod overlap and actual resource requests.",
          "verdict": "best",
          "outcome": "The plan distinguishes rollout settings from peak resource use.",
          "explain": "The 12 plus 2 arithmetic is useful, but the team must also account for termination grace periods, readiness, and requested resources."
        },
        {
          "label": "Treat 14 as the absolute resource ceiling because maxSurge is 2.",
          "verdict": "avoid",
          "outcome": "The plan can undercount temporary resource use during termination overlap.",
          "explain": "maxSurge constrains additional replicas relative to the desired count, but terminating Pods can remain while new Pods start."
        }
      ]
    }
  },
  "trademark": "Simulated rollout decision exercise based on Kubernetes Deployment documentation. Kubernetes is a registered trademark of The Linux Foundation. Azure and Azure App Service are trademarks of Microsoft Corporation. OpenCert Academy is not affiliated with these organizations."
}
```

The first choice protects the stated stop condition, not a generic preference for slow releases. If the threshold clears and the release criteria pass, the plan can advance through its declared stages. The second decision tests a separate constraint: a desired replica count and a surge setting describe controller behavior, but they do not prove that the underlying cluster has enough CPU or memory for the rollout. For a stateful service, include data compatibility and recovery checks before switching traffic. Keep those conditions visible in the change record rather than hiding them in an operator's memory.

## Data changes are the part the patterns do not fix


Every strategy above swaps code and configuration. None of them rolls back a database column. If the release adds a column, keep the write path compatible: write both shapes for one release, read the new shape, and drop the old shape in a later release. If a release rewrites a stored procedure, the rollback plan must name the database change separately from the application switch. Blue-green makes this decision unavoidable, because at the moment of the traffic switch both environments talk to the same data tier and the schema must accept both versions.

:::exam-lens Choosing a strategy from the constraints

Objective 2.2 asks you to implement a deployment strategy for a scenario. The decision rule: start from the rollback requirement and the capacity budget. One-step recovery with spare capacity points to blue-green. Live traffic as the test, with a small blast radius, points to canary. No spare capacity but a stateless service points to rolling. In-place offers neither spare capacity nor a safe rollback path, which is why it is the pattern to avoid for customer-facing systems. The common wrong turn is treating in-place as the default because it is what the tooling did first, rather than a choice with the slowest recovery of the four.

:::
