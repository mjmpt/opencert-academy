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
  - url: https://docs.ansible.com/projects/ansible/latest/playbook_guide/playbooks_checkmode.html
    title: "Validating tasks: check mode and diff mode (Ansible)"
    checked: 2027-01-02
    expect:
      - "modules that support check mode report the changes they would have made."
      - "modules that do not support check mode report nothing and do nothing."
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

CloudFormation uses templates and stacks. A template describes resources and settings, and a stack records the resources managed together. A change set previews proposed changes before an update is applied. Keep the prior template in version control so the team can review it and propose a reversal. Reapplying an older template is not an automatic undo for data changes or external side effects, so the rollback procedure must identify those separately.

| Tool or format | File shape | State kept by | Preview before change |
|---|---|---|---|
| Terraform | HCL configuration | Terraform state file or remote backend | terraform plan |
| ARM templates | JSON template | Azure Resource Manager | what-if operation |
| CloudFormation | JSON or YAML template | CloudFormation stack | change set |
| Ansible | YAML playbook | Desired state checked against the target by modules | `ansible-playbook --check`, a simulation with module limits |


## Try the configuration logic

This browser exercise does not connect to a cloud account or create resources. It checks the small scripting decisions that feed a repeatable deployment: environment input, a condition, arithmetic, and deterministic names. The output is a simulated plan summary. In a real workflow, provider validation and a plan or what-if review must still happen before apply.

```oca-lab
{
  "id": "cloudplus-24-iac-plan-v1",
  "type": "code",
  "lang": "python",
  "file": "plan_names.py",
  "title": "Calculate a repeatable deployment plan",
  "prompt": "Complete the condition so production doubles the base node count and other environments keep it unchanged. Build names from 1 through nodes, then print the count and each name. The expected production output is six nodes named ashgrove-prod-1 through ashgrove-prod-6.",
  "trademark": "Simulated configuration exercise based on HashiCorp Terraform and Microsoft Azure Resource Manager documentation. Terraform is a trademark of HashiCorp. Microsoft and Azure are trademarks of Microsoft Corporation. OpenCert Academy is not affiliated with these organizations.",
  "hint": "Use if environment == \"prod\": and indent nodes = base_count * 2 below it. After print(nodes), loop over range(1, nodes + 1) using index. Print the prefix, environment and str(index) joined by hyphens.",
  "starter": "environment = \"prod\"\nbase_count = 3\nnodes = base_count\n# Apply the production rule here.\nprint(nodes)\n# Print each planned name here.\n",
  "tests": [
    {
      "name": "Uses an environment condition to calculate the desired count",
      "mustMatch": "if\\s+environment\\s*==\\s*[\\\"]prod[\\\"]\\s*:\\s*nodes\\s*=\\s*base_count\\s*\\*\\s*2",
      "failMsg": "Add a production condition that doubles base_count. Keep the starter input at 3."
    },
    {
      "name": "Builds one deterministic name per planned node",
      "mustMatch": "for\\s+index\\s+in\\s+range\\s*\\(\\s*1\\s*,\\s*nodes\\s*\\+\\s*1\\s*\\)\\s*:\\s*print\\(",
      "expectOutput": "6\nashgrove-prod-1\nashgrove-prod-2\nashgrove-prod-3\nashgrove-prod-4\nashgrove-prod-5\nashgrove-prod-6",
      "failMsg": "Loop from 1 through nodes and print one name per iteration, after the count."
    }
  ]
}
```

A successful simulated output confirms only the arithmetic and naming shown in the exercise. It does not confirm that a provider accepts a resource definition or that an account has quota. A deployment review still checks the resource type, region, permissions, policy, capacity and any required approval. Keep the generated plan as evidence, then compare the real preview with the intended change before applying it.

## State: the ledger the tool reconciles against


Declarative tools still need to know which real objects they created. Terraform keeps that in a state file, which records which remote objects belong to which resource instances in the configuration. Before an operation it refreshes the state against the real environment, then compares that picture with the configuration to decide what to change.

