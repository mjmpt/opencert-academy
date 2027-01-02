---
id: cplus-l-2.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.4]
lang: en
title: "Templates, state and drift: deploying with code"
summary: "Shows how declarative templates and configuration files replace console clicks, why the state file decides what a tool changes next, and how versioning and testing keep a rebuild honest."
origin: ai-draft
sources:
  - url: https://developer.hashicorp.com/terraform/intro
    title: "Introduction to Terraform (HashiCorp)"
    checked: 2027-01-02
    expect:
      - "terraform is an infrastructure as code tool that lets you build, change, and version cloud and on-prem resources safely and efficiently."
      - "the core terraform workflow consists of three stages"
  - url: https://developer.hashicorp.com/terraform/language/state
    title: "State (HashiCorp Terraform)"
    checked: 2027-01-02
    expect:
      - "the primary purpose of terraform state is to store bindings between objects in a remote system and resource instances declared in your configuration."
      - "we recommend storing state in hcp terraform or a remote backend to securely store state and collaborate with team members."
  - url: https://learn.microsoft.com/en-us/azure/azure-resource-manager/templates/overview
    title: "What is Azure Resource Manager (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "to implement infrastructure as code for your azure solutions, use azure resource manager templates (arm templates)."
      - "templates are idempotent, which means you can deploy the same template many times and get the same resource types in the same state."
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is AWS CloudFormation (AWS)"
    checked: 2027-01-02
    expect:
      - "when you provision your infrastructure with cloudformation, the cloudformation template describes exactly what resources are provisioned and their settings."
      - "if at any point you need to reverse changes to your infrastructure, you can use a previous version of your template."
  - url: https://developer.mozilla.org/en-US/docs/Glossary/JSON
    title: "JSON (MDN)"
    checked: 2027-01-02
    expect:
      - "json does not natively represent more complex data types like functions, regular expressions, dates, and so on."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Ashgrove Institute rebuilds a lab cluster by hand

Ashgrove Institute's materials lab runs its instrument cluster in a cloud account that three graduate students and one technician administer. After a storage key was posted to a public forum, the team rebuilt the cluster from console screenshots in eleven hours. The rebuild was close but not identical: two firewall rules differed, one subnet used a different address range, and the backup schedule was never recreated. The research director has asked for the lab to be reproducible from files in version control, with a written change record for every rule, so the next rebuild is a command rather than an archaeology project.

:::

## Declarative files instead of console clicks

An infrastructure as code tool stores the desired state of an environment in text files that a person can read and a version control system can diff. HashiCorp describes Terraform as an infrastructure as code tool for cloud and on-prem resources: teams write human-readable configuration, version it, share it, and run one workflow to provision and manage the estate. That core workflow has three stages: write the configuration, plan the change by comparing configuration with what exists, and apply the plan after approval.

Azure takes a different syntax for the same idea. On Azure, infrastructure as code means Azure Resource Manager templates, JSON files that declare resources and their properties. The documentation calls templates idempotent, so applying the same template again leaves the resource types in the intended state, and a what-if operation previews creates, updates and deletes before anything runs.

AWS CloudFormation uses templates and stacks. A template describes the resources and their settings; when you create a stack from it, CloudFormation provisions the resources and handles their dependencies. If a change goes wrong, you can reverse it by using a previous version of the template.

| Tool or format | File shape | State kept by | Preview before change |
|---|---|---|---|
| Terraform | HCL configuration | Terraform state file or remote backend | terraform plan |
| ARM templates | JSON template | Azure Resource Manager | what-if operation |
| CloudFormation | JSON or YAML template | CloudFormation stack | change set |
| Ansible | YAML playbook | The target system itself | check mode run |

## State: the ledger the tool reconciles against

Declarative tools still need to know which real objects they created. Terraform keeps that in a state file, which records which remote objects belong to which resource instances in the configuration. Before an operation it refreshes the state against the real environment, then compares that picture with the configuration to decide what to change.

