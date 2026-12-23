---
id: pca-l-4.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-4.1]
lang: en
title: "Technical processes: SDLC, CI/CD, testing and service catalogs"
summary: "How architects define technical processes on Google Cloud: software development lifecycle, CI/CD with Cloud Build, Artifact Registry and Cloud Deploy, testing and validation of software and infrastructure, and self-service provisioning through a service catalog."
origin: ai-draft
sources:
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview"
    checked: 2026-11-24
    expect: ["cloud build"]
  - url: https://cloud.google.com/deploy/docs/overview
    title: "Cloud Deploy overview"
    checked: 2026-11-24
    expect: ["cloud deploy"]
  - url: https://cloud.google.com/artifact-registry/docs/overview
    title: "Artifact Registry overview"
    checked: 2026-11-24
    expect: ["artifact registry"]
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud"
    checked: 2026-11-24
    expect: ["terraform"]
  - url: https://docs.cloud.google.com/deploy/docs/verify-deployment
    title: "Verify your deployment (Google Cloud)"
    checked: 2026-12-23
    expect: ["verification", "verify", "exit code"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Manual console deployments replaced with automated CI/CD pipelines
A logistics platform has 18 teams, each with its own way of building and deploying. Some deploy from laptops, some have Jenkins servers nobody maintains, and infrastructure is created by tickets to a central team that takes two weeks per request. Releases break production every few weeks, and the CTO wants a standard delivery process: one path from commit to production with tests and approvals, and self-service infrastructure that still meets security rules.
:::

## Standardize SDLC, CI/CD, automated testing, and service catalogs

### SDLC on the cloud

The software development lifecycle covers planning, coding, building, testing, releasing, deploying, operating and monitoring. In the cloud, the main changes are automation (pipelines instead of manual steps), immutable artifacts (build once, deploy the same artifact everywhere), infrastructure as code, and fast feedback from production monitoring.

### CI/CD on Google Cloud

- **Cloud Build** runs builds and tests in containers from triggers (pushes, pull requests, tags) on repositories such as GitHub, GitLab or Bitbucket; it can run in **private pools** inside your VPC when builds need private resources.
- **Artifact Registry** stores container images and language packages, with vulnerability scanning and fine-grained IAM.
- **Cloud Deploy** manages continuous delivery to GKE, Cloud Run and other targets through a **delivery pipeline** of stages (dev, staging, prod), with **approvals**, **promotion** of the same release through stages, **canary** and **blue-green**-style strategies, verification jobs, and rollback.
- **Binary Authorization** can require attestations from the pipeline before deployment.

### Testing and validation

| Test | What it checks | Where |
|---|---|---|
| Unit tests | Functions and classes | CI on every commit |
| Integration tests | Services together, with emulators or test instances | CI or staging |
| Contract tests | API compatibility between teams | CI |
| Load and performance tests | Capacity and latency | Staging, before major releases |
| Security tests | Dependencies, images, static analysis | CI and registry scanning |
| Infrastructure tests | Terraform plan checks, policy checks, compliance | CI for infrastructure repositories |
| Post-deploy verification | Smoke tests and SLO checks after deployment | Cloud Deploy verification |

Infrastructure needs testing too: `terraform plan` reviews, policy validation against organization rules before apply, and test environments created from the same modules.

### Service catalog and provisioning

Self-service with guardrails: a **service catalog** of approved building blocks (a project with standard networking and logging, a Cloud SQL instance with backups and private IP, a GKE namespace with quotas). Teams request them through a portal or by adding a module to their Terraform, and automation provisions them with policies already applied. Options include Terraform modules in a private registry with a project factory pipeline, **Infrastructure Manager** to run Terraform as a service, and internal developer portals.

### Disaster recovery as a process

The exam guide also lists disaster recovery under technical processes: DR plans need owners, regular tests, updates after changes, and integration with the incident process (covered in the recovery lessons).

### Environments and promotion rules

Define what each environment is for and who may change it. **Development** is for fast iteration and may use smaller, cheaper resources. **Staging** mirrors production closely enough to test performance, configuration and deployment steps, with synthetic or masked data. **Production** changes only through the pipeline. Write promotion rules into the pipeline: tests that must pass, approvals that are required, the canary percentages, and the metrics that must stay healthy before a release moves on. Environments created from the same Terraform modules with different variables stay consistent, which removes a common cause of "it worked in staging" failures.

## Prevent configuration drift using Infrastructure as Code

The architect's standard delivery platform:

1. **Repositories** on GitHub with branch protection; every pull request runs a Cloud Build trigger with unit tests, static analysis and dependency scanning.
2. **On merge**: Cloud Build builds the image once, pushes it to Artifact Registry with the commit SHA as tag, creates provenance and an attestation, and creates a Cloud Deploy release.
3. **Delivery pipeline**:

```yaml
apiVersion: deploy.cloud.google.com/v1
kind: DeliveryPipeline
metadata:
  name: shipments-api
serialPipeline:
  stages:
  - targetId: dev
  - targetId: staging
    strategy:
      standard:
        verify: true
  - targetId: prod
    strategy:
      canary:
        runtimeConfig:
          cloudRun:
            automaticTrafficControl: true
        canaryDeployment:
          percentages: [10, 50]
          verify: true
```

The `prod` target requires approval by a release approver group. Verification runs smoke tests and checks error-rate SLOs before the next canary step.

4. **Infrastructure**: a catalog of Terraform modules (project, network attachment, Cloud SQL, GKE namespace, Pub/Sub topic) in a private module registry; teams submit pull requests that a pipeline validates with `terraform plan` and policy checks, then applies with Infrastructure Manager.
5. **Metrics**: deployment frequency, lead time, change failure rate and time to restore are tracked per team.

Two months later, infrastructure requests take hours instead of weeks, and failed releases are rolled back automatically at the 10 percent canary stage.

### Worked verification gate for the canary

For the `shipments-api` release, make each canary stage prove that its revision is healthy before traffic advances. Configure the Cloud Deploy verify task to run a small test image after deployment. At 10 percent, send a smoke request through the production route and check the response, error rate and latency against the agreed SLO; repeat at 50 percent before full promotion. Make the test container exit with code `0` only when its checks pass. Cloud Deploy treats a non-zero exit as failed verification and fails the rollout, so an approver should inspect the rollout and test output before retrying or advancing.

Cloud Deploy runs verification after deployment using the configured test image; [the verification guide](https://docs.cloud.google.com/deploy/docs/verify-deployment) documents the task and exit-code behavior. For Cloud Run, keep the check in the Cloud Deploy execution environment and ensure it can reach the deployed service URL. Record the release, rollout, tested revision, sample size, SLO result and approval. A `verify: true` setting enables verification but does not itself define a useful smoke test or latency threshold.

### Golden paths and exceptions

A standard platform works only if most teams want to use it. Make the golden path the easiest choice: templates for new services, good documentation, fast pipelines, and a support channel. Allow documented exceptions for teams with special needs, with a review date, instead of forcing everyone onto one tool that does not fit. Measure adoption and ask teams what slows them down.

Embed unit tests, static security scans, and policy-as-code checks inside pull request pipelines before any change promotes to staging or production.

:::predict Why should Terraform state files live in versioned, encrypted remote backends rather than engineer laptops?
Remote backends enforce state locking, prevent concurrent overwrites, protect sensitive attributes, and create a consistent source of truth.
:::

:::warning Avoid allowing manual console edits on resources managed by IaC pipelines
- **Rebuilding artifacts per environment.** What runs in production is not what was tested. Build once, promote.
- **Deployments from laptops.** No audit trail or tests. Deploy only through pipelines.
- **No tests for infrastructure code.** Misconfigurations reach production. Plan, validate policies and test.
- **Central tickets for every resource.** Teams wait weeks. Offer a self-service catalog with guardrails.
- **Canaries without verification.** Traffic shifts even when errors rise. Add verification and SLO checks.
- **Pipelines with broad permissions.** A compromised pipeline can do anything. Give each pipeline least privilege.

- **Long-lived feature branches.** Merges become large and risky. Merge small changes often behind feature flags, and let the pipeline test each one.
:::

:::exam-lens Optimize engineering velocity safely through repeatable delivery gates
- Design CI/CD with Cloud Build, Artifact Registry, Cloud Deploy and Binary Authorization.
- Place unit, integration, load, security and infrastructure tests in the lifecycle.
- Provide self-service provisioning with a service catalog of approved Terraform modules.
- Treat DR and incident handling as defined technical processes.

Key takeaways:

- Automate the lifecycle: build once, test, promote the same artifact.
- Cloud Deploy promotes releases through stages with approvals, canaries and verification.
- Test infrastructure as well as code.
- A service catalog gives teams fast, compliant self-service.
- Measure delivery performance to improve the process.
- Define environments and promotion rules in the pipeline, and create every environment from the same modules.
:::
