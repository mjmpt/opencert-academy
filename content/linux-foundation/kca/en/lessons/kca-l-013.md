---
id: kca-l-013
exam: kca
objective_ids:
- kca-3.2
lang: en
title: Test policy behavior with the Kyverno CLI
summary: Build repeatable local tests that reveal how a policy handles representative Kubernetes resources before
  a cluster change.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/subprojects/kyverno-cli/
  title: Kyverno CLI
  checked: '2026-12-13'
  expect:
  - validate and test policy behavior to resources prior to adding them to a cluster
  - kyverno test
- url: https://kyverno.io/docs/guides/testing-policies/
  title: Testing Policies
  checked: '2026-12-13'
  expect:
  - test if a policy is behaving as expected
  - policies and resources always produce a predefined set of outcomes
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A healthcare platform team is adding a policy that requires every production Deployment to carry an owner label. A pull request adds three manifests, and the team wants to catch omissions before they reach admission in the shared cluster. The policy author needs tests that show both successful and unsuccessful cases, so a change to the rule cannot quietly weaken the control.
:::

## What you need to know

### Local tests provide feedback before admission

The Kyverno CLI can evaluate policy behavior against resource manifests without first submitting those resources to a cluster. This is useful in a pull request because the reviewer can see the effect of a policy on the proposed YAML before a deployment pipeline or API server acts on it. The CLI supports local policy and resource workflows, while its cluster mode is a separate choice for evaluating against a current Kubernetes context.

A local test answers a bounded question: given these policy files, these resource files, and this CLI version, what result does evaluation produce? It does not prove that the API server has the same installed policies, that a webhook is healthy, or that cluster-side dependencies are configured. Those are separate operational checks. Treating a local test as a complete admission simulation can leave a gap between repository behavior and cluster behavior.

### Two useful testing patterns

One pattern evaluates changing resources against a known set of policies. A team may have stable policies and many application repositories. In that case a pull request can test its new manifests against the platform policies and catch a deny or failed validation before merge.

A second pattern fixes both the policies and representative resources, then records expected outcomes in a test manifest. This is useful when a policy itself changes, when resource edge cases need protection, or when evaluating a future CLI or Kyverno version. The test data acts as an executable specification: the policy should allow the baseline Deployment, reject a missing owner, and continue to handle a non-production namespace according to the intended scope.

These approaches complement each other. Resource-against-policy evaluation is convenient for checking incoming manifests. A structured test suite is better for preserving policy behavior over time. A mature repository often uses both: broad manifest checks in CI and focused regression cases for the policy rules that carry the greatest operational risk.

### Keep inputs and expected results explicit

A useful test case identifies the policy, resource, and expected result clearly. Give test folders names that describe behavior, such as `require-owner-label`, rather than a ticket number that loses meaning later. Store policy and resource fixtures with the test definition so a reviewer can see what the CLI evaluated. When a resource is expected to fail, document the intended reason in the test name or nearby maintenance notes.

Expected results should represent deliberate behavior, not merely current output. If a test expected a failure yesterday and now passes, first decide whether the policy changed intentionally. Do not update the expected result automatically just to get a green pipeline. That would turn a useful regression signal into a record of whatever the code happens to do.

## How it works in practice

The platform team keeps the policy and examples in a repository with a small test suite:

```text
policies/
  require-owner.yaml
tests/
  require-owner-label/
    kyverno-test.yaml
    require-owner.yaml
    deployment-with-owner.yaml
    deployment-without-owner.yaml
```

The policy can require an owner label on Deployment objects. A compact illustrative rule is:

```yaml
apiVersion: kyverno.io/v1
kind: ClusterPolicy
metadata:
  name: require-owner
spec:
  validationFailureAction: Enforce
  rules:
  - name: owner-label
    match:
      any:
      - resources:
          kinds:
          - Deployment
    validate:
      message: "Set metadata.labels.owner before deployment."
      pattern:
        metadata:
          labels:
            owner: "?*"
```

The fixture with an owner label should be expected to pass. The fixture without it should be expected to fail validation. The team first checks the CLI version in the development image, then executes the structured suite from the repository root:

```sh
kyverno version
kyverno test tests/require-owner-label/
```

The exact fixtures use the versioned test-file structure described in the CLI documentation. Keep examples aligned with the Kyverno version used in the pipeline because available policy kinds and command behavior can evolve. If a command fails because the test file is malformed, fix the fixture rather than weakening the test expectation. If evaluation fails because the policy and resource do not match the test's assumptions, inspect the test result and the rule before changing the expected outcome.

In CI, the team can run policy tests for each pull request. The workflow checks out the same commit under review, installs a pinned CLI release, prints its version, evaluates new resources against policy files, and runs the predefined suite. Pinning makes a run reproducible and makes a version upgrade an explicit change that can be reviewed. A pipeline should fail when a required case has an unexpected result. The pull request then carries a specific signal for the author instead of waiting for a shared cluster deployment to find the defect.

A focused test matrix helps the reviewer understand coverage:

