---
id: pde-l-5.2
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.2]
lang: en
title: "Designing automation and repeatability: infrastructure as code with Terraform"
summary: "Declarative configuration makes environments reproducible. Remote locked state is production data requiring protection. Versioned modules converge patterns across projects. Variables carry environment facts, modules carry patterns. Reviewed plans and drift checks keep reality honest."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/terraform/terraform-overview
    title: "Terraform on Google Cloud overview"
    checked: 2026-12-10
    expect: ["Terraform"]
  - url: https://cloud.google.com/build/docs/overview
    title: "Cloud Build overview (Google Cloud)"
    checked: 2026-12-10
    expect: ["Cloud Build"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform team provisions projects, buckets, datasets, and pipelines through console clicks spread across six months. Nobody can rebuild the test environment, production drifted from documentation, and a new region launch waits on one engineer who remembers the click order. Leadership requires repeatable infrastructure. The engineer must move resources into Terraform modules with versioned state, variables per environment, and review discipline so environments become reproducible products.
:::

## What you need to know

### Declarative resources replace click archaeology

Terraform describes desired resources declaratively: buckets, datasets, topics, IAM bindings, and pipeline registrations written in configuration files. Applying the configuration converges reality toward the description, and reviews happen on the diff before anything changes. The repeatability gain is immediate. A test environment rebuilt from code matches production shapes except for variable values, and a new region launch becomes a variable change plus an apply. Console archaeology reverses this: knowledge lives in one person, audits reconstruct intent from screenshots, and rebuilds diverge silently. Exam stems describing manual provisioning and unrepeatable environments point at infrastructure as code as the primary remedy. The follow up details, state and modules, decide whether the remedy survives contact with a team.

### State is shared reality with access control

Terraform state records which real resources the configuration manages, their identifiers, and their attributes. Remote state in Cloud Storage with restricted access prevents per laptop state files that corrupt or leak. State locking prevents concurrent applies from interleaving changes. State also contains sensitive values in plain form, so bucket permissions and encryption discipline matter as much as configuration quality. Importing existing console created resources into state adopts them under management without recreating data. Exam traps include committing state files to repositories, which leaks secrets and invites collisions. Treat state as production data: remote, locked, backed up, and access controlled. Configuration can be regenerated from version control. State mistakes delete real buckets faster than any pipeline bug.

### Modules encode platform patterns

Modules package repeated resource groups with variables and outputs: a landing zone module, a warehouse dataset module, a topic and subscription module. Teams compose platforms from modules instead of copying configuration until versions diverge. Module versioning lets a fix for encryption defaults or lifecycle rules roll forward deliberately. Variables carry environment facts such as project, location, and labels, keeping module code environment neutral. Outputs pass identifiers between modules, wiring buckets to pipelines and datasets to views without hardcoded names. Exam scenarios about forty projects provisioned inconsistently point at modules. Copies drift. Modules converge. The design statement to choose is compose from versioned modules with per environment variables.

### Review and drift detection keep code honest

Infrastructure code needs the same gates as pipeline code: peer review, automated validation such as format and plan checks in continuous integration, and approval for production applies. Drift detection runs plan periodically and alerts when real resources differ from configuration, which catches console tweaks and accidental deletions before they surprise an auditor. Immutable patterns prefer replacing resources from code over hand patching live systems. Rollback is a previous configuration applied again, with state backup protecting the attempt. The exam contrast is between reviewed automation and scripted clicking. A shell script that clicks faster is still archaeology with better typing. Declarative configuration under review is the repeatable answer.

### Environment parity through variables and naming

Terraform repeatability succeeds when environments differ only by declared variables. Project identifiers, locations, labels, and sizes vary, while resource patterns, policies, and naming conventions stay identical across modules. Naming conventions encode environment, layer, and owner so operators and billing filters parse resources without inventories. Variable files per environment live beside modules in version control, making a new environment a reviewed pull request rather than a provisioning project. Parity tests compare planned resources across environments and fail when production gains snowflake settings development lacks. Exam scenarios describe test behaving unlike production during deployment, usually tracing to invisible manual differences. Variables plus naming plus parity checks make differences explicit and diffable. The infrastructure then promotes with the same confidence as pipeline artifacts, because both were built from one template with declared inputs.

State stewardship needs an operational owner distinct from module authors. The state custodian controls bucket access, reviews state backups, approves breaking applies such as resource replacement, and leads recovery when a bad apply corrupts references. Runbooks for state recovery sit beside pipeline runbooks, because an infrastructure incident at close time cannot wait for the one Terraform expert to return from leave. Access reviews list every identity able to write state, since state write access equals production change access in effect. Exam scenarios rarely name this role, yet they describe state collisions and accidental destroys that a named custodian process prevents. Treat state operations as production operations with paging, backups, and rehearsed restores. Configuration review catches intent errors. State custody catches blast radius errors. Repeatable infrastructure needs both human roles documented before the first serious apply goes wrong.

## How it works in practice

The landing zone becomes a module that creates the raw bucket with lifecycle rules and uniform access, instantiated per environment through variables. The Terraform sketch below shows the bucket resource with versioning and lifecycle in code.

```hcl
resource "google_storage_bucket" "raw_landing" {
  name          = "${var.project_id}-raw-landing"
  project       = var.project_id
  location      = var.location
  force_destroy = false

  uniform_bucket_level_access = true

  versioning {
    enabled = true
  }

  lifecycle_rule {
    action {
      type = "Delete"
    }
    condition {
      age = 365
    }
  }
}
```

Test and production now instantiate the same module with different project and location variables, and either environment can be recreated after loss by applying versioned configuration against restored state. Peer review catches a proposed public access change in the pull request diff before it exists. Monthly drift plans report zero differences, and when an engineer tweaks a bucket in the console the next plan names the exact drift for correction. Repeatability stopped depending on memory.

Standardising variables across environments, the platform encodes naming and labels inside modules while project and location arrive from per environment files. A parity check catches production bucket versioning enabled by hand tweak and fails the weekly drift plan until corrected through code. New region provisioning becomes a variables pull request reviewed like any change. Test finally predicts production because the template guarantees it.

### Comparison

| Repeatability element | Terraform pattern | Manual pattern failure |
| --- | --- | --- |
| Environment build | Modules plus variables per env | Click order known by one engineer |
| Change review | Plan diff reviewed in pull requests | Console changes with no record |
| State handling | Remote locked state, restricted access | State files on laptops or in git |
| Drift response | Scheduled plan alerts on differences | Discover drift during incidents |

If rebuilding an environment needs a person to remember steps, automation is missing regardless of script count.

:::predict A Terraform plan proposes replacing a production bucket after a naming variable change; it holds retained source files, and another apply owns the state lock. Should the engineer approve this plan now?
No. Resolve the active lock through its owner, inspect why a naming edit proposes replacement, and protect retained data. A label-only intent conflicts with a replacement action. Treat the reviewed plan as evidence to inspect, not permission to destroy the bucket.
:::

```oca-lab
{
  "id": "pde52-state-lock-plan",
  "type": "branch",
  "title": "Protect Terraform state and retained data",
  "prompt": "A production plan proposes replacing a source bucket after a naming-variable edit. It holds retained files, and another apply owns the remote state lock.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "What should happen while the lock is held?",
      "choices": [
        {
          "label": "Coordinate with the active apply owner, then inspect replacement cause and data protection.",
          "verdict": "best",
          "outcome": "Concurrency and data risk are addressed.",
          "explain": "A replacement can lose retained inputs. Confirm operation completion and examine the actual plan.",
          "next": "confirm"
        },
        {
          "label": "Force-unlock and apply before the close window.",
          "verdict": "avoid",
          "outcome": "Concurrent state mutation risks corruption.",
          "explain": "A live lock may indicate an active state operation. The naming change does not justify bypassing it."
        }
      ]
    },
    "confirm": {
      "prompt": "The apply ends, but a fresh plan still proposes replacement although only a label was intended. What next?",
      "choices": [
        {
          "label": "Approve because state backup is verified.",
          "verdict": "avoid",
          "outcome": "Backup is mistaken for authorization.",
          "explain": "A backup aids recovery but does not make an unintended replacement acceptable."
        },
        {
          "label": "Correct resource identity or configuration and regenerate the plan before apply.",
          "verdict": "best",
          "outcome": "The proposed action can be aligned with intent.",
          "explain": "Replacement conflicts with label-only intent. Do not infer safety from the request description."
        }
      ]
    }
  }
}
```


:::warning Common pitfalls
- Committing Terraform state files, which contain sensitive values, to git.
- Per developer local state causing collisions and lost resources.
- Copying configuration per project until module fixes stop propagating.
- Hand patching production resources outside the reviewed configuration.
- Disabling versioning or force destroying buckets in shared modules.
:::

:::exam-lens Exam focus
- Describe infrastructure declaratively and apply reviewed configurations.
- Store state remotely with locking and restricted access.
- Package patterns as versioned modules with environment variables.
- Detect drift with scheduled plans and correct through code.
:::

## Summary

- Declarative configuration makes environments reproducible.
- Remote locked state is production data requiring protection.
- Versioned modules converge patterns across projects.
- Variables carry environment facts, modules carry patterns.
- Reviewed plans and drift checks keep reality honest.
