---
id: cnpe-l-015
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-2.3
lang: en
title: Gate a blue-green release on preview evidence
summary: Use separate active and preview Services to validate a new ReplicaSet before shifting production traffic.
origin: ai-draft
sources:
- url: https://argo-rollouts.readthedocs.io/en/stable/concepts/
  title: Argo Rollouts concepts
  checked: '2026-12-13'
  expect:
  - both the new and old version of the application deployed at the same time
  - only the old version of the application will receive production traffic
- url: https://argo-rollouts.readthedocs.io/en/stable/features/bluegreen/
  title: Argo Rollouts blue-green strategy
  checked: '2026-12-13'
  expect:
  - activeService
  - previewService
- url: https://argo-rollouts.readthedocs.io/en/stable/features/analysis/
  title: Argo Rollouts analysis
  checked: '2026-12-13'
  expect:
  - block the Service selector switch until the AnalysisRun finishes successfully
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
A regional payroll provider must release a new calculation service before a month-end processing window. The existing version is stable, while the candidate changes tax rounding and needs a full preview check against a production-like dataset. The platform team wants the candidate reachable for tests without sending ordinary employee traffic to it, then wants an explicit health decision before the live endpoint changes.
:::

## What you need to know

### Blue-green separates readiness from exposure

In a blue-green rollout, the stable ReplicaSet and the candidate ReplicaSet coexist. The active Service selects the version receiving normal production requests. A preview Service can select the candidate so authorized testers or automated checks can exercise it before promotion. This separation is useful when a release needs direct validation but should not yet receive general traffic.

The pattern has a capacity cost. During the overlap, the cluster must schedule both versions, and the candidate may need the same supporting dependencies as production. It also assumes the application can safely run two versions at once. Database changes, message formats, and background workers can violate that assumption. A traffic switch does not undo an incompatible schema migration or reverse side effects already performed by the candidate.

### Services define the traffic boundary

Kubernetes Services select Pods by labels and maintain endpoint information for matching Pods. The Service name remains stable for clients while the matching Pods change. In a Rollout, the active and preview Service references tell the controller which Service to manage for each role. Correct labels and selectors matter: if the active Service accidentally selects both versions, the rollout no longer provides the intended isolation.

Preview reachability also needs an access decision. A preview endpoint might be internal only, protected by authentication, or restricted by network policy. Do not expose a candidate merely because it has a separate Service. Confirm that test credentials cannot reach sensitive production actions, and that test traffic cannot trigger emails, payments, or irreversible jobs.

### Analysis is a promotion gate

Argo Rollouts can run an AnalysisRun before a blue-green promotion. A pre-promotion analysis starts after the candidate ReplicaSet is available and can hold the Service selector switch until the analysis succeeds. This makes the release decision executable: a smoke test or metric query can determine whether promotion proceeds. The analysis must measure behavior that matters to users. A passing readiness probe alone can miss high error rates, incorrect payroll totals, or a dependency regression.

Manual promotion and timed promotion have different operational meanings. With automatic promotion disabled, the rollout can wait for an operator after checks complete. A configured automatic promotion delay may allow promotion after that interval. Treat any timeout as a policy choice, and verify how the controller handles an inconclusive analysis. A timeout should not be mistaken for affirmative business validation.

Post-promotion analysis watches the candidate after traffic has switched. The old ReplicaSet may remain available during a configured scale-down delay, which can support recovery. If post-promotion analysis fails or errors, Argo Rollouts can abort and switch traffic back to the previous stable ReplicaSet. This is a rollback of routing and workload state, not a universal undo function. External writes, database migrations, and messages already consumed remain separate recovery concerns.

### Blue-green and canary answer different questions

Blue-green is useful when the team needs a full candidate environment and a discrete switch. Canary is useful when the risk should be exposed gradually to a subset of users or requests. A basic canary can use ReplicaSet scaling to approximate a share of traffic, but exact traffic shaping may require an ingress controller or service mesh. Select a method from the risk controls and available traffic infrastructure, not from the strategy name alone.

| Choice | Traffic before promotion | Useful when | Main operational concern |
|---|---|---|---|
| Blue-green | Existing version receives production traffic; candidate is previewed separately | Full candidate validation and a deliberate switch are required | Temporary capacity and compatibility between versions |
| Canary | A configured subset reaches the candidate, then exposure grows | Early production signals should limit initial exposure | Traffic split accuracy and representative metrics |
| Ordinary rolling update | Pods change progressively according to Deployment settings | A simple replacement is sufficient | No separate preview endpoint or analysis gate by default |

## How it works in practice

