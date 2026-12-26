---
id: tfadv-l-020
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2e
lang: en
title: Publish structured values through outputs
summary: Design typed outputs for callers and automation, while controlling exposure
  of sensitive values.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/block/output
  title: Output block reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - The output block lets you expose information about your infrastructure.
  - The value of an output block is similar to a return value in other programming
    languages.
  - Terraform also records sensitive values in state, so anyone who can access your
    state data can access your sensitive values.
- url: https://developer.hashicorp.com/terraform/language/expressions/type-constraints
  title: Type Constraints (HashiCorp)
  checked: '2026-12-13'
  expect:
  - a collection of named attributes that each have their own type
  - a sequence of elements identified by consecutive whole numbers starting with zero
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
A platform group has moved database and application-network creation into child modules. The deployment pipeline needs stable endpoint and subnet data, while service teams need enough detail to configure their applications without reading the modules' internal resource names.
:::

## What you need to know

### Outputs are return values

An output block names a value that the current module makes available to another part of a Terraform workflow. A child module can return selected resource attributes to its parent. A root module can display outputs after apply, expose them through HCP Terraform, or make root outputs available to another configuration that can read the state. Automation can also consume output values after an operation.

Treat output names and shapes as an interface. A caller should depend on a documented output such as `service_endpoint`, not on a child module's internal resource address. If the implementation changes from one resource type to another but retains the same output contract, callers need not change. Include descriptions that state what a value means, its units or format where relevant, and the intended consumer.

An output's `value` expression is required. Terraform evaluates it and records output values in state. An output can also use a type constraint. Explicit types clarify what a module returns and allow Terraform to check that the expression matches the declared contract. This is useful for structured values because a reader can see the available fields without tracing every expression.

### Choosing a structure

Use a map when callers need keyed entries of the same type, such as a map from application name to subnet ID. Use an object when the output is one record with named attributes of different types. Use a list when order matters or when the consumer needs an indexed sequence. Avoid returning an entire provider object if the consumer only needs two stable attributes. A smaller output reduces coupling to provider details.

Structural types make precise contracts possible. An object type can declare a string endpoint, a list of string zones, and a boolean flag. A tuple can specify the exact type at each position, but positional outputs are harder to extend safely. Named object fields are usually easier for another module or pipeline to read. Remember that automatic conversion among similar complex types can lose information or ordering. Do not promise attributes that the declared type does not retain.

### Sensitivity and persistence

Set `sensitive = true` when an output contains a secret or a value that should be redacted in normal CLI output. Terraform propagates sensitivity through expressions, and may require an output containing sensitive data to be marked sensitive. The flag is a display safeguard. It does not mean Terraform removes the value from state. Users with access to state can inspect sensitive values, and explicit CLI output modes can reveal them. Secure the backend and limit state access.

Terraform supports ephemeral outputs only for child modules in versions that implement that feature. They can pass eligible temporary values between restricted ephemeral contexts without persisting them in plans or state. Root module outputs cannot be ephemeral. Ephemeral data has usage constraints, so do not mark a regular resource identifier ephemeral just to avoid reviewing state design. Confirm the Terraform version and the contexts that consume the value before using this feature.

### Dependencies and preconditions

Terraform infers dependencies when an output expression references a resource or module value. Use `depends_on` only when there is a real dependency that the expression alone does not communicate, such as waiting for a separately managed access rule before publishing a connection detail. The output block's `depends_on` accepts references to upstream objects. Keep the relationship narrow and explain why it exists, because unnecessary dependencies can make plans harder to understand.

An output precondition can verify an assumption before Terraform computes or stores the value. For example, an output that advertises a public endpoint might assert that a required access rule exists. A precondition should capture a condition that belongs to the module's promise. It is not a replacement for validation at the input boundary or for a provider's own resource constraints.

## How it works in practice

A child module creates a service endpoint and several private subnet identifiers. The parent needs one stable object containing those values. The object type makes field names explicit and documents the returned contract.

```hcl
output "connection" {
  description = "Endpoint and network identifiers for the application caller."
  type = object({
    endpoint  = string
    subnet_ids = map(string)
    port      = number
  })
  value = {
    endpoint = aws_db_instance.service.address
    subnet_ids = {
      for name, subnet in aws_subnet.app : name => subnet.id
    }
    port = 5432
  }
}
```

The parent refers to `module.database.connection.endpoint` or passes the whole object to another module. It does not need to know that the child uses a resource named `aws_db_instance.service`. Keep the output limited to information the caller is allowed to receive. A database password should not be added to this convenience object simply because it is available as a resource attribute.

