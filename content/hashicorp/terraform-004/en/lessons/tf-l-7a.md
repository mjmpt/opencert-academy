---
{
  "id": "tf-l-7a",
  "exam": "terraform-004",
  "exam_version": "Terraform 1.12",
  "objective_ids": [
    "tf-7a"
  ],
  "lang": "en",
  "title": "Import existing infrastructure into Terraform",
  "summary": "Import records an existing remote object in Terraform state. Configuration describes how Terraform should manage that object going forward. The provider identifier and Terraform address serve different purposes. Review the first plan for unexpected updates and replacements. Coordinate state ownership before adoption.",
  "origin": "ai-draft",
  "sources": [
    {
      "url": "https://developer.hashicorp.com/terraform/language/import",
      "title": "Import resources overview",
      "checked": "2026-12-12",
      "expect": [
        "Import resources overview"
      ]
    },
    {
      "url": "https://developer.hashicorp.com/terraform/cli/commands/import",
      "title": "terraform import command reference",
      "checked": "2026-12-12",
      "expect": [
        "terraform import command reference"
      ]
    }
  ],
  "review": {
    "expert": {
      "by": "",
      "date": ""
    },
    "second": {
      "by": "",
      "date": ""
    }
  },
  "status": "draft"
}
---
:::brief Scenario
A regional operations team inherits a production object storage bucket created years ago through a cloud console. A new Terraform configuration must manage it without replacing the bucket or losing its existing data. The change ticket requires an inventory, an import, and a reviewed plan before any normal apply.
:::

## What you need to know


### Import connects an object to configuration and state

Import does not create the remote object. It records an association between a provider resource address in Terraform state and an existing remote object identified by the provider. That distinction is the safety boundary: importing a bucket is not the same as declaring that its current settings are already represented in configuration. A later plan compares configuration, refreshed remote attributes, and state. If configuration omits important settings or expresses different values, Terraform can propose changes after import. The operator therefore needs a resource block whose type and arguments describe the object, plus the provider-specific identifier required by the import workflow. The identifier is not necessarily the display name. Check the provider documentation for the resource import identifier before running the command.

### Choose the workflow that fits the inventory

Terraform supports a command-driven single-resource workflow and a configuration-driven import workflow. The CLI command is useful for a narrow, known object when an operator can map one address to one provider identifier. Declarative import blocks are reviewable with the rest of the configuration and can support a planned bulk import. In either case, the resource configuration is still needed for ongoing management. The configuration-driven workflow puts the intended address and remote identity into version control, while the CLI workflow is direct and should be paired with a deliberate configuration change. Neither method discovers every object in an account automatically. Inventory and ownership decisions remain part of the change.

### Plan reconciliation before apply

After an import, run a plan and read every proposed action. An import should not be treated as proof that the configuration is complete. A plan may show no changes when configuration matches the refreshed object, or it may show updates because arguments are absent, differ, or are computed. A replacement is particularly important: determine whether the provider marks an argument as replacement-sensitive and whether the configuration has an unintended value. Do not apply a plan simply because the object now appears in state. For a state-only onboarding task, the desired result is a stable association with no unexpected remote mutation. Save the plan for review when the workflow uses a saved plan, and follow the team’s change approval process.

### Address modules and repeated objects precisely

A resource address includes its module path and any instance key. A resource declared inside a module must be imported at the module-qualified address. A resource using for_each has a string key; a count-based resource has a numeric index. These address details matter because the provider identifier and the Terraform address answer different questions. One identifies the remote object. The other identifies where the object belongs in configuration. For repeated resources, decide the stable key before import so later configuration does not accidentally renumber or rename instances. If the remote object is already tracked at another address, inspect state and plan a state move rather than creating a second binding to the same object.

### Keep ownership boundaries explicit

Importing an object into a state file changes Terraform’s ownership record, not the cloud account’s access controls. Coordinate with teams that currently deploy or edit the object. If a separate pipeline continues changing the same settings, plans may report drift immediately after import. Decide which system owns each attribute and whether Terraform should ignore any provider-managed field. Avoid broad ignores used only to silence a confusing plan: they can conceal a real security or availability change. For shared infrastructure, define the owning workspace, state boundary, and escalation path before adding the resource.

### Protect state and record evidence