| Input case | Expected result | Why it belongs in the suite |
|---|---|---|
| Production Deployment has owner label | Pass | Confirms the normal compliant object remains usable |
| Production Deployment lacks owner label | Fail | Confirms the control catches the targeted omission |
| Service has no owner label | Not evaluated by this rule | Confirms the rule's resource scope stays narrow |
| Non-production Deployment lacks label | Depends on stated policy scope | Prevents accidental assumptions about namespace coverage |

The last row must match the actual policy design. If all namespaces are in scope, then the expected behavior should be failure. If the policy deliberately targets production only, its match conditions must encode that boundary and the test should verify it. Tests should make scope visible because a policy that is correct for one object kind or namespace may be too broad or too narrow elsewhere.

For pull request checks against changing manifests, teams may also use `kyverno apply` with local policy and resource paths. That is a different command path from `kyverno test`: apply evaluates policies against resources, while test runs a set of declared test cases. Choose the command that fits the question being asked. Avoid adding `--cluster` when the purpose is to keep the check local and independent of cluster credentials. A cluster test can be appropriate for a separate, controlled integration stage, but its context and permissions must be intentional.

:::predict A policy regression suite becomes green after a test expectation is changed from fail to pass. Evidence: the fixture still lacks the required `owner` label, the policy diff only changes its message text, and no scope change was intended. Should the reviewer accept the new expected result?

No. The fixture still represents the prohibited missing-label case, and the policy change shown only alters the message. The expectation change would hide a behavior regression or an unrelated test wiring problem. Restore the intended failing expectation, then inspect the test mapping, policy path, and CLI output to find why the case is now passing. Confirm that the test actually loads the expected policy and resource and that the case is not excluded by a changed match condition. Update an expected result only after the policy intent itself has been reviewed and deliberately changed. Keep the before-and-after evidence in the pull request.
:::

```oca-lab
{
  "id": "kca-013-decision",
  "type": "branch",
  "title": "Protect the regression expectation",
  "prompt": "Use the fixture and policy diff to decide whether the test expectation should change.",
  "start": "fixture",
  "nodes": {
    "fixture": {
      "prompt": "Use the fixture and policy diff to decide whether the test expectation should change. Evidence: A policy regression suite becomes green after a test expectation is changed from fail to pass. Evidence: the fixture still lacks the required `owner` label, the policy diff only changes its message text, and no scope change was intended. Should the reviewer accept the new expected result?",
      "choices": [
        {
          "label": "Accept the passing expectation because the suite is green and rerun it later.",
          "verdict": "avoid",
          "outcome": "A green status replaces an intent check",
          "explain": "The test result conflicts with the fixture and policy intent. Rerunning without diagnosis does not explain the behavior change."
        },
        {
          "label": "Keep the expected failure and inspect test-to-policy wiring and match scope because the fixture still lacks the required label.",
          "next": "expectation_check",
          "verdict": "best",
          "outcome": "The regression signal remains meaningful",
          "explain": "The policy diff changes only the message. The fixture still exercises the missing-label condition, so changing the result would hide a discrepancy."
        }
      ]
    },
    "expectation_check": {
      "prompt": "The test loads the intended policy and fixture. What should happen next?",
      "choices": [
        {
          "label": "Change the policy to reject every Deployment so the fixture fails again.",
          "verdict": "avoid",
          "outcome": "Unrelated compliant workloads would be rejected",
          "explain": "Broadening policy behavior to satisfy a test introduces a new operational risk. Fix test wiring or the actual scoped rule based on evidence."
        },
        {
          "label": "Inspect the test definition, loaded policy path, and match conditions, then rerun the case with its original fail expectation.",
          "verdict": "best",
          "outcome": "The unexpected pass is traced while preserving intent",
          "explain": "These checks determine whether the suite evaluated the intended policy and resource without weakening the assertion."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Testing only the compliant resource.** Include a negative case so the suite proves that the rule detects the missing control.
- **Treating a local result as proof of cluster admission behavior.** Verify installed policy, webhook health, and cluster configuration through separate operational checks.
- **Changing expected results to silence a failing check.** Review the policy intent and resource fixture first, then update the expectation only when the intended behavior changed.
- **Running an unpinned CLI in continuous integration.** Pin the release and make upgrades deliberate so a new binary does not silently alter feedback.
- **Using ambiguous fixture names.** Name cases after the behavior under test so maintainers can understand coverage without reconstructing the original ticket.
- **Confusing `apply` and `test`.** Use `apply` for policy evaluation against resources and `test` for declared test cases with expected outcomes.
:::

:::exam-lens Exam focus
- Explain how the Kyverno CLI tests policy behavior before resources reach a cluster.
- Distinguish testing changing resources against known policies from regression tests with fixed expected results.
- Identify the boundary between local evaluation and live cluster admission.
- Select a test approach that makes policy intent and expected outcomes reviewable.
- Recognize why CI should use a controlled CLI version and fail on unexpected test results.
:::

## Summary

- The Kyverno CLI can evaluate policy behavior against resources before cluster submission.
- Local evaluation does not establish that cluster admission components are healthy or configured identically.
- A test suite should preserve representative pass and fail behavior as policy code changes.
- CI can run manifest checks and declared test cases on each pull request.
- Pinning the CLI makes its version an explicit part of a reproducible test run.
- Expected outcomes should change only after policy intent has been reviewed.