The file is a JSON document, and HashiCorp warns against editing it by hand, pointing instead to the terraform state command for basic modifications. By default it lives beside the configuration as terraform.tfstate with a backup copy, which is fine for one person and risky for a team. For a team, use HCP Terraform or a remote backend configured for secure shared access and locking. Check the backend's capabilities and access controls rather than assuming every backend provides them. The file can contain secrets, so avoid storing it in version control without those protections.

This is the difference between a rebuild that works and one that nearly works. Ashgrove's console rebuild lost the backup schedule because nothing recorded that the schedule existed. A state file plus a template records both the resource and the fact that the tool owns it.

:::warning State files leak secrets

A Terraform state file stores attribute values, and some resource attributes are passwords, connection strings or keys. A state file committed to a public repository has leaked credentials even if the configuration contains none. Keep state in a backend with access control and encryption, restrict who can read it, and treat the bucket or workspace holding it as a security boundary in its own right.

:::

## Drift: when the console wins a round

Drift is the difference between the declared state and the real environment, usually caused by a person changing something outside the tool. A firewall rule opened during an incident, a disk resized by a panic-stricken on-call engineer, a subnet deleted and recreated by hand: each is invisible to the template and visible to the next plan.

Drift detection is a comparison, not a feature unique to one product. Terraform plan reports the difference between state, configuration and the refreshed real environment. ARM's what-if operation shows which properties would change. A nightly pipeline that runs the plan and fails on any unexpected difference turns drift from a discovery made during an outage into a ticket raised the next morning. The fix has two directions: change the template to match the intended new state, or change the environment back to match the template. Both are decisions, and both should be recorded.

## Variables, conditionals and functions inside a template

The scripting logic in templates is deliberately small. Variables or parameters hold values that differ between environments, conditionals pick a size or a count, operators compare values, functions transform strings and build names, and data types keep inputs honest.

The following is a logic fragment, not a complete deployable configuration. It demonstrates typed inputs, a conditional, an operator, a function-like interpolation, and repeatable naming. A real deployment must use a provider and resource type that exist in the target environment, plus provider-specific required properties. `terraform validate` can check configuration structure after those dependencies are declared. A valid syntax check alone cannot prove that the selected size, permissions, quotas, or availability settings meet the workload requirements.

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

output "planned_names" {
  value = [for index in range(local.nodes) : "${local.name_prefix}-${index + 1}"]
}
```

The same idea in an ARM template uses parameters, variables, expressions and the ternary operator, with resource properties referencing functions such as resourceGroup().location. JSON itself is only a data format: it represents numbers, strings, booleans, null, arrays and objects, and it does not natively represent functions, regular expressions or dates, which is why template expressions exist as an extension and why dates arrive as strings. YAML, used by CloudFormation and Ansible, expresses the same structures with indentation and is easier for people to read; it is also easy to break with a stray space.

## Versioning, testing and the audit trail

A template in version control gives the lab a change history: who changed the firewall rule, when, and what the file looked like before. A prior template can help propose a rollback, but it does not prove that the real environment still matches that version or undo external side effects. Compare a plan or change set with the current environment, then check data and service compatibility before applying a reversal.

Testing has three levels. Syntax and schema validation catches malformed files before deployment. A plan or what-if run against a non-production account catches unexpected replacements, such as a change that would delete and recreate a disk. Policy checks and template linters catch rules the organization enforces, such as required tags or public access settings. For the lab, the pipeline runs validation and a plan on every pull request, and only a merged change can apply to the instrument account.

Documentation belongs in the repository next to the code. A short README per stack naming the owner, the account, the inputs and the recovery command is worth more than a wiki page that nobody updates. The goal is that a new student can rebuild the cluster on a Tuesday afternoon without asking the technician who left.

:::exam-lens What the objective tests about deploying with code

Objective 2.4 asks you to use code to deploy and configure resources, and it tests the concepts around the code as much as the syntax. The decision rule: match the problem to the property. Need the same environment twice? Declarative template with repeatable deployment. Need to know what will change before it changes? Plan or what-if against recorded state. Need to find why production differs from the repository? Drift comparison. Need to undo a bad change? Previous version of the template. The common wrong turn is treating JSON or YAML as the skill being tested and ignoring idempotence, state and versioning, which are the ideas the distractors usually swap.

:::
