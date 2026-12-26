---
id: tfadv-l-021
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2f
lang: en
title: Keep sensitive values out of routine Terraform interfaces
summary: Mark sensitive inputs and outputs, understand what redaction does and does not protect, and choose a state
  handling design that limits exposure.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/manage-sensitive-data
  title: Manage sensitive data in your configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Terraform stores those secrets in its state and plan files
  - redact those values from Terraform CLI log output
- url: https://developer.hashicorp.com/terraform/language/values/outputs
  title: Output values (HashiCorp)
  checked: '2026-12-13'
  expect:
  - If you are outputting sensitive data such as a password or API key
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
A regional hosting company is moving database configuration into Terraform. A pull request currently places a database password in a variable default, and the plan shown in a build log exposes it. The platform lead must reduce routine exposure while making clear to operators where the secret still exists.
:::

## What you need to know

### Sensitivity is a display and propagation label

Terraform values can be marked sensitive. The label tells Terraform to redact the value in normal command output, such as a plan or apply display. It also propagates through expressions that use a sensitive value. This protects casual viewers of routine output, but it does not encrypt a value, remove it from memory, or make every artifact safe to publish. A state file and a saved plan can contain sensitive values needed to manage infrastructure.

Treat the label as one control in a broader handling design. Restrict access to state and plan storage, avoid uploading them to general purpose logs, and use secure delivery for artifacts that must be retained. Do not copy a secret into a code comment, local variable name, test fixture, or command argument simply because its main variable is sensitive. Metadata and surrounding workflow can also reveal information.

### Mark inputs and outputs intentionally

An input variable can use `sensitive = true`. This communicates that callers should treat the supplied value as secret and causes Terraform to redact it in normal output. A module output can also be marked sensitive. This matters when an output returns a sensitive value from a child module: callers should not receive an ordinary display of that value merely because the data crossed a module boundary.

Sensitivity must be handled consistently across module interfaces. A root module may set a secret input, pass it to a child module, and expose an output. Marking only the input does not make an intentionally public output design safe. Review each boundary: where the value originates, which resources consume it, whether outputs return it, and which systems can read state or saved plans.

### State remains a trust boundary

Terraform records resource attributes in state so later operations can compare configuration with real infrastructure. If a provider returns a password or token as an attribute, that value may be present in state even when Terraform redacts it in terminal output. A local state file is therefore sensitive data. A remote backend changes where the file is stored and how access can be managed, but it does not mean Terraform no longer needs to represent the value.

The operational question is not only “does the plan print the value?” Ask who can read the backend, whether state versions are retained, how backups are protected, and whether CI artifacts persist. Use separate access roles for people who need to review configuration and those who need to inspect state. Apply the same rules to crash logs and diagnostic bundles when troubleshooting.

### Ephemeral and write-only features have narrower roles

Newer Terraform language features support ephemeral values and write-only resource arguments for specific workflows. These capabilities can prevent eligible values from being stored in plan or state, but they have constraints and depend on provider resource support. They are not universal replacements for sensitive marking or secure state access. Confirm that the exact argument and Terraform version support the behavior before relying on it.

For a Terraform 1.6 exam context, do not assume later ephemeral language features are available. The tested version is 1.6, and the safe baseline is to mark secrets sensitive, protect state and plan artifacts, and avoid hard-coding values. If an architecture depends on a capability introduced later, verify the version requirement and provider support before designing around it.

### Compare controls by what they protect

| Control | Main protection | Does not guarantee |
|---|---|---|
| Sensitive variable or output | Redaction in normal Terraform output | Encryption or removal from state |
| Remote state access controls | Limits who can retrieve state | That state contains no secrets |
| Secret manager integration | Centralized secret lifecycle and access | That Terraform never reads or records a value |
| Ephemeral or write-only support | Avoids persistence for supported values | Support for every resource or older version |

These controls solve different parts of the exposure path. Combining them is usually necessary. For example, retrieving a password from a secret manager can improve rotation and access auditing, while sensitive marking reduces accidental display. State access policy still matters because Terraform may need the value to track managed infrastructure.

## How it works in practice

The team removes the password default and supplies the value through its approved CI secret mechanism. It marks the variable and output as sensitive, uses a provider resource that consumes the variable, and checks a plan in a restricted run. The example uses a placeholder only. The real value is never committed or printed.

```hcl
variable "database_password" {
  description = "Password supplied by the deployment environment"
  type        = string
  sensitive   = true
}

resource "example_database" "primary" {
  name     = "orders"
  password = var.database_password
}

output "database_password" {
  value     = var.database_password
  sensitive = true
}
```

First, validate that the configuration is syntactically valid and that the provider schema accepts the argument. Next, run a plan using the same controlled environment that will apply it. Inspect the plan for unexpected changes without trying to reveal the redacted field. Confirm that no debug flag, shell tracing, or wrapper script prints environment variables. A redacted terminal display is useful evidence, but it is not proof that the underlying plan file contains no secret.

