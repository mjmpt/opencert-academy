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

Rolling replaces instances of the service in batches, keeping the service at capacity while it updates. It needs no double capacity and no traffic split, because instances themselves come and go behind the same name. Recovery means rolling the batch back or reversing the update.

In-place updates the running instances directly. It is the shortest path and needs no extra capacity, and it is the pattern that produced the 22 minute outage. Its use should be limited to environments that cannot hold a second copy, such as a single host that is rebuilt from a template anyway.

| Strategy | Extra capacity during release | Traffic control | Fast rollback | Best fit |
|---|---|---|---|---|
| Blue-green | Double for the duration | One switch between environments | Yes, a switch back | Releases that must have one-step recovery |
| Canary | One small copy plus its share | Percentage split by version | Stop and drop the small copy | Changes whose risk shows only under real traffic |
| Rolling | A batch over capacity | None, same entry point | Reverse the batch | Steady services updated on a schedule |
| In-place | None | None | Redeploy or restore | Single hosts and lab systems |

## How each pattern shifts traffic

The mechanics differ by platform, and the platform pages show three implementations. On Azure App Service, a deployment slot is a live app with its own host name; you deploy to a staging slot, validate it, and swap the slot into production with no dropped requests. The documentation is explicit that the production slot must always be the target of the swap, so the operation prepares and warms the new version before production ever points at it. After the swap, the old version sits in the staging slot ready to swap back.

In Kubernetes, a deployment manages pods behind a service, and a rolling update replaces old pods with new ones at a controlled rate. Two settings govern the rate: maxUnavailable, how many pods may be down during the update, and maxSurge, how many pods may be created above the desired count. The documentation gives both a default of 25 percent and shows examples where a 30 percent maxUnavailable keeps at least 70 percent of pods available while the update runs.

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

The franchise council asked for a written release plan. The plan's key line is the rollback trigger: the metric that must stay within bounds, and the action taken when it does not. A release plan without a rollback trigger is a hope. The council also asked who stops the release. Name one role with authority to halt a rollout and one signal, such as an error rate above baseline for five minutes, that triggers the stop without discussion.

## A worked rollout with the arithmetic shown

For the checkout service the team runs 12 replicas. With maxUnavailable 1 and maxSurge 2, the controller keeps at least 11 pods available and creates no more than 14 pods in total while the update runs:

```text
availability floor = replicas minus maxUnavailable = 12-1 = 11
capacity ceiling   = replicas plus maxSurge       = 12+2 = 14
batches            = 12 old pods replaced at 2 new pods per wave
                     12 / 2 = 6 waves, each wave: add 2, wait ready, retire 2 old
```

The team pairs this with a canary rule at the entry point: the first 5 percent of sessions go to the new version in a separate staging slot for one hour before the rolling update starts. The two patterns are not rivals; small shares of live traffic early and batched replacement after is a common combination for a service that cannot afford a second full environment.

## Data changes are the part the patterns do not fix

Every strategy above swaps code and configuration. None of them rolls back a database column. If the release adds a column, keep the write path compatible: write both shapes for one release, read the new shape, and drop the old shape in a later release. If a release rewrites a stored procedure, the rollback plan must name the database change separately from the application switch. Blue-green makes this decision unavoidable, because at the moment of the traffic switch both environments talk to the same data tier and the schema must accept both versions.

:::exam-lens Choosing a strategy from the constraints

Objective 2.2 asks you to implement a deployment strategy for a scenario. The decision rule: start from the rollback requirement and the capacity budget. One-step recovery with spare capacity points to blue-green. Live traffic as the test, with a small blast radius, points to canary. No spare capacity but a stateless service points to rolling. In-place offers neither spare capacity nor a safe rollback path, which is why it is the pattern to avoid for customer-facing systems. The common wrong turn is treating in-place as the default because it is what the tooling did first, rather than a choice with the slowest recovery of the four.

:::
