---
id: cgoa-l-018
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-related-practices-3
lang: en
title: Applying DevOps and DevSecOps through GitOps
summary: Connect shared delivery ownership, security checks, and operational feedback to a controlled GitOps change
  path.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Desired state is stored in a way that enforces immutability, versioning and retains a complete version history.
  - Software agents automatically pull the desired state declarations from the source.
- url: https://docs.gitlab.com/user/application_security/get-started-security/
  title: Get started securing your application (GitLab)
  checked: '2026-12-13'
  expect:
  - Integrate security testing into the software development lifecycle
  - This merge request updates your .gitlab-ci.yml file, so that the scans run as part of your project's CI/CD pipeline.
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - the pipeline makes a commit and push to the Git repository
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
A health insurer has a Kubernetes service for internal policy documents. A release changed an access-control manifest and introduced an application dependency with a known vulnerability. Operations wants faster deployments, while security requires evidence of review and scans before production. The platform lead must map DevOps and DevSecOps onto GitOps without turning each commit into an unchecked production change.
:::

## What you need to know

### DevOps makes delivery a shared operational process

DevOps is a set of practices that joins software development and operations around delivering and running services. Teams shorten feedback loops through automation, shared responsibility, small changes, repeatable environments, and production monitoring. It does not mean that every developer receives unrestricted production access. Clear ownership, review, and escalation remain necessary, especially for regulated or sensitive workloads.

GitOps can support DevOps by keeping deployment intent in a shared, reviewable source and automating the path from an accepted change to reconciliation. Developers propose a desired configuration, operations review environment and reliability effects, and the reconciler applies the approved version. Teams can inspect the same commit, status, and history during a change or incident. The repository creates a coordination surface, while pipelines and runtime telemetry provide feedback.

Automation alone does not create good collaboration. A pipeline that deploys every branch to production may lack safe release controls, while a repository with no test feedback creates a slow handoff. Agree on review ownership, service health responsibilities, blocking checks, emergency approval, and rollback. Encode these agreements in branch rules, required checks, and reconciliation policy.

### DevSecOps shifts security checks into the delivery path

DevSecOps applies security practices throughout development and operations rather than leaving all checks to a final handoff. Security responsibilities are shared, but specialist teams still define standards, provide tools, and help interpret findings. A pipeline can test source code, dependencies, container images, and rendered configuration. GitLab's documentation, for example, describes adding secret detection and dependency scans to a CI/CD pipeline and reviewing findings in merge requests. Other platforms provide comparable controls with different setup and behavior.

For GitOps, a security control can check both the application artifact and the desired state that references it. Source scanning may find vulnerable dependencies before an image is built. Image scanning can inspect the packaged artifact. Policy checks can reject a manifest that exposes a service publicly, requests excessive privileges, or omits required metadata. These checks are complementary: a clean source scan does not prove that cluster configuration is safe, and a valid manifest does not prove that the image is trustworthy.

Treat scan results as evidence with limits. A scanner can produce false positives, miss unsupported languages, or fail to inspect a path. A passing job can mean only that the configured tool completed with no findings under its rules. Teams need a triage process, baseline handling, exception ownership, expiry, and a way to confirm that the intended job actually ran. A skipped or failed scan should not quietly appear equivalent to a passing check when policy requires the scan.

### Separate build, promotion, and reconciliation responsibilities

Continuous integration (CI) usually builds and tests candidate software. Continuous delivery (CD) makes a tested candidate available for release through a controlled process. In a GitOps workflow, CI often publishes an immutable artifact and proposes a change to the environment repository. A reconciler then pulls the accepted desired state. The CI job does not need to deploy by directly changing production objects; it can update the declaration and allow the in-cluster agent to apply it.

There are different valid process designs. Some organizations permit automatic merge and reconciliation after required checks pass in a lower environment. Others require a human approval for production. Some permit automatic sync but require a promotion pull request to change the production reference. The objective is controlled and observable delivery, not a particular tool or approval count. The risk of the service, regulatory duties, and recovery capability should shape the policy.

### Use production feedback to improve the next change

DevOps and DevSecOps do not end at deployment. Monitor availability, latency, error rates, security events, and reconciliation health. A new deployment that passes static checks but increases failed requests requires investigation. A GitOps controller reporting persistent differences may reveal an admission policy conflict, a manual edit, a broken source credential, or a bad desired state. Route actionable signals to the service owner with enough detail to connect them to a commit and rollout.

