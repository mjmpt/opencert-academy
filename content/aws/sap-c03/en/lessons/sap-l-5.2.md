---
id: sap-l-5.2
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.2]
lang: en
title: "Design CI/CD pipelines: stages, deployment strategies and rollback"
summary: "CI builds provenance, CD promotes the tested artefact. Blue green swaps whole environments, canary shifts measured percentages. Rollback paths differ per strategy and must be designed. Alarms, not timers, should drive canary progression. Schema design decides whether rollback is real."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
    title: "What is AWS CodePipeline (AWS)"
    checked: 2026-12-10
    expect: ["codepipeline"]
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
    title: "AWS CodeBuild (AWS)"
    checked: 2026-12-10
    expect: ["codebuild"]
  - url: https://docs.aws.amazon.com/codedeploy/latest/userguide/welcome.html
    title: "What is CodeDeploy (AWS)"
    checked: 2026-12-10
    expect: ["codedeploy"]
  - url: https://docs.aws.amazon.com/codeartifact/latest/ug/welcome.html
    title: "AWS CodeArtifact (AWS)"
    checked: 2026-12-10
    expect: ["codeartifact"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
    title: "What is Amazon API Gateway (AWS)"
    checked: 2026-12-10
    expect: ["api gateway"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Releases are manual uploads to servers on Friday afternoons. Builds happen on one developer laptop, rollback means restoring last week backup of the server filesystem, and a bad release reached every customer at once. You need a pipeline design with automated build and test, staged deployment strategies and measured rollback that makes releasing routine and reversible.
:::

## What you need to know

### Pipeline stages from commit to production

A continuous integration and delivery pipeline automates the path from source commit to production deployment. AWS CodePipeline orchestrates stages such as source, build with CodeBuild, test, staging deployment, approval and production deployment, with actions invoking Lambda, CodeDeploy, ECS, EC2 and CloudFormation deployments. CodeBuild runs build specifications that compile, test and package artefacts into CodeArtifact or S3 with version identifiers. Infrastructure deploys through the same pipeline discipline as application code, so a release is a reviewed commit unit covering both. Manual approval actions place a human gate where business risk requires it, such as production database migrations, without returning the whole process to manual uploads.

Pipeline design details decide reliability. Artefact immutability means the tested build is the promoted build, with promotion moving the same artefact between environments rather than rebuilding per environment. Caching in builds, parallel test execution and environment variables scoped per stage control speed. Notifications on stage failures, deployment history and artefact lineage answer what is running in production and which commit produced it. The Friday manual upload fails every one of these properties: build provenance, tested promotion, staged rollout and rollback are undefined.

Pipeline observability is what makes delivery speed safe rather than merely fast. Deployment markers drawn on CloudWatch dashboards correlate error and latency changes with releases within minutes, and pipeline execution history links a production artefact to commit, build log and approvals for audit. Failure analysis distinguishes build failures, test failures, deployment failures and post deployment smoke failures, each with different owners and fixes, while a single red stage in a monolithic pipeline sends every failure to the same queue. Environment promotion criteria should be explicit per stage, such as test pass rates in staging, smoke test results, soak time for canaries and approval records for production. Artefact retention policies keep rollback candidates deployable for a defined window without hoarding storage, and environment specific configuration is injected at deploy time rather than baked into per environment artefacts. The Friday release problem in the scenario was ultimately an observability problem, because nobody could see which change caused which symptom. Pipelines that emit these signals as first class outputs let operators answer release questions during incidents instead of reconstructing them from chat history.

### Deployment strategies and traffic shifting

CodeDeploy supports deployment configurations that shift traffic gradually or instantly across instances, containers or Lambda versions, with lifecycle hooks that run validation before and after traffic moves. Blue green deployment runs the new version beside the old and swaps traffic at a chosen point, which suits applications needing full environment separation for comparison or instant rollback by traffic switch. Canary deployment shifts a small percentage first, observes error and latency signals, then progresses. Rolling deployment replaces instances progressively with the load balancer absorbing the mix. Each strategy trades rollout duration against exposure time for a defective release.

Rollback is a designed path per strategy. Blue green rollback redirects traffic to the idle old environment. Canary rollback stops progression and returns the shifted percentage. Rolling rollback replaces instances again with the prior artefact. Lambda aliases and weighted routing give application level rollback for function code, while database migrations need forward fix or backward compatible designs because code rollback does not reverse schema. Serverless and container platforms integrate deployment controllers that automate weighted shifts with CloudWatch alarm based auto rollback. The exam expects candidates to match strategy to rollback needs and observation signals rather than declaring blue green a universal answer.

### Pipeline security and provenance

Pipeline credentials are high value targets, because a compromised pipeline can deploy arbitrary code with production roles. Pipeline execution roles are scoped per stage, source connections use OAuth or a scoped connection grant with least privilege, and artefacts are signed or at least hash verified between build and deploy stages. CodeArtifact provides a managed artefact repository with domain and repository policies for internal dependencies, reducing supply chain exposure from public registries. Approval actions and segregation between commit, approval and infrastructure roles prevent one identity from doing everything. CloudTrail records pipeline and deployment actions for audit.

Deployment observability closes the loop. Deployment alarms on error rate and latency for the new version trigger automatic stop or rollback in canary strategies. Smoke tests run against canary traffic before progression. Release notes and deployment markers on dashboards correlate incidents with changes, which is the operational excellence habit of making small reversible changes visible. The professional CI CD answer therefore covers build provenance, staged traffic strategies with measured rollback, scoped pipeline identity and alarm driven progression, not merely the presence of a pipeline tool.

## How it works in practice

Build once with CodeBuild, promote the same artefact through staging to canary production with CodeDeploy, and wire alarm based rollback. The command block creates a CodePipeline shape for the service.

```bash
aws codepipeline create-pipeline --pipeline file://pipeline.json --region us-east-1
```

Step 1: move builds into CodeBuild with a build specification that compiles, tests and packages a versioned artefact. Store the artefact once and promote that identical artefact across environments.

Step 2: define pipeline stages for source, build, staging deploy with smoke tests, manual production approval, and production deployment using a canary configuration that shifts a small percentage first.

Step 3: attach CloudWatch alarms on error rate and latency for the canary version to halt progression and roll traffic back automatically, and record the deployment marker for incident correlation.

Step 4: scope pipeline and deployment roles per stage, sign or hash verify artefacts between stages, and run a forced rollback game day so the rollback path is proven before it is needed in anger.

### Comparison

| Strategy | Traffic pattern | Rollback shape |
| --- | --- | --- |
| Blue green | New environment beside old, swap at a point | Redirect traffic back to idle old environment |
| Canary | Small percentage progresses on health signals | Stop progression and return shifted percentage |
| Rolling | Instances replaced progressively behind load balancer | Replace again with prior artefact |
| Lambda alias weighted | Percentage routing between versions | Shift weights back instantly |
| Big bang manual upload | Everything changes for everyone at once | Filesystem backup restoration under pressure |

:::predict A canary build passes tests, but its production error alarm breaches the agreed threshold during the first traffic slice. Should the pipeline advance to the next percentage on a timer?
No. Stop promotion and invoke the designed rollback or traffic return based on the alarm. Preserve the build provenance, deployment marker, and alarm window so the team can compare the candidate with the prior artefact. Advance only after the candidate passes the defined health gates on representative traffic. Confirm that database and message schema changes remain compatible with the rollback path, since application rollback cannot reverse an incompatible data change. A timer measures elapsed time, not service health.
:::

```oca-lab
{
  "id": "sap-c03-canary-rollback-gates",
  "type": "branch",
  "title": "Stop canary promotion when health evidence fails",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The first production canary slice breaches the agreed error alarm, although its build and tests passed. Should the pipeline advance when the timer expires?",
      "choices": [
        {
          "label": "Advance on schedule because the candidate passed CI and the canary has run for the planned time.",
          "verdict": "avoid",
          "outcome": "More users receive a candidate that is already breaching the production health gate.",
          "explain": "Elapsed time and CI success do not override a failing production alarm. Stop promotion and use the designed rollback or traffic return."
        },
        {
          "label": "Stop promotion, preserve the alarm and deployment evidence, and return traffic using the tested rollback path.",
          "verdict": "best",
          "outcome": "The canary remains bounded while the team retains evidence to diagnose the candidate.",
          "explain": "Canary progression is governed by measured health. Keep the build provenance, deployment marker, and alarm window, then investigate before another promotion.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The application rollback is ready, but the candidate also changed a database schema. What condition should the release owner verify?",
      "choices": [
        {
          "label": "Assume the pipeline rollback restores the database automatically with the application artifact.",
          "verdict": "avoid",
          "outcome": "The release may leave the prior application facing a schema it cannot use.",
          "explain": "Artifact rollback does not imply database rollback. The release design must specify schema compatibility and data recovery separately."
        },
        {
          "label": "Confirm the schema remains compatible with the prior application version or has a tested data recovery path.",
          "verdict": "best",
          "outcome": "The rollback plan accounts for both application code and the data shape it reads.",
          "explain": "An application rollback cannot safely reverse an incompatible schema by itself. Use a compatible staged schema change or demonstrate a tested recovery path before release."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Rebuilding the artefact per environment so production runs untested bits.
- Choosing blue green for a database migration whose schema change cannot roll back by traffic.
- Promoting canaries with no alarm thresholds, so progression is a timer rather than evidence.
- Giving the pipeline a broad administrator role shared across every stage.
- Releasing on Friday from a laptop with rollback defined as server backup restoration.
:::

:::exam-lens Exam focus
- Build once and promote the identical artefact across stages.
- Match deployment strategy to rollback and observation needs.
- Gate progression on error and latency alarms, with approval where risk requires.
- Scope pipeline identity per stage and protect artefact lineage.
- Keep database changes backward compatible so code rollback remains viable.
:::

## Summary

- CI builds provenance, CD promotes the tested artefact.
- Blue green swaps whole environments, canary shifts measured percentages.
- Rollback paths differ per strategy and must be designed.
- Alarms, not timers, should drive canary progression.
- Schema design decides whether rollback is real.