State contains provider-returned attributes and can include sensitive values. Use the existing backend and access controls rather than copying state casually to a ticket or chat. Record the resource address, provider identity source, configuration review, plan result, and approver in the change record. For a local experiment, keep state out of version control and follow the repository’s ignore rules. For a team workflow, use its configured backend and locking behavior. Do not edit the state JSON by hand to simulate import; use Terraform’s supported operation so Terraform can maintain the state structure.

### Distinguish import from adjacent operations

Import associates an existing remote object with a resource address. A data source reads an object without making Terraform manage it. A state move changes an address for an object already tracked. A normal resource apply creates or updates an object according to configuration. These operations have different effects and should not be used interchangeably. If the object should remain outside the team’s lifecycle, a data source may be the right model. If the object is already managed at a different address, a move is the relevant operation. If the team has approval to create a new object, use normal configuration and apply.

### Use a deliberate cutover sequence

A safe adoption sequence begins with a read-only inventory and ownership decision. Then write the resource configuration, verify the provider and workspace, identify the exact remote ID, and import. Immediately inspect state and create a plan. Resolve differences in configuration or scope before approval. After apply, make a second plan to check that the configuration and remote object have converged. This sequence gives reviewers a clean record of what changed and prevents an import from turning into an unreviewed mutation. On the exam, identify which step establishes the state association and which step actually proposes remote changes.

## How it works in practice

A team manages a pre-existing AWS bucket named archive-prod-42. The provider resource uses the bucket name as its import identifier. The team first adds the matching resource block, then imports to its exact address and reviews the plan.

```hcl
resource "aws_s3_bucket" "archive" {
  bucket = "archive-prod-42"
}
```

```bash
terraform import aws_s3_bucket.archive archive-prod-42
terraform state show aws_s3_bucket.archive
terraform plan
```

A declarative import block associates an existing object with a Terraform resource address during planning and apply. The import ID is provider-specific, while the address identifies the configuration instance. Write the resource configuration as well as the import declaration, then inspect the first plan for updates or replacement. Import alone does not guarantee that the current HCL accurately represents every remote setting.

## Comparison

| Operation | What it changes | Use it when |
|---|---|---|
| Import | Adds an existing object binding to state | Terraform should manage the existing object |
| Data source | Reads an object without managing it | The object remains owned elsewhere |
| State move | Changes an existing state address | The object is already tracked at another address |
| Apply | Creates or updates remote infrastructure | The reviewed plan is approved for mutation |

### Worked diagnostic: confirm the state owner before import

A production bucket exists in the provider account, but `terraform state list` in the candidate workspace returns no matching address. That absence is limited to the currently selected state; another workspace or tool may own the bucket. Check the provider identifier and query the platform's ownership inventory before importing. If no other owner exists and the team approves adoption, add a resource block at the exact intended address, perform the import with the provider-specific identifier, and inspect the first plan for updates or replacement. Do not treat import success as proof that the HCL matches the bucket's current settings. If another workspace owns it, use a coordinated ownership transfer rather than creating a second state binding.

:::predict `terraform state list` in a new workspace has no bucket address, but the bucket exists in the provider account. Can the team import it immediately?
Not yet. State absence in this workspace does not prove that the object is unowned. Check the ownership inventory and provider identifier. If adoption is approved, add the resource configuration, import to the exact Terraform address, and review the first plan before applying.
:::

:::warning Common pitfalls
- Assuming import also writes a complete resource block. Add and review configuration separately.
- Using a human-friendly label when the provider requires a different import identifier. Check the resource documentation.
- Importing to the wrong module path or instance key. Confirm the full Terraform address first.
- Applying immediately after import without reviewing replacement and update actions. Inspect the plan.
- Importing an object that another workspace already manages. Establish ownership and inspect state first.
:::

:::exam-lens Exam focus
- Distinguish importing an existing object from creating one.
- Map the provider-specific identifier to the exact Terraform resource address.
- Explain why configuration and a post-import plan are still required.
- Choose import, data source, or state move based on current ownership.
:::

## Summary

- Import binds an existing remote object to a Terraform resource address in state.
- The provider identifier and Terraform address are distinct values.
- Configuration is still needed to describe ongoing management after import.
- Review the first plan for unexpected updates and replacements.
- Coordinate ownership so another state does not manage the same object.
