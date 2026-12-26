---
id: cgoa-l-019
exam: gitops-cgoa
objective_ids:
- gitops-cgoa-related-practices-4
lang: en
title: Separate build validation from deployment reconciliation
summary: Assign CI and CD clear responsibilities so a reviewed artifact reaches a cluster through a controlled GitOps
  workflow.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Software agents automatically pull the desired state declarations from the source
  - Software agents continuously observe actual system state
- url: https://argo-cd.readthedocs.io/en/stable/
  title: Argo CD overview
  checked: '2026-12-13'
  expect:
  - Declarative GitOps CD for Kubernetes
- url: https://fluxcd.io/flux/
  title: Flux documentation
  checked: '2026-12-13'
  expect:
  - Kustomize Controller
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CGOA outline checked 2026-12-13
---

:::brief Scenario
A regional healthcare software team must ship a patch before a scheduled maintenance window. Its CI job compiles the service, runs tests, scans the image, and publishes it. A developer proposes adding cluster credentials to that job so it can also run deployment commands. The platform team needs a safer division of work that preserves fast feedback while ensuring production changes remain reviewable and recoverable.
:::

## What you need to know

### CI answers whether a change is fit to propose

Continuous integration (CI) brings code changes together and checks them repeatedly. A CI pipeline commonly compiles source, runs unit and integration tests, checks dependencies, builds an image, and publishes that image to a registry. These are examples of team practice, not a required GitOps product feature. The important boundary is that CI evaluates and produces candidate artifacts. It should report evidence against a source revision, such as a commit identifier and an image digest.

Successful CI does not itself mean that production should change. A passing test suite cannot decide whether a change is approved for a particular environment, whether a maintenance window is open, or whether the relevant production configuration has been reviewed. Those decisions need an explicit release policy. Keeping CI outputs immutable or addressed by digest also helps later stages select exactly the artifact that passed checks rather than rebuilding from a moving tag.

### CD describes delivery and deployment

Continuous delivery means the software and its deployment configuration remain ready for release through an automated, controlled process. A person or policy can still decide when production receives a change. Continuous deployment is a stronger operating choice: every change that passes the release controls is deployed automatically. Teams use “CD” for both meanings, so be precise about the actual control in a scenario.

In GitOps, a delivery controller can observe an approved desired state in a versioned source and reconcile the target system toward it. OpenGitOps describes agents that automatically pull desired-state declarations and continuously observe actual state. This changes where deployment authority resides. CI can update an image reference in a configuration repository after validation, but a reconciler applies the approved configuration from its own environment. The CI worker need not receive production cluster credentials.

The repository is a source of desired configuration, not necessarily the binary artifact store. A commit might change `image: registry.example.invalid/payments@sha256:...` in an environment directory. A pull request review can validate the intended image, rollout parameters, and environment. After merge, the in-cluster or external reconciler detects that revision and applies it according to its policy. The cluster then reports whether resources became healthy.

### The boundary is about responsibility, not tool names

Some teams use one platform to run CI and another to reconcile deployments. Others integrate them. Either arrangement can be sound if each step has a clear responsibility and credentials are limited. The exam distinction is functional: CI validates and creates artifacts; CD makes an approved release available to an environment; GitOps reconciliation continually compares actual state with declared state and acts to close the gap.

CI may open a configuration change automatically. That is not equivalent to directly changing production. A human or an automated policy can review and merge that proposal. Once merged, the reconciler sees desired state. Conversely, a workflow that runs `kubectl apply` from a build worker after tests pass is push-style deployment automation. It may be useful in some systems, but it is not the same pull-and-reconcile model described by GitOps principles.

Security and audit needs shape the boundary. A build worker often processes untrusted code from branches or pull requests. Giving every such job cluster credentials expands the impact of a compromised dependency or workflow. A reconciler can instead use narrowly scoped permissions in the destination environment. Protect source branches, restrict who can change production configuration, and ensure the identity that merges configuration is distinct from the ability to bypass review.

### Comparison of responsibilities

| Activity | CI pipeline | CD or GitOps delivery | Operational evidence |
|---|---|---|---|
| Test source and build image | Primary responsibility | Consumes the resulting image | Test report and image digest |
| Decide intended environment version | May propose a change | Reviews or promotes desired configuration | Reviewed commit and approval record |
| Apply resources repeatedly | Not normally the CI worker's role | Reconciler acts on declared state | Sync status and workload health |
| Respond to live drift | Reports may reveal a problem | Reconciler compares and may correct it | Drift event and remediation record |

The table describes a common split, not a universal product architecture. A pipeline can invoke other systems, and a CD product can include build functions. Identify what the component does in the described workflow instead of inferring its role from its name.

## How it works in practice

The healthcare team has a service image and a production configuration repository. The following sequence keeps the tested artifact and the production intent connected:

1. A developer submits source code. CI runs tests and security checks, then publishes an image using a content digest.
2. The pipeline proposes a configuration change that references that digest. The proposal records the source revision and build result.
3. A reviewer checks the target environment, change ticket, rollout settings, and test evidence. A protected merge records the authorized desired state.
4. The cluster reconciler reads the approved repository revision. It applies the declared workload configuration and reports synchronization or health conditions.
5. The on-call operator checks both the controller status and application health. A successful reconciliation is not by itself proof that the service works for users.