Recovery should be deliberate. Revert only when the previous desired state remains safe, since it may contain a known vulnerability or conflict with a completed data migration. A security response may instead disable a feature, rotate a credential, or deploy a patched artifact. Keep incident actions reviewable and document authorized emergency operations.

| Practice | How it appears in a GitOps delivery path | Control to consider |
|---|---|---|
| DevOps collaboration | Developers and operators review desired-state changes and service effects | Named owners, clear approvals, shared runbooks |
| CI | Tests code and builds a candidate artifact | Required jobs, reproducible artifact identity |
| DevSecOps | Scans code, dependencies, images, and configuration | Findings triage, policy gates, documented exceptions |
| CD and GitOps | Promotes a reference and reconciles the accepted revision | Environment promotion, sync policy, audit history |
| Operations feedback | Health and security signals inform follow-up changes | Alerts tied to service ownership and commit context |

## How it works in practice

The insurer has a source repository for the application and a separate environment repository. A developer opens a merge request that updates application code. CI runs unit tests and the configured security scanners. A reviewer checks the code and scan results, including whether the scanners completed and whether a finding is a new issue or part of an accepted baseline. If a finding needs an exception, the security owner documents the reason, scope, and review date instead of suppressing it informally.

After merge to the application branch, the build pipeline publishes an image identified by digest. An automation job creates a second merge request that changes the environment manifest to that digest. This separation gives reviewers a visible artifact promotion record and avoids using a floating tag as the production identity. The environment merge request runs schema and policy checks against the rendered manifest. An authorized production reviewer confirms the namespace, access-control changes, and rollout impact.

When the production change is merged, Argo CD pulls the repository revision and attempts to sync the declared resources, according to the application's configured sync policy. The team observes reconciliation status and service health. If the deployment becomes unhealthy, the on-call engineer follows the service runbook, pauses further promotion if needed, and determines whether the failure is caused by the new code, manifest, dependency, or an external service. The remedy is recorded with its incident reference. A repository revert is used only if the previous artifact and configuration remain safe.

The sequence can be represented as:

```text
source change
  -> tests and security scans
  -> immutable build artifact
  -> environment change proposal
  -> review and policy checks
  -> merge approved desired state
  -> GitOps reconciliation
  -> service and security feedback
```

Each arrow has a decision or evidence point. A failed scanner blocks only when policy requires it and the job is configured correctly. An approved merge does not imply a healthy service. Successful reconciliation does not prove that the application behaves securely. Monitoring and incident response remain necessary after the controller reports the desired resources as applied.

:::predict A production change passes policy checks and is merged. The reconciler applies it, but errors rise only for requests handled by the new version. The deployment dashboard is green and a reviewer suspects unrelated traffic. What should the incident lead compare before expanding exposure?
Compare version-attributed request success, duration, and business outcomes over the same interval. Confirm candidate and stable populations are measured consistently. A green deployment dashboard establishes rollout status, not application correctness. Test the unrelated-traffic hypothesis against request labels and timing. Hold or reverse exposure under the release gate if the candidate is implicated, preserve evidence, and link the source change to the runtime response.
:::

:::warning Common pitfalls
- **Calling DevOps a tool choice.** A pipeline or controller supports practices; teams still need shared service ownership and useful feedback.
- **Moving all security review to the end.** Add appropriate checks during change development, then retain risk-based review for production exposure.
- **Treating a green pipeline as a security guarantee.** Confirm which scanners ran, what they cover, and how findings and exceptions are handled.
- **Letting CI write directly to production without a clear boundary.** Prefer a controlled promotion path and narrowly scoped credentials that match the operating model.
- **Promoting mutable image tags.** Record an immutable artifact identity so reviewers and incident responders know what was deployed.
- **Blindly reverting after an incident.** Consider vulnerability status, data migrations, and current security conditions before restoring an earlier revision.
:::

:::exam-lens Exam focus
- Relate collaboration, automation, and operational feedback to DevOps.
- Identify how security scans and policy checks can run during the software lifecycle.
- Distinguish testing and artifact creation in CI from delivery and reconciliation responsibilities.
- Explain why immutable artifacts and reviewed environment changes improve traceability.
- Choose recovery actions using service health and security context.
:::

## Summary

- DevOps combines delivery automation with shared responsibility for service outcomes.
- DevSecOps brings security checks and risk decisions into the development and operations lifecycle.
- GitOps can separate artifact creation from deployment by changing a reviewed desired-state repository.
- Scanner results require interpretation, coverage checks, and a documented exception process.
- Production telemetry and reconciliation status feed the next operational decision.