The payroll team uses a Rollout with an active Service for ordinary traffic and a preview Service for test requests. This fragment shows the strategy relationship; the analysis template must be defined separately and validated for the installed controller version.

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Rollout
metadata:
  name: payroll-api
spec:
  replicas: 6
  selector:
    matchLabels:
      app: payroll-api
  template:
    metadata:
      labels:
        app: payroll-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/payroll-api:2026.12.13
        ports:
        - name: http
          containerPort: 8080
  strategy:
    blueGreen:
      activeService: payroll-active
      previewService: payroll-preview
      autoPromotionEnabled: false
      prePromotionAnalysis:
        templates:
        - templateName: payroll-preview-checks
```

The service manifests must use the same application label selector expected by the Rollout. The active and preview Services are distinct objects. The team first checks that the current stable version is healthy and that the preview endpoint is reachable only from the test runner and platform operators.

```sh
kubectl get rollout payroll-api
kubectl get service payroll-active payroll-preview
kubectl get endpointslice -l kubernetes.io/service-name=payroll-preview
kubectl describe rollout payroll-api
```

When a new image is committed through the delivery repository, the GitOps controller reconciles the desired Rollout. The platform operator inspects the rollout status and confirms the candidate Pods become available. Automated preview checks send representative requests through the preview Service. They verify response codes, payroll calculations against approved fixtures, and dependency connectivity without initiating real payments or notifications.

The analysis template should return success only when its defined checks satisfy explicit thresholds. The team chooses a manual promotion step because the month-end window requires a payroll owner to compare the preview result with the approved fixture report. After analysis passes, that owner approves promotion through the controlled delivery interface. The active Service then selects the candidate, and the operator watches request errors and latency during the initial production period.

If the checks fail before promotion, production continues through the old active Service while the team investigates the candidate. If post-promotion monitoring detects a regression, the team can abort the rollout or select the previous stable version, depending on the rollout state and operational procedure. They also pause any data migration or worker change that would make old and new versions incompatible. Recovery instructions should identify the exact rollback action and the point at which a database restore is required.

### Diagnostic follow-up: keep candidate analysis separate from promotion

The preview Service is reachable from the test runner, but its analysis fails one approved payroll fixture. The active Service still points to the stable version. Keep production exposure unchanged while the team inspects the candidate result, fixture revision, and dependency checks. Confirm that the preview Service selects only candidate Pods and is not reachable by ordinary user traffic. A reachable preview is not a reason to promote; the analysis template is a gate only when its configured checks pass and the authorized owner approves.

If the failed fixture is an input problem, correct it through the reviewed test process and rerun analysis. If the candidate calculation is wrong, stop promotion and investigate the release. Before any recovery, determine whether a data migration or worker change makes the previous version incompatible. After a successful promotion, observe errors, latency, and representative payroll actions. If post-promotion signals regress, use the documented abort or stable-version selection procedure and verify which version serves.

:::predict Preview analysis fails an approved payroll fixture while the active Service still routes to the stable version. What should remain unchanged while the team investigates, and what evidence is needed before promotion?
Keep the active Service on the stable version and verify preview isolation. Review the failed fixture, candidate result, dependency checks, and analysis status; promote only after the configured checks pass and the authorized owner approves.
:::

:::warning Common pitfalls
- **Treating a ready Pod as a validated release.** Readiness confirms the configured probe, not the business behavior. Run representative preview checks.
- **Sharing selectors between active and preview accidentally.** Verify labels and EndpointSlices before promotion, especially after changing the Pod template.
- **Making preview public for convenience.** Limit its route and credentials, and check whether candidate requests can cause real side effects.
- **Assuming the traffic switch reverses data changes.** Plan schema compatibility and data recovery separately from routing rollback.
- **Using weak analysis criteria.** A passing process check may coexist with incorrect results. Define user-visible metrics and functional checks.
- **Allowing a timeout to imply success by accident.** Review the configured promotion behavior and decide how inconclusive checks should be handled.
:::

:::exam-lens Exam focus
- Choose blue-green when both versions must coexist and the candidate needs preview validation before a discrete traffic switch.
- Distinguish the role of the active Service from the preview Service.
- Explain how pre-promotion analysis can gate the selector change.
- Recognize that routing rollback does not automatically reverse external side effects or database changes.
- Compare blue-green capacity needs with canary exposure and traffic-shaping requirements.
:::

## Summary

- Blue-green keeps a stable version and candidate available during validation.
- The active Service handles production traffic; the preview Service supports controlled candidate checks.
- A successful pre-promotion AnalysisRun can gate the traffic switch.
- Post-promotion checks can support abort and traffic recovery, subject to rollout configuration.
- Capacity, access control, data compatibility, and side effects need explicit planning.
