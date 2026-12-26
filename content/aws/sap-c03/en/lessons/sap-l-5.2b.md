---
id: sap-l-5.2b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.2]
lang: en
title: "DevSecOps pipelines: scanning, signing, policy gates and secrets handling"
summary: "Earliest actionable stage owns each check. A committed secret is rotated, not just removed from the latest commit. Private registries and signing protect build inputs. Runtime guardrails backstop pipeline gates, not replace them. Exceptions need owners and expiry dates."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/codebuild/latest/userguide/welcome.html
    title: "AWS CodeBuild (AWS)"
    checked: 2026-12-10
    expect: ["codebuild"]
  - url: https://docs.aws.amazon.com/codepipeline/latest/userguide/welcome.html
    title: "What is AWS CodePipeline (AWS)"
    checked: 2026-12-10
    expect: ["codepipeline"]
  - url: https://docs.aws.amazon.com/codeartifact/latest/ug/welcome.html
    title: "AWS CodeArtifact (AWS)"
    checked: 2026-12-10
    expect: ["codeartifact"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager (AWS)"
    checked: 2026-12-10
    expect: ["secrets manager"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
    title: "AWS Config (AWS)"
    checked: 2026-12-10
    expect: ["aws config"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A pipeline deploys in minutes but scans nothing. A vulnerable library reached production, a developer committed an API key that the pipeline faithfully shipped, and an infrastructure template opened storage to the internet until a Config rule noticed weeks later. You need DevSecOps controls placed in the pipeline where they stop defects, with runtime guardrails as the backstop rather than the first line.
:::

## What you need to know

### Security scanning at build time

DevSecOps inserts automated security checks into build and deployment stages so findings block promotion before exposure. Software composition analysis finds vulnerable dependencies in build outputs, static analysis finds code flaws in source and templates, secret scanning searches commits and artefacts for leaked credentials, and container image scanning finds operating system and library vulnerabilities in images before deployment. Amazon Inspector can scan container images in ECR, CodeArtifact policies control dependency sourcing, and third party scanners integrate as build actions. Findings are triaged by severity and fixability, with blocking thresholds that balance security against pipeline flow and exception processes with expiry for accepted risks.

Scanning placement follows defect origin. Dependency vulnerabilities belong in build stage checks against the artefact that will ship. Infrastructure template flaws belong in pipeline validation before StackSets or CloudFormation apply them, backed by SCPs and Config rules at runtime. Runtime findings from Inspector, GuardDuty and Security Hub feed back as pipeline quality signals for the next release. A scan that runs only in a monthly report is detective archaeology, while a scan gating promotion is a control. The exam expects candidates to place each check at the earliest stage that can act on it.

Exception management decides whether DevSecOps gates remain controls or become obstacles teams route around. Every blocked promotion with a severity below the shipping threshold needs the same treatment: an owner, a remediation ticket, an expiry date and a recorded business justification, reviewed weekly so exceptions do not fossilise into permanent risk acceptance. Scanner tuning follows similar discipline, because a rule that fires constantly on accepted patterns trains engineers to waive findings wholesale. Baseline suppression for the existing estate, applied once with security team approval, lets gates focus on new defects arriving through the pipeline, which is where prevention value concentrates. Metrics on blocked promotions, exception ageing and critical vulnerability remediation time show leadership whether the pipeline is improving posture or merely generating theatre. Supply chain controls also need rehearsal, such as a dependency compromise drill that revokes a package version, rotates exposed credentials and rebuilds artefacts from the private registry. DevSecOps maturity is therefore measured in exception hygiene and drill evidence, not scanner logos in a pipeline diagram.

### Secrets, signing and supply chain integrity

Secrets handling in pipelines is a frequent failure point. Credentials for deployments live in Secrets Manager or Parameter Store behind scoped pipeline roles, are injected at runtime, and never enter source, build logs or artefact layers. Secret scanning on commits catches the committed API key in the scenario at the earliest point, and rotation creates the remediation when a secret does leak. Artefact signing and verification between stages prove the deployed bits are the built bits, with CodeArtifact repository policies and image signing features strengthening provenance for container workloads.

Supply chain integrity extends to dependencies. Private registries mirror approved upstream packages so builds do not pull arbitrary internet artefacts at deploy time, dependency pinning and lock files make builds reproducible, and provenance records connect deployed versions to commits and approvals. Pipeline roles themselves are protected by MFA backed identity, scoped stage permissions and CloudTrail auditing, because the pipeline is now the most direct path to production. Short lived credentials from OIDC federation for external build systems apply the identity lesson to the pipeline itself.

### Policy as code and runtime backstops

Policy as code expresses infrastructure and deployment rules that pipelines enforce before applying change. Template scanners deny public S3 settings, unencrypted volumes and overly broad IAM policies in pull requests. SCPs provide the organisation backstop that no account principal can exceed, Config rules detect drift after deployment, and Security Hub scores the result. Approval gates remain for high risk changes such as network opening or production data migration, with the approver seeing scan results and change set previews rather than a bare deploy button.

Integration with operations completes DevSecOps. Findings from production scanners create pipeline backlog items in the owning team queue, vulnerability ageing is measured like defect ageing, and repeated findings in one template module trigger module redesign rather than repeated exceptions. Metrics cover scan coverage, blocked promotions, exception counts and mean time to remediate critical vulnerabilities. The professional answer is a layered control system: pipeline gates stop known defects, runtime guardrails catch policy bypass, and operational findings feed the next build, rather than any single scanner purchase.

## How it works in practice

Add scanning and secret checks to the build stage, gate promotion on severity thresholds, and keep SCPs as the runtime backstop. The command block runs a CodeBuild project shape that includes test and scan commands in its build specification.

```bash
aws codebuild start-build --project-name orders-build --region us-east-1
aws codeartifact list-packages --domain example-domain --repository orders-deps --region us-east-1
```

Step 1: add dependency, secret and image scanning actions to the build stage with severity thresholds that block promotion. Configure private CodeArtifact repositories for approved dependencies and pin versions in lock files.

Step 2: remove pipeline secrets from source and environment files into Secrets Manager behind stage scoped roles, rotate every credential that ever entered version control, and enable commit secret scanning.

Step 3: add template policy checks to pull requests and pipeline validation so public storage and broad IAM templates fail before deployment, with Config and SCP guardrails retained as runtime backstop.

Step 4: route production findings from Inspector and Security Hub into the owning team backlog with ageing metrics, and review exception counts weekly so accepted risks stay explicit and expiring.

### Comparison

| Control point | Catches | Backstop |
| --- | --- | --- |
| Commit secret scanning | Leaked keys in source history | Rotation runbook and runtime credential scope |
| Build dependency and image scanning | Vulnerable libraries in the shipped artefact | Inspector runtime findings into backlog |
| Template policy checks | Public storage and broad IAM in templates | SCPs prevent exceedance, Config detects drift |
| Artefact signing and private registries | Tampered or unapproved build inputs | Deployment role scoping and CloudTrail audit |
| Approval gates on risky changes | Unreviewed production impact | Change set preview and deployment alarms |

:::predict A scanner finds a cloud credential in a committed build file, and the latest commit removes the string. What must the pipeline owner do before treating the finding as resolved?
Assume the credential may have been exposed. Revoke or rotate it at the issuing service, review its use evidence, and move future secret retrieval to an approved secrets store under a stage-scoped role. Removing the latest string does not erase the earlier commit or invalidate the credential. Record the incident owner and expiry for any exception, then add a secret scan gate early enough to stop another credential from entering history. Keep artifact signing and registry controls in the pipeline for build provenance.
:::

:::warning Common pitfalls
- Scanning monthly after deployment and calling the report a control.
- Storing deployment credentials in build environment variables visible in logs.
- Blocking every low severity finding until teams bypass the pipeline to ship.
- Accepting public template scanner findings as exceptions without expiry.
- Protecting the pipeline with one broad administrator role for every stage.
:::

:::exam-lens Exam focus
- Gate promotion on build time scanning for code, dependencies, secrets and images.
- Keep pipeline secrets in a secrets store under stage scoped roles.
- Verify artefact provenance with signing and private registries.
- Enforce infrastructure policy as code in review, with SCP and Config backstops.
- Feed runtime findings back into the pipeline backlog with ageing metrics.
:::

## Summary

- Earliest actionable stage owns each check.
- A committed secret is rotated, not just removed from the latest commit.
- Private registries and signing protect build inputs.
- Runtime guardrails backstop pipeline gates, not replace them.
- Exceptions need owners and expiry dates.
