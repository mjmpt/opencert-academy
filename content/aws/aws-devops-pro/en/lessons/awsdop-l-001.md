---
id: awsdop-l-001
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-1-1
lang: en
title: Design a pipeline around controlled source changes
summary: Connect versioned source, build actions, and environment stages into a repeatable delivery path.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain1.html
  title: 'Content Domain 1: SDLC Automation'
  checked: '2026-12-13'
  expect:
  - Implement CI/CD pipelines
  - Using version control to integrate pipelines with application environments
- url: https://docs.aws.amazon.com/codepipeline/latest/userguide/pipeline-types.html
  title: Pipeline types
  checked: '2026-12-13'
  expect:
  - V2 type pipelines have the same structure as a V1 type
  - additional parameters for release safety and trigger configuration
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
A regional insurance company releases a claims API from a shared repository. Developers currently build from laptops and copy packages into separate test and production accounts. A production patch once bypassed review, and the team cannot tell which source revision created the running package. The platform lead needs a pipeline that makes source revision, build output, and environment promotion traceable.
:::

## What you need to know

### Source and pipeline stages

A continuous integration and continuous delivery pipeline automates a controlled sequence from a source change to a running release. In AWS CodePipeline, a pipeline contains stages and actions. A source action obtains a revision, a build action can compile and test it, and deployment actions update target environments. Stages express gates or sequential work. Actions within a stage may run in parallel when their inputs and dependencies allow it. This structure is useful because teams can see where a revision is waiting or failing instead of relying on an operator's memory.

The repository is the durable record of application changes. A pipeline should identify a specific source provider, repository, branch or other source selector, and trigger behavior. A trigger starts execution; it does not itself establish that the change is safe. Protect the main branch with review and required checks, and give the pipeline access only to the source it needs. Keep build definitions with application code when practical so changes to compilation and tests receive the same review as code. A release must be attributable to a commit or immutable source revision, not just a branch name that moves over time.

CodePipeline artifacts connect actions. A source action produces an artifact that later actions consume. Build actions can produce a new artifact, for example a tested deployment bundle or container image reference. An artifact is not the same as source code: it is the output that downstream actions use. Preserve provenance in build metadata, such as the source revision and build identifier, so incident responders can link a running version back to its source and build record.

### Environment progression and control

A simple pipeline often moves through development, test, and production stages. The exact accounts and deployment services depend on the organization. Separate environments when access, data sensitivity, blast radius, or ownership requires a boundary. A test stage can deploy the artifact to a representative environment and collect validation results. A production action can require an approval or a policy gate where human review is part of the change process. Approval should evaluate the release evidence and change risk, rather than merely confirm that someone clicked a button.

CodePipeline V1 and V2 have different capabilities and pricing characteristics. AWS describes V2 as adding parameters for release safety and trigger configuration while keeping the same general pipeline structure. Choose based on needed features and cost model, not because a larger version number automatically makes a pipeline safer. Confirm that chosen trigger and stage settings match branch practices. A pipeline with broad triggers and privileged production roles can automate mistakes just as quickly as good changes.

| Design choice | Useful when | Control to preserve |
|---|---|---|
| One pipeline for several environments | The application follows one release path | Restrict each action to its intended environment |
| Separate pipelines by environment | Ownership or access boundaries differ | Pass a versioned artifact and record promotion evidence |
| Parallel validation actions | Independent checks can run on one revision | Require all mandatory results before promotion |
| Manual approval stage | Risk requires a human decision | Show revision, test outcome, and target clearly |

## How it works in practice

Assume the API repository uses a protected `main` branch. A pull request pipeline runs unit tests and static checks against the proposed revision. After merge, a release pipeline starts from the merged commit, builds once, and publishes an artifact. Development and staging actions deploy that same artifact. A production action then promotes the tested output after its required gate. This pattern avoids rebuilding different bytes for each environment, which would weaken the claim that production received the tested package.

Before enabling the pipeline, document the release identity and action boundaries. Give the CodePipeline service role permission to start its configured actions and read or write its artifact store. Give a build project's service role the permissions its build commands actually need. Deployment permissions should be scoped to target resources and environment. Avoid using a developer's personal credentials or a static access key embedded in a script. If a team uses multiple AWS accounts, establish explicit cross-account roles and artifact access rather than assuming a role in one account automatically grants access elsewhere.

During a failed execution, inspect the source revision first, then the action input and output artifacts, service role permissions, and the failing action's logs. A pipeline stage marked successful only proves the configured action reported success. It does not prove that the application meets a business requirement if the tests omit that requirement. Add checks for the failure modes that matter, such as API contract tests, deployment health, or a smoke request against the staged service. Preserve the logs and revision identifier needed for diagnosis.

The pipeline owner should also distinguish a pipeline execution from a release approval. A successful build may be eligible for a later deployment, but the environment owner still needs enough evidence to judge risk. Keep the validation result associated with the artifact and revision, and make the target environment explicit in the action configuration. If a team uses a change calendar, connect the approval to the planned window and service owner. Do not rely on an email subject or informal chat message as the only record of why a production action was authorized. The execution history should help an auditor reconstruct what happened without requiring access to an engineer's personal workstation.

For a change to pipeline definition, review permissions and trigger scope alongside the YAML or JSON structure. A change that adds a production action has operational consequences even if application code is untouched. Use change review for pipeline configuration, and test a new path in a lower-risk environment. Record who owns the pipeline, which branch it trusts, what artifact it promotes, and the rollback procedure. This documentation helps another operator respond during an incident without guessing how a release was assembled.

### A controlled promotion record

The claims API team receives revision `8f31c2a` after review. Its pull request checks pass, so the release pipeline builds one package and records the commit and build identifier. The test action deploys that package to staging and runs a contract check against the claims API. The production stage consumes the same artifact rather than rebuilding from the branch. Before approval, the reviewer checks the target account, change window, test result, and deployment role. If the deployment fails its health check, the operator can identify the exact artifact and return to the last approved release. The evidence connects source, build, test, and promotion without relying on a moving branch name.

:::predict Evidence: A pull request changes the build definition and widens a production deployment action. The source revision is reviewed, but the pipeline configuration has not been exercised in a lower environment. Should the release proceed directly to production?
No. Run the changed pipeline path against a lower-risk target, inspect its action permissions and trigger scope, and promote only after the tested artifact and revision are recorded.
:::

:::warning Common pitfalls
- **Building separately in each account.** The outputs can differ. Build once, then promote the identified artifact where feasible.
- **Treating a branch name as an immutable release identity.** Branches move. Record the source revision and build identifier.
- **Giving the pipeline broad administrator permissions.** Scope service roles to actions, artifacts, and target resources that the pipeline requires.
- **Adding a manual approval without useful context.** Present the change, target, validation, and revision so approval is informed.
- **Assuming successful actions guarantee service health.** Define meaningful tests and post-deployment checks for the application.
:::

:::exam-lens Exam focus
- Trace the source revision through source, build, and deployment actions.
- Choose stage boundaries that match environment and access requirements.
- Distinguish pipeline structure from trigger and release-safety configuration.
- Identify the role and artifact permissions needed for each action.
:::

## Summary

- A pipeline makes source, build, and deployment steps repeatable and observable.
- Artifact provenance links a deployed release to its source revision and build.
- Environment stages should reflect risk, ownership, and access boundaries.
- V1 and V2 pipeline types differ in supported features and pricing characteristics.
- Review pipeline changes with the same care as application changes.
