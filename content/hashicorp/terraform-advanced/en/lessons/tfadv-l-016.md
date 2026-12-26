---
id: tfadv-l-016
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2c
lang: en
title: Render configuration data from static files
summary: Use file, encoding, and template functions while respecting Terraform's evaluation timing and dependency
  graph.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/functions/file
  title: Terraform file function
  checked: '2026-12-13'
  expect:
  - only with files that already exist on disk
  - Functions do not participate in the dependency graph
- url: https://developer.hashicorp.com/terraform/language/functions/templatefile
  title: Terraform templatefile function
  checked: '2026-12-13'
  expect:
  - supplied set of template variables
  - recursive calls to templatefile are not permitted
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
A municipal IT team stores baseline cloud-init settings and policy fragments beside its Terraform module. A planned server rollout needs to render one startup document per application tier. During a previous deployment, the team tried to read a file created by another Terraform resource in the same apply and discovered that the expression could not wait for that resource.
:::

## What you need to know

### Filesystem functions are evaluated before resource operations

Terraform includes functions that inspect or read files available to the configuration. `file(path)` reads existing UTF-8 text. `filebase64(path)` reads bytes and returns Base64 text, which is useful when an API expects encoded data. `fileexists(path)` checks for a path, while `fileset(path, pattern)` returns matching file names relative to the selected directory. `abspath`, `dirname`, and `basename` work with path strings.

These functions do not participate in Terraform's dependency graph. Terraform evaluates configuration expressions while preparing the operation, before it creates resources. Therefore, a file function cannot wait for an apply-time resource to create a file. The file must already exist when Terraform begins processing the configuration. If a generated file is genuinely part of the managed workflow, use a resource or data source designed to model that dependency, rather than expecting `file` to infer it.

Paths should usually be anchored to the module or root configuration. A relative path interpreted from an operator's current shell directory can work on one workstation and fail in a runner. `${path.module}` refers to the directory containing the module where the expression appears. Child module paths resolve in the child module context, which helps keep reusable code self-contained. Avoid reading arbitrary home-directory paths or files outside the checked-out configuration because they make a run depend on unrecorded local state.

### `fileset` provides names, not file contents

`fileset(path, pattern)` returns a set of regular file names matching a glob pattern. Results do not include the base path. When matching nested files, returned paths use forward slashes for cross-platform consistency. The pattern language supports `*` for characters within a path component and `**` as a complete path component to match across directories.

A common design is to use the returned set as keys in `for_each`, then derive each file path with `file` or `templatefile`. Because the set is unordered, resource identity should come from each filename or a deliberate parsed key, not from its apparent listing order. Adding or removing a file changes the set and therefore changes the declared instances. Review that behavior as an infrastructure change.

### `templatefile` substitutes explicit values

`templatefile(path, vars)` reads a UTF-8 template that exists before the run and evaluates its interpolation and template directives with the supplied object. Each object key becomes a variable inside the template. The function can use other Terraform functions, but a template cannot recursively call `templatefile`. HashiCorp recommends the `.tftpl` extension for template files.

Keep the set of variables explicit. This makes the template's dependencies visible and helps prevent accidental exposure of unrelated module values. Terraform interpolation uses `${...}` and template directives use `%{...}`. For generated structured data, consider `jsonencode` or `yamlencode` applied to a Terraform object instead of manually assembling punctuation. Encoding functions handle quoting and escaping more reliably than string concatenation.

Template output is still a string. Terraform does not validate that the rendered content is a valid cloud-init document or application configuration unless another validation step does so. For security-sensitive or operationally important output, test rendered results with the target parser or a provider validation mechanism. Avoid interpolating untrusted values into shell commands without correct quoting for the target shell.

### Encoding functions preserve structured values

`jsonencode` serializes a Terraform value to JSON text. `yamlencode` serializes to YAML text. These are useful where an API argument expects a document string. `base64encode` converts UTF-8 text to Base64, while `base64decode` decodes Base64 text as UTF-8. These conversions do not encrypt or protect the content. Encoding a secret is not a substitute for marking it sensitive or using an approved secret delivery mechanism.

Choose the function based on the receiving argument's contract. A provider may accept a native object, a JSON string, or Base64 text, and those types are not interchangeable. Consult the provider schema. Also consider size and exposure: a large generated document can make a plan noisy, and sensitive values may appear in state even when Terraform masks them in normal CLI output.

## How it works in practice

A service team keeps one static template per tier. The module enumerates templates, uses each relative filename as a stable instance key, and passes only the values the template needs. This example writes rendered content to a provider-managed argument in a hypothetical resource; the resource type illustrates expression use and would need to match the actual provider schema.

```hcl
variable "tiers" {
  type = map(object({
    listen_port = number
    log_level   = string
  }))
}

locals {
  template_names = fileset("${path.module}/templates", "*.tftpl")

  rendered_config = {
    for filename in local.template_names :
    trimsuffix(filename, ".tftpl") => templatefile(
      "${path.module}/templates/${filename}",
      {
        tier        = trimsuffix(filename, ".tftpl")
        listen_port = var.tiers[trimsuffix(filename, ".tftpl")].listen_port
        log_level   = var.tiers[trimsuffix(filename, ".tftpl")].log_level
      }
    )
  }
}
```