The platform lead then checks the state backend policy. The CI identity must be able to read and update the correct state, while broad log readers must not automatically gain state access. If the team saves a plan for approval, it stores the artifact in a restricted location with an explicit retention policy. The approver reviews change details through the approved interface and does not download the plan to an unmanaged workstation.

For rotation, the secret owner updates the value in the approved secret system and schedules a controlled apply. The team considers whether the provider updates the database password in place or requires another lifecycle action. It reviews the plan before applying and confirms application connectivity after the change. Terraform sensitivity does not implement rotation by itself; it only affects treatment of the value in Terraform’s output handling.

When a sensitive value is unexpectedly displayed, stop publishing the affected logs and artifacts. Determine whether the value is merely redacted differently or actually exposed, then rotate the credential if exposure is plausible. Review the pipeline’s shell tracing, provider diagnostics, and artifact retention. If a secret was committed, removing the current line is not enough because repository history and clones can retain it. Follow the organization’s credential incident procedure.

:::predict At the release review, the plan output shows a redacted database password, while the saved plan artifact is readable by the build service and the state bucket has broad engineering access. One reviewer says the sensitive marker has removed the secret. Another says redaction only changes routine display and the artifacts still require access controls. Which explanation fits the evidence, and what should the team change first?
The second explanation fits. A sensitive marker redacts routine CLI presentation and propagates through expressions, but it does not encrypt or remove the value from a saved plan or state. The evidence identifies two concrete exposure paths: broad state access and an overexposed plan artifact. Restrict both stores to the deployment identities and approved reviewers, remove the artifact from general build access, and rotate the password if the exposed artifact was accessible to unauthorized readers. Keep the variable marked sensitive so normal output stays useful without displaying the value. Confirm the revised access policy against the backend and artifact store, then run a plan and inspect only its redacted display. Do not claim the value is absent from state.
:::

```oca-lab
{
  "id": "terraform-advanced-021-branch",
  "type": "branch",
  "title": "Review the secret exposure ticket",
  "prompt": "A plan display redacts the password, but the saved plan is readable by all build users and the state bucket permits broad engineering access. Choose the next response.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "A plan display redacts the password, but the saved plan is readable by all build users and the state bucket permits broad engineering access. Choose the next response.",
      "choices": [
        {
          "label": "Restrict state and saved plan access because sensitivity redacts routine output without removing stored values.",
          "verdict": "best",
          "outcome": "Evidence-based response selected",
          "explain": "Broad artifact access preserves the exposure paths even though the terminal display is masked.",
          "next": "followup"
        },
        {
          "label": "Publish the artifacts broadly because the plan display is redacted.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "A redacted display does not protect a broadly readable saved plan or state."
        }
      ]
    },
    "followup": {
      "prompt": "After limiting artifact access, the password is confirmed downloaded by an unauthorized build user. What should the owner do?",
      "choices": [
        {
          "label": "Keep the password and only change its Terraform variable name.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "Renaming a variable does not revoke a credential exposed in an artifact."
        },
        {
          "label": "Rotate the exposed password, revoke the old value, and verify the workload uses the replacement.",
          "verdict": "best",
          "outcome": "The credential exposure requires containment after the access-control fix.",
          "explain": "A value name does not invalidate a credential accessible to an unauthorized reader."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Treating `sensitive = true` as encryption.** It primarily changes normal display behavior. Protect the state and plan stores separately.
- **Committing a default password for convenience.** Defaults live in configuration history. Pass secret material through a controlled runtime channel.
- **Marking only a child input.** Review outputs and every module boundary that can expose the value.
- **Sharing saved plans as ordinary build artifacts.** A plan can contain sensitive data even when its text display is redacted.
- **Assuming a remote backend removes secret data.** It moves the state trust boundary; it does not remove Terraform’s need to track values.
- **Using a later feature without checking the tested version.** Confirm language version and provider support before relying on ephemeral or write-only behavior.
:::

:::exam-lens Exam focus
- Distinguish redaction from encryption and from non-persistence.
- Mark sensitive input variables and outputs where secret values cross interfaces.
- Include state and saved plans in the sensitive data inventory.
- Choose access controls and artifact handling that match the actual storage location.
- Check Terraform and provider version support before using newer secret-handling features.
:::

## Summary

- Sensitivity labels reduce accidental disclosure in routine Terraform output.
- Sensitive values can still exist in state and saved plans.
- Inputs and outputs should both communicate secret handling at module boundaries.
- Remote storage changes location and access policy, not the underlying need to protect state.
- Secret managers, Terraform sensitivity, and state controls address different risks.
- Use only secret-handling features supported by the course’s Terraform version and provider.