An illustrative configuration change could be:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: payments
  namespace: production
spec:
  template:
    spec:
      containers:
      - name: api
        image: registry.example.invalid/payments@sha256:0123456789abcdef
```

The digest above is illustrative and not a usable release. In real work, CI records the digest it actually pushed. The configuration change should refer to that exact value. A mutable tag such as `stable` can be convenient, but it makes it harder to prove which image a reviewed change intended. If the team uses tags, its automation should establish how tags are resolved and how the resulting artifact is recorded.

Before enabling automated reconciliation, the platform team checks repository access and controller permissions. The production controller should only read its intended configuration path and modify the resources it owns. The repository should not store plaintext credentials. If the change is not approved, it remains a proposal and the deployed state does not advance. If reconciliation fails, operators inspect controller conditions and cluster events rather than rerunning the build blindly.

For rollback, an authorized change restores a previously accepted image reference or configuration revision. The reconciler then converges toward that declared version. Rolling back source code alone may not undo a database migration or external side effect, so teams document compatibility and recovery steps separately. Git history supplies a record of declared intent; application telemetry supplies evidence about service behavior.

:::predict CI passed and published an image digest. The environment controller has the current source revision but reports that its identity cannot update a resource; a developer suspects image corruption. Which evidence separates these explanations, and what should happen next?
The current source revision rules out a stale checkout, while an authorization denial directly supports the permissions hypothesis. A successful build and immutable digest make image corruption less likely, but do not prove runtime startup. Inspect the denied resource, controller identity, namespace scope, and access changes. Restore only required permission through the environment owner, then let reconciliation retry. After apply, inspect pod events and readiness to assess the image independently. Keep build workers away from broad cluster credentials.
:::

```oca-lab
{
  "id": "gitops-cgoa-019-pipeline-branch",
  "type": "branch",
  "title": "Trace a blocked artifact promotion",
  "prompt": "Follow evidence across build, environment configuration, reconciliation, and runtime health.",
  "start": "failure",
  "nodes": {
    "failure": {
      "prompt": "CI passed and published a digest. The reviewed environment change references it. Controller sees the merged revision but reports a denied Deployment update. A developer proposes cluster-admin for the build runner. What next?",
      "choices": [
        {
          "label": "Grant CI cluster-admin and rerun the build so it can push the Deployment.",
          "verdict": "avoid",
          "outcome": "The delivery boundary is bypassed.",
          "explain": "CI passed and the environment controller identified the blocker. Broad access hides the issue and increases impact."
        },
        {
          "label": "Inspect the denied operation, controller identity, target namespace, and access change; have the environment owner restore narrow required permission.",
          "next": "runtime",
          "verdict": "best",
          "outcome": "The failure is investigated at the evidenced stage.",
          "explain": "The controller has current source and its event identifies authorization. Fix scoped access rather than expanding build credentials."
        }
      ]
    },
    "runtime": {
      "prompt": "The owner restores scoped permission and reconciliation applies the change, but the pod reports an image pull failure naming an unavailable digest. What now?",
      "choices": [
        {
          "label": "Compare the exact environment digest with registry publication and pull events; correct the source reference or restore the artifact through the approved pipeline.",
          "verdict": "best",
          "outcome": "The remaining failure is isolated to artifact identity or availability.",
          "explain": "Authorization is resolved and resource applied. The pull event points to artifact delivery. Verify immutable identity before changing source. "
        },
        {
          "label": "Increase controller permissions again and repeatedly restart the pod.",
          "verdict": "avoid",
          "outcome": "Retries cannot make an unavailable artifact appear.",
          "explain": "This is no longer an API authorization error. Correct artifact publication or reviewed reference, then verify readiness."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a green build as production approval.** Tests establish evidence about the artifact, while environment approval is a separate control.
- **Giving branch builds broad cluster credentials.** Use a controlled reconciliation identity with narrowly scoped permissions.
- **Rebuilding an image during promotion.** Promote the artifact that passed checks and record its digest.
- **Calling every automated release continuous deployment.** Check whether a human or policy still gates production.
- **Assuming successful sync means the service is healthy.** Check readiness, logs, metrics, and user-facing behavior.
- **Reverting only the application image.** Confirm database and external changes can safely follow the rollback.
:::

:::exam-lens Exam focus
- Distinguish source validation and artifact creation from deployment into an environment.
- Recognize that delivery can include a deliberate approval gate, while continuous deployment removes that release decision after controls pass.
- Explain how a GitOps reconciler pulls approved configuration and applies desired state.
- Identify why separating build credentials from environment permissions reduces operational risk.
:::

## Summary

- CI provides repeatable evidence about source and produces a candidate artifact.
- CD makes a release available to an environment under the team's release policy.
- GitOps places desired configuration in a versioned source and uses a reconciler to apply it.
- An automated configuration proposal is different from a direct production mutation.
- Operators verify both reconciliation status and service health after a change.