The file is a JSON document, and HashiCorp warns against editing it by hand, pointing instead to the terraform state command for basic modifications. By default it lives beside the configuration as terraform.tfstate with a backup copy, which is fine for one person and risky for a team. For a team, the documentation points to HCP Terraform or a remote backend so state is stored securely and shared with locking, and it warns against a version control system that lacks those controls, because the file can contain secrets.

This is the difference between a rebuild that works and one that nearly works. Ashgrove's console rebuild lost the backup schedule because nothing recorded that the schedule existed. A state file plus a template records both the resource and the fact that the tool owns it.

:::warning State files leak secrets

A Terraform state file stores attribute values, and some resource attributes are passwords, connection strings or keys. A state file committed to a public repository has leaked credentials even if the configuration contains none. Keep state in a backend with access control and encryption, restrict who can read it, and treat the bucket or workspace holding it as a security boundary in its own right.

:::

## Drift: when the console wins a round

Drift is the difference between the declared state and the real environment, usually caused by a person changing something outside the tool. A firewall rule opened during an incident, a disk resized by a panic-stricken on-call engineer, a subnet deleted and recreated by hand: each is invisible to the template and visible to the next plan.

Drift detection is a comparison, not a feature unique to one product. Terraform plan reports the difference between state, configuration and the refreshed real environment. ARM's what-if operation shows which properties would change. A nightly pipeline that runs the plan and fails on any unexpected difference turns drift from a discovery made during an outage into a ticket raised the next morning. The fix has two directions: change the template to match the intended new state, or change the environment back to match the template. Both are decisions, and both should be recorded.

## Variables, conditionals and functions inside a template

The scripting logic in templates is deliberately small. Variables or parameters hold values that differ between environments, conditionals pick a size or a count, operators compare values, functions transform strings and build names, and data types keep inputs honest.

```hcl
variable "environment" {
  type    = string
  default = "lab"
}

variable "node_count" {
  type    = number
  default = 3
}

locals {
  name_prefix = "ashgrove-${var.environment}"
  is_prod     = var.environment == "prod"
  nodes       = local.is_prod ? var.node_count * 2 : var.node_count
}

resource "cloud_compute_instance" "instrument" {
  count = local.nodes
  name  = "${local.name_prefix}-${count.index + 1}"
}
```

The same idea in an ARM template uses parameters, variables, expressions and the ternary operator, with resource properties referencing functions such as resourceGroup().location. JSON itself is only a data format: it represents numbers, strings, booleans, null, arrays and objects, and it does not natively represent functions, regular expressions or dates, which is why template expressions exist as an extension and why dates arrive as strings. YAML, used by CloudFormation and Ansible, expresses the same structures with indentation and is easier for people to read; it is also easy to break with a stray space.

## Versioning, testing and the audit trail

A template in version control gives the lab a change history: who changed the firewall rule, when, and what the file looked like before. It also gives a rollback path, because the previous version of a template is a working description of the previous environment. CloudFormation's documentation makes that point directly: tracking differences in text templates tracks changes to infrastructure the way developers track source code.

Testing has three levels. Syntax and schema validation catches malformed files before deployment. A plan or what-if run against a non-production account catches unexpected replacements, such as a change that would delete and recreate a disk. Policy checks and template linters catch rules the organization enforces, such as required tags or public access settings. For the lab, the pipeline runs validation and a plan on every pull request, and only a merged change can apply to the instrument account.

Documentation belongs in the repository next to the code. A short README per stack naming the owner, the account, the inputs and the recovery command is worth more than a wiki page that nobody updates. The goal is that a new student can rebuild the cluster on a Tuesday afternoon without asking the technician who left.

:::exam-lens What the objective tests about deploying with code

Objective 2.4 asks you to use code to deploy and configure resources, and it tests the concepts around the code as much as the syntax. The decision rule: match the problem to the property. Need the same environment twice? Declarative template with repeatable deployment. Need to know what will change before it changes? Plan or what-if against recorded state. Need to find why production differs from the repository? Drift comparison. Need to undo a bad change? Previous version of the template. The common wrong turn is treating JSON or YAML as the skill being tested and ignoring idempotence, state and versioning, which are the ideas the distractors usually swap.

:::