A template could contain a short configuration body:

```text
service ${tier} {
  listen_port = ${listen_port}
  log_level   = "${log_level}"
}
```

The `fileset` call evaluates from the module directory and returns only names. The map comprehension turns each name into a key after removing its suffix. `templatefile` receives a path and an object containing exactly three values. The `var.tiers[...]` lookups fail if a matching tier is absent, which is useful because a missing input should be corrected rather than replaced with a fake default.

The module contract must also ensure that every tier key has a corresponding template, and every template name has a tier configuration. A variable validation or local consistency check can make that condition explicit. The important behavior is that file discovery is based on the source tree at run start. A resource in the same plan cannot create a new template and have this `fileset` call discover it during apply.

Before rollout, inspect the rendered values in `terraform console` or a plan, then pass representative output through the service's configuration checker. Run `terraform fmt` and `terraform validate`; these catch formatting and many structural errors, but not every target application's grammar error. If a template contains JSON, use `jsonencode` for embedded structured values rather than manually escaping quotes. If the result includes a secret, treat the rendered string as sensitive data and inspect the provider's state behavior.

| Requirement | Function or approach | Timing and limitation |
|---|---|---|
| Read an existing UTF-8 file | `file(path)` | File must exist before Terraform starts |
| Enumerate matching configuration files | `fileset(path, pattern)` | Returns relative names in an unordered set |
| Render a static template with values | `templatefile(path, vars)` | Template and inputs must be available before operation |
| Serialize a Terraform value as JSON | `jsonencode(value)` | Returns a string; validate consumer expectations |
| Encode text as Base64 | `base64encode(text)` | Encoding does not provide confidentiality |
| Depend on a file created during a run | Model the file with a dependency-aware resource or data source | Do not use `file` to imply a graph edge |

### Change ticket: a generated file cannot depend on a resource

In change CHG-5177, an operator uses `templatefile` to render cloud-init data from a template stored beside the Terraform configuration. A proposed revision creates that template with a resource and passes the expected path to `templatefile`. The plan fails because the function reads files that already exist when Terraform evaluates the configuration; the function does not wait for a resource to create a file. One reviewer suspects a path typo. Another suspects that a function call has no graph edge. The file is absent before the run, which supports the second explanation.

The team keeps the template as a configuration input checked into the module and passes resource-derived values through the template variable object. The file itself is available at evaluation time, while values such as a selected endpoint can still be supplied as expressions. The rendered content is inspected in the plan where available, with sensitive values kept out of the template and logs. A local render in a scratch review confirms that expected fields appear once and that an optional field is omitted intentionally. The final plan then shows a change only to the intended instance configuration.

File functions are not resource constructors and do not participate in Terraform's dependency graph. A dependency on the resource that would create a file cannot make a missing static input available to a function. `templatefile` also requires a supplied variable object; keep that interface explicit and avoid recursive template calls. If generated data must be produced during provisioning, choose an architecture that performs that work in the appropriate resource or provisioned process rather than assuming a Terraform expression will run after a resource action.

:::predict CHG-5177 points `templatefile` at a path created by a resource in the same apply, and the file is absent before planning. What change addresses the actual evaluation problem?
Keep the template file available in the configuration before Terraform evaluates the function, then pass changing values through the template variable object. A graph dependency cannot make `templatefile` wait for a resource-created file because the function does not participate in the dependency graph.
:::

:::warning Common pitfalls
- Calling `file` on a path that a resource will create during the same apply. The function cannot wait for that resource.
- Relying on the shell's working directory for a relative path. Anchor module files with `path.module`.
- Treating `fileset` output as an ordered list. Use filename keys and sort only when presentation order matters.
- Assuming `templatefile` validates the target format. Parse or validate the result with the intended consumer.
- Hand-building JSON or YAML with string concatenation. Use `jsonencode` or `yamlencode` for structured values.
- Treating Base64 as encryption. It is a reversible encoding and may still expose sensitive content in plans or state.
:::

:::exam-lens Exam focus
- Identify which filesystem functions require files to exist before the run.
- Explain why file reads do not create dependency graph edges.
- Predict the result shape and identity implications of `fileset` with `for_each`.
- Distinguish rendering with `templatefile` from serialization with `jsonencode` or `yamlencode`.
- Select paths that behave consistently between a local run and a CI runner.
:::

## Summary

- Filesystem functions read the configuration tree before Terraform performs resource operations.
- `fileset` returns relative file names as a set, not file contents or an ordered sequence.
- `templatefile` renders an existing template from an explicit object of variables.
- JSON, YAML, and Base64 functions return encoded strings; encoding does not secure secrets.
- Terraform validation does not replace checking rendered content with its target parser.
- Model generated files with dependency-aware resources when runtime ordering matters.
