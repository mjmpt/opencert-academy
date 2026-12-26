---
id: pde-l-2.3
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-2.3]
lang: en
title: "Deploying pipelines: environments, versioning and safe promotion"
summary: "Environment boundaries limit the blast radius of mistakes. The tested artifact must be the shipped artifact. Configuration varies per environment, code and secrets do not live in the repo. Immutable versions make rollbacks and audits factual. Gates should execute evidence, not collect signatures."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Build"]
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Deploy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A data team deploys pipeline changes straight from laptops into production. A typo in a test run overwrites the curated table on a Friday afternoon, and nobody can say which code version produced Tuesday numbers. Leadership requires environments, versioned artifacts, and promotion gates. The engineer must separate development, test, and production, package pipelines so the tested artifact is the shipped artifact, and prove each promotion with checks that run before business users see new logic.
:::

## What you need to know

### Environments isolate blast radius

Separate projects or folders per environment keep development experiments away from production data and credentials. Development gets sample data and permission to break things. Test gets realistic volumes with masked production like data. Production gets locked change paths, because a mistake there reaches finance same day. Network and IAM boundaries reinforce the separation: a development service account cannot write the production dataset, so a misconfigured test run fails closed instead of corrupting curated tables. The exam signal is an incident caused by a test touching production. The fix is environment isolation with distinct identities and permissions, not extra care from developers. Care does not scale. Boundaries do.

### Version the artifact, promote the artifact

A pipeline artifact is the deployable unit: code, configuration template, and dependency versions bundled together. Version control holds the source, continuous integration builds and tests the artifact, and promotion moves the identical artifact across environments by changing only environment configuration. That rule, test what you ship and ship what you tested, is the core of safe promotion. Editing production directly breaks it silently: Tuesday numbers come from unrecorded code, and rollback becomes archaeology. Tags and immutable artifact versions let an operator answer which version produced a given partition and redeploy an older version during an incident. Exam options differ on exactly this axis. The option that promotes the same tested build through gates beats the option that redeploys from a laptop with fresh eyes and local files.

### Configuration differs, code does not

Environment specifics such as project ids, bucket names, dataset names, and secrets belong in configuration injected at deploy time. Secrets come from a secret manager by reference, never from repository files, because repositories are copied and shared. Configuration templates per environment let a test run point at masked data while production points at real stores, with identical transform code. Drift is the enemy: a manual console tweak in production that never reaches version control makes the next promotion either lose the tweak or collide with it. Infrastructure described in code, covered in the automation lessons, closes that gap for resources. For pipelines, the practical checklist is short: external config, secret references, pinned dependencies, and no environment constants in code. A stem that mentions a hardcoded production bucket inside transform logic is describing a promotion failure waiting for its Friday.

### Gates prove the change before users do

Promotion gates run automated checks between environments. Unit and data contract tests run on merge. A test environment run over sampled or masked data compares outputs against expectations, checks row counts and schema compatibility, and can run old and new logic side by side on the same inputs. Approval steps protect irreversible actions such as a table recreation or a sharing change. Observability gates watch the first production runs for error rates and latency against baselines. Cloud Build can execute the build and test stages, while Cloud Deploy style promotion concepts apply to packaged workloads. The exam values gates that execute evidence over gates that collect signatures. A human approval that never sees a test result is ceremony. A test result with no approval path for risky changes is exposure. Mature designs carry both, sized to risk.

### Blast radius in shared projects

Deployment safety also depends on what else shares the blast radius. A pipeline deployed into a project holding unrelated regulated data inherits credential and network exposure beyond its own needs, so project boundaries per workload class limit consequences. Shared service accounts reused across pipelines collapse separation, because one compromised job inherits every sibling permission. Promotion gates therefore verify identity scope per environment alongside code tests. Rollback readiness includes data compatibility, since a new schema deployed forward may make the old artifact unable to read outputs it produced. Versioned deployments record schema version beside artifact version so rollback choices stay honest. Exam options that promote code flawlessly into an over privileged shared project miss half the deployment surface. Environment, identity, schema, and artifact versions promote as one reviewed unit. That unit discipline is what makes Friday afternoon changes routine instead of memorable.

## How it works in practice

The team builds the pipeline container from version control, runs contract tests in the test project, and promotes by deploying the same image with production configuration. The Cloud Build style pipeline definition below shows test and promote stages with explicit environment variables.

```yaml
steps:
  - name: 'gcr.io/cloud-builders/docker'
    args: ['build', '-t', 'us-central1-docker.pkg.dev/data-prod-01/pipelines/orders:$SHORT_SHA', '.']
  - name: 'gcr.io/cloud-builders/bq'
    args: ['query', '--use_legacy_sql=false', 'SELECT 1']
substitutions:
  SHORT_SHA: 'latest'
options:
  logging: GCS_ONLY
```

The build tags the image with the source revision, so the deployed production version is traceable to a commit. The test stage runs in the test project against masked fixtures before any production configuration is accepted. Promotion then changes only variables such as project and dataset, while the image bytes stay identical. When Tuesday numbers are questioned, the team reads the artifact tag on that run and checks out the exact code that produced them. Friday accidents lose their mechanism because test identities cannot write production datasets at all.

Auditing promotions after the redesign, the team finds three pipelines sharing one service account with warehouse write rights. Splitting identities per pipeline and per environment shrinks each grant to its dataset slice, and the promotion gate now fails a deploy whose identity scope exceeds the registered policy. A schema version field joins the artifact tag, so rolling back a parser change no longer points old code at new columns blindly. The next Friday deploy passes gates and completes before the team dinner, which becomes the unremarkable norm the redesign intended.

### Comparison

| Promotion concern | Sound practice | Friday accident pattern |
| --- | --- | --- |
| Blast radius | Separate environments and identities | Test run writes production tables |
| Artifact integrity | Build once, promote the same bytes | Redeploy edited code from a laptop |
| Configuration | Inject per environment, secrets by reference | Production constants buried in code |
| Evidence | Automated tests gate each promotion | Approval with no test results attached |

Traceability is the tell. If the team cannot name the artifact that produced a partition, deployment control is missing.

:::warning Common pitfalls
- Running test jobs with production credentials or datasets.
- Editing production pipelines directly with no recorded version.
- Committing secrets or production bucket names into repositories.
- Promoting by rebuilding from a dirty working copy instead of the tested artifact.
- Collecting approvals without running contract or reconciliation tests.
:::

:::exam-lens Exam focus
- Isolate environments with separate identities and permissions.
- Build once and promote the identical artifact across environments.
- Inject configuration and secret references at deploy time.
- Gate promotions on executed tests, sized to the change risk.
:::

:::predict A streaming aggregate is short by 1.8 percent only for events whose producer clock differs by up to 12 minutes; Pub/Sub backlog is zero and event IDs are unique. Which diagnosis and correction should lead?
Treat the gap as late event-time arrival and set an allowed lateness and trigger strategy that retains the relevant window long enough, then reconcile late updates. Zero backlog weakens the transport-delay explanation, while producer clock skew supports a windowing issue.
:::

## Summary

- Environment boundaries limit the blast radius of mistakes.
- The tested artifact must be the shipped artifact.
- Configuration varies per environment, code and secrets do not live in the repo.
- Immutable versions make rollbacks and audits factual.
- Gates should execute evidence, not collect signatures.