A separate secret output, when it is necessary, must be marked sensitive and handled as a secret by every consumer:

```hcl
output "bootstrap_token" {
  description = "Bootstrap token for the one-time setup workflow."
  value       = random_password.bootstrap.result
  sensitive   = true
}
```

This redacts the value in common plan and apply displays. It does not erase it from state. A safer architecture may have a provider or secret manager deliver a credential directly, avoiding a long-lived root output. For routine outputs, the pipeline should read only the required fields and avoid printing the complete JSON object to unrestricted logs. Record who can retrieve state and output data during the operational review.

| Output design | Consumer experience | Main tradeoff |
|---|---|---|
| One scalar output | Simple CLI or pipeline use | Several outputs can become a noisy, loosely related interface |
| Map of values | Stable labels for homogeneous entries | Every map value must share one type |
| Typed object | Named fields with explicit types | Changing fields can affect callers that consume the object |
| Positional tuple | Fixed sequence of specified types | Callers must remember index meanings |
| Sensitive output | Redacted in ordinary Terraform display | Value remains available to state readers and explicit output modes |

When a module output depends on a separate firewall rule, an explicit dependency can make the operational ordering clear:

```hcl
output "service_endpoint" {
  description = "Private endpoint available after the application rule exists."
  value       = aws_service.main.endpoint
  depends_on  = [aws_firewall_rule.application]
}
```

Only include this if the rule is genuinely needed before the output is considered ready. Most outputs already depend on the resources referenced by their values. An unnecessary edge can delay work without adding safety. Review the dependency graph and explain any edge that is not evident from the expression.

### Incident: a redacted output still exposed through state access

In incident INC-311, a pipeline log does not show a bootstrap token because the output is marked sensitive. The security review nevertheless finds that the token is present in the workspace state, which is accessible to a broader operator group than the deployment pipeline. The first response claims that the sensitive flag should have removed the value. The output reference explains the behavior: sensitivity redacts routine display, while Terraform still records sensitive output values in state. The incident is an access-control problem, not a failed redaction.

The team removes the token from the general connection object and reviews which consumers truly need it. The normal connection output remains a typed object with endpoint, subnet identifiers, and port. The bootstrap process is moved to a controlled secret delivery path, and state access is narrowed to the roles that require it. The team tests pipeline behavior with nonsecret fields and checks that logs do not print the complete output object. This preserves a stable interface for application teams without turning a routine output into a secret transport mechanism.

Output structure is a contract, so publish only fields consumers need. Named object fields are easier to understand than undocumented tuple positions, and explicit type constraints show what callers may rely on. A sensitive output can still be appropriate when a consumer genuinely needs the value, but the state backend and every retrieval path must be protected. `depends_on` should describe a real readiness dependency, not serve as a security control. Review output access alongside state access and avoid exposing provider internals wholesale.

:::predict INC-311 confirms the token is hidden in ordinary output but visible to a broad group with state access. What control addresses the exposure?
Restrict state access to authorized roles and remove the token from the general connection output, using a controlled secret delivery path for the consumer that needs it. The sensitive flag changes normal display behavior but does not remove the recorded value from state.
:::

:::warning Common pitfalls
- **Returning provider internals wholesale.** Publish only fields the caller needs and intends to support.
- **Using untyped structured output.** Declare an object or collection type to make the contract visible.
- **Assuming sensitivity hides a value from state.** Protect state and treat explicit retrieval as privileged.
- **Putting secrets in root outputs by convenience.** Prefer a controlled secret delivery path where possible.
- **Using tuple positions as undocumented field names.** Prefer a named object for a record with distinct attributes.
- **Adding `depends_on` without a missing dependency.** Rely on expression references unless an additional ordering requirement exists.
:::

:::exam-lens Exam focus
- Identify the consumer-facing role of child and root outputs.
- Choose an appropriate map, object, list, or tuple type for a returned value.
- Explain what `sensitive` changes in display and what it does not change in state.
- Distinguish inferred output dependencies from explicit `depends_on` relationships.
:::

## Summary

- Outputs expose selected values to parent modules, operators, and automation.
- Typed object and collection outputs provide a clearer module interface.
- Sensitive marking redacts routine displays but does not secure state storage.
- Ephemeral output behavior is version-sensitive and restricted to child modules.
- Use explicit dependencies only when references do not express a necessary ordering relationship.
