---
id: cnpe-l-012
exam: cnpe
objective_ids:
- cnpe-2.1
lang: en
title: Drift, diff noise, and safe reconciliation
summary: Separate meaningful drift from expected Kubernetes mutation and use narrowly scoped remedies before reconciling
  production workloads.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/diffing/
  title: Diff Customization
  checked: '2026-12-13'
  expect:
  - Diff Customization
  - Diff Customization
  - Diff Customization
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/sync-options/
  title: Sync Options (Argo CD)
  checked: '2026-12-13'
  expect:
  - customize some aspects of how it syncs
  - Prune=confirm
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

## Scenario

A media company sees its production application reported as out of sync minutes after each successful deployment. The Deployment's replica field changes when autoscaling reacts to load, and a mutating admission webhook adds a security context default. The release team is considering ignoring all differences to clear the dashboard. The platform engineer must identify which fields are owned by other controllers and preserve visibility into real configuration drift.

## What you need to know

### What a diff represents

A GitOps diff compares rendered desired objects with the live Kubernetes objects visible to the controller. A difference can indicate an unapplied Git change, a manual edit, API defaulting, a controller-managed field, a conversion issue, or a nondeterministic renderer. The status is a signal to investigate, not proof that someone changed production maliciously. Likewise, a clean diff does not prove that the configured value is operationally correct.

Kubernetes objects have desired fields and observed status. Controllers update status as they work. Other controllers can also modify portions of object specification. An autoscaler may write Deployment scale, a mutating admission webhook may add or alter fields at request time, and an operator may maintain custom resources. Identify the actor and field before deciding whether Git should own it.

Rendering should be deterministic for a fixed source revision and inputs. A chart function that generates random values can create a new desired object on each render. Unstable map ordering or inconsistent tool versions can also produce noisy diffs. Pin tool versions where appropriate, avoid random generation in continuously rendered configuration, and compare the rendered output from the controller's actual configuration rather than a developer's unrelated local setup.

### Safe diff customization

Argo CD supports ignoring specific differences for a resource or at system scope. A narrow JSON pointer or JQ expression can declare that an external manager owns a field. Manager-based ignores can target fields associated with entries in Kubernetes `managedFields`. Each ignore rule reduces the controller's ability to detect changes to that field. A broad wildcard rule can hide security settings, image changes, or replica drift across many objects.

Ignore rules should document the owner, reason, and review date. Prefer fixing the source of a recurring mismatch when possible. If the manifest includes an unsupported field that the API drops, correct the manifest. If an admission webhook intentionally mutates a field, confirm the mutator's policy and scope. If an autoscaler owns replicas, ensure the desired configuration does not continuously fight that controller. Then configure only the expected field difference.

There is a distinction between ignoring a diff and respecting that ignore during apply. Depending on sync options, a field ignored for comparison could still be applied from Git during synchronization. Check the relevant Argo CD behavior and version before assuming the ignore rule transfers ownership. Test the exact policy in a nonproduction application.

### Drift response

For an unexpected difference, preserve evidence first. Record application, resource kind, namespace, name, Git revision, live value, and relevant Kubernetes managed-field managers. Check audit events and change records when available. Determine whether the diff is a result of a normal controller, an authorized emergency change, or an unauthorized modification. A rushed sync can erase evidence or worsen the incident.

After classification, choose a controlled action. For legitimate external ownership, document and narrowly exclude that field from comparison or apply behavior. For an approved persistent change, update Git through review. For a temporary incident edit, record the expiry and restore or codify it at the agreed point. For suspicious drift, follow the security response process and preserve logs before reconciliation. Reconcile only after the desired and observed values are understood.

## How it works in practice

The media team's Deployment uses a HorizontalPodAutoscaler. The team confirms that the scale subresource is expected to change outside Git. It checks the Deployment's managed fields and Argo CD diff to verify that the changing value is only `spec.replicas`. It then narrows desired-state ownership and tests the behavior while changing load in staging. The security context remains visible in the diff and is not included in the ignore rule.

A resource-specific comparison rule might be:

```yaml
spec:
  ignoreDifferences:
    - group: apps
      kind: Deployment
      name: media-api
      namespace: production
      jsonPointers:
        - /spec/replicas
```

This example suppresses comparison of one field for one named Deployment. It does not authorize an arbitrary change to its image or security context. Review the sync policy and field-management behavior separately. If the controller still applies the Git replica value during sync, configure supported behavior that respects the ignore or remove that ownership conflict through the correct resource design.

Next, the team investigates the added security context. The admission webhook is approved and injects a required setting. Engineers confirm the exact field and webhook owner, then decide whether the field should be present in source as well. If it is intentionally injected, the team writes a narrow ignore rule with an explanation and tests that a change to adjacent security fields still appears in the diff. They do not suppress every difference on the Pod template.

Finally, they verify determinism by rendering the same revision twice with the same tool versions and inputs. The output is identical. If the controller still reports drift, they compare its rendered manifest and live object, check API defaulting, and investigate any unknown fields. They keep the alert active for meaningful differences and add an operational note describing the expected controller-owned values.

### Comparison

| Difference cause | Evidence to inspect | Safer response |
|---|---|---|
| Manual edit | Audit event, live field, ticket | Codify, restore, or investigate before sync |
| Autoscaler update | HPA status and managed field ownership | Let autoscaler own scale and narrow Git ownership |
| Admission mutation | Webhook configuration and resulting object | Confirm policy, then model or narrowly ignore mutation |
| Nondeterministic render | Repeated render outputs and tool versions | Make rendering stable before changing diff policy |
| Invalid manifest field | API response and desired/live schema | Correct the source rather than hiding the symptom |

## Common pitfalls

- **Ignoring every difference to silence alerts.** Suppress only known, justified fields.
- **Confusing status with specification.** Identify the exact object path that differs.
- **Assuming a diff ignore changes apply ownership.** Verify sync behavior for the installed version.
- **Fixing a live value without updating Git.** Later reconciliation can restore the old declaration.
- **Syncing before collecting evidence.** Preserve values and audit context during incident triage.
- **Using a local render as definitive proof.** Match controller versions, inputs, and source revision.

## Exam focus

- Classify causes of persistent out-of-sync status.
- Identify field ownership conflicts between GitOps, autoscalers, and admission controllers.
- Choose a narrow diff rule and explain its visibility tradeoff.
- Sequence drift investigation before remediation.

## Summary

- A diff can reflect meaningful drift or expected controller mutation.
- Determine the exact field and manager before changing policy.
- Keep ignore rules narrow, documented, and tested against neighboring fields.
- Preserve incident evidence before applying a reconciliation action.
- Stable rendering and clear ownership reduce noisy status and unsafe changes.
