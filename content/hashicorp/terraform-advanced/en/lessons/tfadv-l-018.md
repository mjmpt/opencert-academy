---
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2d
lang: en
title: Control ordering and replacement with lifecycle meta-arguments
summary: Use explicit dependencies and lifecycle rules only when resource relationships
  require them, then verify their effects in the plan.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/depends_on
  title: depends_on meta-argument reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - The depends_on meta-argument instructs Terraform
  - instructs Terraform to complete all actions on the dependency object
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle
  title: lifecycle meta-argument reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Use the create_before_destroy rule
  - When prevent_destroy is set to true
- url: https://developer.hashicorp.com/terraform/language/meta-arguments
  title: Meta-arguments overview (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Meta-arguments are a class of arguments built into the Terraform configuration
    language
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: tfadv-l-018
---

:::brief Scenario
A media company is moving a public API to a new TLS certificate and listener configuration. The certificate object can be created independently, but the listener must not update until a separate access policy exists. The team also wants the replacement certificate ready before retiring the old one, while keeping accidental destruction of a production database visible as a hard failure.
:::

## What you need to know

### Terraform builds a dependency graph

Terraform derives dependencies from references. If a listener argument refers to a certificate resource attribute, Terraform knows the listener depends on that certificate. It can order operations while retaining parallelism for unrelated resources. This implicit dependency is usually the clearest expression of the relationship because the data flow explains why the ordering exists.

Some relationships do not appear in expressions. A system may require a policy attachment to complete before a listener is usable, even though no policy attribute is assigned to the listener. In that case, `depends_on` declares an explicit dependency. Terraform completes all actions on the dependency object, including reads, before actions on the declaring object. The dependency list should be as narrow as possible. A broad module dependency can delay many operations and make plans harder to understand.

Ordering does not guarantee application readiness. Terraform can wait until the provider reports that an API operation completed, but that does not necessarily mean an external service is healthy or reachable. Use provider-supported readiness controls or a separate operational health check where the service requires one. Avoid using `depends_on` as a general retry mechanism.

### Lifecycle rules change action constraints

The `lifecycle` block includes rules such as `create_before_destroy`, `prevent_destroy`, and `ignore_changes`. They alter how Terraform handles changes or plans. They are resource configuration rules, not provider settings, and should be justified by the remote object's behavior and the operational requirement.

When a provider indicates that a changed argument requires replacement, Terraform normally destroys the old object and creates a replacement. `create_before_destroy = true` requests the reverse order. It is useful when downtime would be costly and the remote platform allows both objects to exist at once. It can fail or cause conflicts when names must be unique, quotas are tight, or dependent resources cannot be attached to both versions. Terraform propagates this behavior to dependencies as required by the graph, and it records the behavior in state. Verify the whole dependency chain rather than assuming the rule affects only one line.

`prevent_destroy = true` rejects a plan that would destroy the object while the rule remains in configuration. It can guard against destructive changes to a database or archive, but it does not prevent destruction after the resource configuration itself is removed. Therefore it is not a permanent lock or backup. It can also block intentional replacement and `terraform destroy`. Use it selectively and maintain a documented procedure for legitimate lifecycle changes.

`ignore_changes` tells Terraform to disregard selected attribute differences during update planning. It is useful when another system is explicitly responsible for maintaining those attributes. It is risky when applied broadly because the plan can stop surfacing drift the Terraform owner needs to see. Do not use it to silence unexplained diffs. Identify the external owner, the exact attributes, and the reconciliation boundary first.

### Match the meta-argument to the actual need

Use an expression reference when one resource consumes another resource's output. Add `depends_on` only for a real dependency that Terraform cannot infer. Use `create_before_destroy` only when overlap is supported and the replacement order matters. Use `prevent_destroy` to make specific destructive plans fail while the protected block remains present. Use `ignore_changes` only for intentionally shared ownership of defined attributes.

These rules can interact. Explicit dependencies can reduce concurrency. Lifecycle settings may propagate along dependencies or make a plan impossible. A prevented destroy can cause a replacement plan to fail. The correct result is not always to add more meta-arguments. Often the safer solution is to adjust naming, split a migration into stages, or coordinate an external change window.

## How it works in practice

The API platform uses a certificate resource, an access policy resource, and a listener resource. The following provider-neutral example shows the Terraform relationship. The resource names and fields are illustrative; confirm exact fields in the selected provider documentation before using a real provider configuration.

```hcl
resource "example_certificate" "api_next" {
  name       = "api-2027"
  public_key = var.api_public_key

  lifecycle {
    create_before_destroy = true
  }
}

resource "example_access_policy" "listener" {
  name = "api-listener-policy"
}

resource "example_listener" "public_api" {
  certificate_id = example_certificate.api_next.id
  policy_name    = example_access_policy.listener.name

  depends_on = [example_access_policy.listener]
}

resource "example_database" "production" {
  name = "media-prod"

  lifecycle {
    prevent_destroy = true
  }
}
```

The certificate ID reference already creates an implicit dependency from the listener to the certificate. The explicit policy dependency documents a service ordering requirement. In this example, `policy_name` also references the policy, so `depends_on` is redundant for Terraform's graph. That redundancy is intentional for the demonstration; in production, prefer the direct reference and remove the explicit argument unless there is an additional hidden dependency that the reference does not express. Redundant dependencies are noise.

Suppose the provider marks a certificate field as requiring replacement. With `create_before_destroy`, inspect the plan for creation of the replacement before destruction of the current object. Confirm the platform accepts two certificate objects with the same logical role, and that listener attachment can switch safely. If object names are unique, use a versioned name such as `api-2027` and perform a controlled cutover. The lifecycle rule cannot invent a collision-free name.

The production runbook should capture the chosen workspace, configuration revision, variables, and plan. Review the dependency graph and action ordering. For a database replacement, `prevent_destroy` should make the unsafe plan fail while the block remains. If the database is intentionally retired, first use the approved staged process, update configuration and safeguards deliberately, and confirm backup retention independently. A lifecycle guard does not replace backup verification or a second reviewer.

| Requirement | Meta-argument or method | What it changes | Operational check |
|---|---|---|---|
| Attribute value comes from another resource | Direct reference | Terraform infers dependency | Confirm the referenced value is the right one |
| Ordering exists outside the data flow | `depends_on` | Adds graph ordering | Keep scope narrow and document why |
| Replacement needs overlap | `create_before_destroy` | Creates replacement first | Check unique names, quotas, and downstream attachment |
| Accidental deletion must stop | `prevent_destroy` | Rejects destroy plans while block remains | Ensure removal of the block is also reviewed |
| Another owner maintains exact fields | `ignore_changes` | Suppresses diffs for selected fields | Name the owner and avoid broad suppression |

Run a plan after each lifecycle change. Compare the planned action sequence with the intended change window. If the plan fails because the safeguard correctly blocks a replacement, treat that as a design signal. Decide whether to retain protection, split the migration, or approve a documented exception. Do not silently remove the lifecycle setting simply to make the pipeline green.

### Outage review: ordering must reflect a real dependency

During outage review INC-298, an application endpoint became available before a separately managed access rule was ready. The endpoint output references the application resource, but the access rule is managed by another resource and is not referenced in the output expression. Operators observed a short period where automation consumed an endpoint that was not reachable. A proposal adds `depends_on` to the output. The team checks the graph and confirms the rule must complete before the endpoint is published. This is a hidden ordering dependency, so the additional edge expresses a real readiness requirement.

The review also finds `create_before_destroy` on a resource whose provider cannot have two objects with the same unique name. The setting does not guarantee a safe replacement when the remote service rejects the temporary duplicate. The team removes that assumption and plans a controlled replacement using an available name transition. It does not add `prevent_destroy` as a permanent answer because that can block legitimate replacement or removal and does not replace change control. The plan is inspected for create and destroy ordering and compared with the service's uniqueness constraint.

Lifecycle settings influence how Terraform plans and orders actions, but they do not override remote service rules. `depends_on` can model an ordering relationship Terraform cannot infer from references. `create_before_destroy` is useful only when coexistence is possible and the resulting order meets the service constraints. `prevent_destroy` can guard against accidental destruction while the resource remains configured, but removing the resource block also removes that protection. Treat each setting as a specific statement about behavior and test it against a representative plan.

:::predict INC-298 shows that an endpoint output references the application, while a separate access rule has no expression reference and must be ready first. What dependency is justified?
Add an explicit dependency on the access rule to the endpoint output because the required ordering is hidden from the output expression. Confirm the plan places the rule before the output is considered ready. The existing application reference already supplies its own dependency and does not express access-rule readiness.
:::

:::warning Common pitfalls
- **Adding broad `depends_on` to force a desired order.** Use value references where possible and keep explicit dependencies narrow.
- **Assuming dependency completion means service health.** Add a real readiness check when API completion is insufficient.
- **Enabling create-before-destroy without checking naming rules.** Confirm both generations can coexist and update downstream attachments safely.
- **Treating prevent-destroy as a permanent lock.** Removing the resource block removes that protection from the configuration.
- **Using ignore-changes to hide unexplained drift.** Limit it to attributes with a documented external owner.
:::

:::exam-lens Exam focus
- Distinguish inferred dependencies from dependencies declared with `depends_on`.
- Explain that explicit dependencies include dependency read operations and may reduce parallelism.
- Predict replacement ordering under `create_before_destroy` and check for overlap constraints.
- Understand when `prevent_destroy` blocks plans and what happens if the resource block is removed.
- Evaluate whether `ignore_changes` represents intentional shared ownership or masks drift.
:::

## Summary

- Terraform infers graph edges from resource references.
- `depends_on` is for real ordering that expressions do not expose.
- `create_before_destroy` needs a platform that supports concurrent old and new objects.
- `prevent_destroy` blocks destruction only while its configured resource remains present.
- `ignore_changes` should be narrow and tied to another owner's responsibility.
- Read the plan and validate the full dependency chain before applying lifecycle changes.
