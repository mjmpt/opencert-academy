---
id: tfadv-l-029
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-4a
lang: en
title: Design a reusable child module
summary: Define a module boundary with typed inputs, managed resources, outputs, and
  a standard file layout.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/modules/develop
  title: Creating Modules
  checked: '2026-12-13'
  expect:
  - A module is a container for multiple resources
  - standard module structure
- url: https://developer.hashicorp.com/terraform/language/values/variables
  title: Input Variables
  checked: '2026-12-13'
  expect:
  - Use input variables to add module arguments
  - variable block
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
A regional operations team repeatedly builds the same small web tier for internal services. Each deployment needs a security group and one virtual machine, but teams have copied slightly different versions of the configuration into separate repositories. An audit found inconsistent port rules and unclear ownership of the machine image input. The platform engineer will extract a child module with a narrow interface and test it from a root configuration.
:::

## What you need to know

### A module is a configuration boundary

A Terraform module is a collection of resources managed together. Every Terraform configuration starts as a root module. A configuration can call child modules, which organize resource definitions behind inputs and outputs. A module is useful when a collection has a stable purpose and its consumers need a smaller interface than the provider resources expose.

The boundary should reflect an operational unit. A web-tier module might manage a security group and compute instance together because they share a lifecycle and service owner. It should not hide unrelated database policy merely to reduce the number of files. Too broad a module makes changes risky. Too narrow a module can force callers to wire many low-level objects together repeatedly.

Each resource in a module has an address scoped by the module call. A root resource named `aws_instance.web` is different from a resource inside `module.web.aws_instance.this`. Module boundaries therefore affect state addresses. Creating a module from resources already managed at the root requires a deliberate refactoring plan. This lesson builds a new module; moving existing managed objects is a separate operation and must not be treated as a formatting change.

### Separate inputs, implementation, and outputs

Inputs let callers supply the values that legitimately vary, such as a subnet identifier, instance size, or service name. Declare variables with types so Terraform can reject incompatible values early. Add descriptions for values that need operational context. Use validation when the module can enforce a meaningful invariant, such as a name length or an allowed environment label.

Keep provider-specific implementation inside the module where possible. A module should not require callers to know every resource argument if those details are standard for the service. At the same time, do not invent inputs for values that should be fixed by a documented platform standard. An excessively configurable module becomes a thin wrapper and does little to prevent drift.

Outputs expose selected results to the caller. A module might return an instance ID or private address when downstream configuration needs it. Outputs are the module's public interface, so name and document them according to their meaning. Avoid exposing every internal attribute. If the consumer only needs one identifier, return that identifier rather than making consumers depend on the internal resource address.

### Use standard files without relying on file order

Terraform loads all `.tf` files in a directory as one module. The common structure places resources in `main.tf`, input variables in `variables.tf`, outputs in `outputs.tf`, and provider requirements in `terraform.tf`. These filenames help readers. Terraform does not interpret them as separate execution phases, and it does not depend on alphabetical filename order.

A small module often has a root README that describes its purpose, inputs, outputs, and an example. Version constraints belong in the module's Terraform requirements when the module depends on a minimum Terraform feature or provider capability. A reusable module should state its supported range rather than assuming every caller has the same local setup.

### Keep the provider configuration at the root

Child modules normally declare provider requirements, including provider source and version constraints, but receive provider configurations from their caller. This keeps authentication and account selection under the root configuration's control. A child module that embeds credentials or configures a provider for one account is harder to reuse and can create confusing behavior.

The module should focus on the resources and interface it owns. The root configuration chooses which provider configuration reaches the module, which environment-specific inputs to pass, and how the module's outputs connect to other components. This division makes it possible to review the same child module in different root configurations while keeping credentials out of module code.

## How it works in practice

The platform team creates `modules/web-tier`. This example uses a provider-specific resource shape as an illustration; check the selected provider's resource documentation before deployment. The module files define its contract and implementation.

```hcl
# modules/web-tier/variables.tf
variable "name" {
  description = "Short service name used in resource labels."
  type        = string

  validation {
    condition     = length(var.name) >= 3 && length(var.name) <= 20
    error_message = "name must contain 3 to 20 characters."
  }
}

variable "subnet_id" {
  description = "Subnet where the web instance will be placed."
  type        = string
}

variable "vpc_id" {
  description = "VPC that contains the selected subnet."
  type        = string
}

variable "instance_type" {
  description = "Approved compute size for this service."
  type        = string
}
```

The type declarations make the input contract visible. The name validation runs during Terraform validation when the expression can be evaluated. It does not prove that the name is accepted by an external API, so provider-side validation can still fail later.

```hcl
# modules/web-tier/main.tf
resource "aws_security_group" "web" {
  name        = "${var.name}-web"
  description = "Web access for ${var.name}"
  vpc_id      = var.vpc_id

  ingress {
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["10.20.0.0/16"]
  }
}

resource "aws_instance" "web" {
  ami                    = data.aws_ami.approved.id
  instance_type          = var.instance_type
  subnet_id              = var.subnet_id
  vpc_security_group_ids = [aws_security_group.web.id]
}
```

The snippet shows the module boundary, not a complete provider configuration. In a real module, the AMI lookup and its selection criteria must be defined in the module or passed as an explicit input. The security group reference creates an implicit dependency: Terraform can order the instance after the group without an extra `depends_on` declaration.

```hcl
# modules/web-tier/outputs.tf
output "instance_id" {
  description = "Identifier of the managed web instance."
  value       = aws_instance.web.id
}

output "private_ip" {
  description = "Private address assigned to the web instance."
  value       = aws_instance.web.private_ip
}
```

The root configuration calls the module and provides values. Its provider configuration and credentials should be supplied through the team's approved execution environment, not embedded in this example.

```hcl
module "payments_web" {
  source        = "./modules/web-tier"
  name          = "payments"
  subnet_id     = var.private_subnet_id
  instance_type = "approved.small"
}

output "payments_instance_id" {
  value = module.payments_web.instance_id
}
```

During review, run `terraform fmt -check` and `terraform validate` from the root configuration after initializing the required providers. Inspect the plan in a safe environment and confirm the selected image, network, and security rules. The module code alone cannot establish that the referenced subnet belongs to the expected network or that the image meets the organization's patch standard. Those are review requirements for the complete configuration.

### Compare design choices

| Design choice | Useful when | Operational tradeoff |
| --- | --- | --- |
| Input variable | Callers must choose a legitimate deployment value | Too many inputs expose implementation detail |
| Local value | The module derives a repeated expression internally | It is not part of the caller's interface |
| Output | A caller needs a stable result from the module | Exposing internals couples consumers to resources |
| Separate child module | A resource collection has a clear owner and repeatable use | The module address becomes part of state identity |

:::predict Three repositories contain nearly identical web-tier resources. Their security group rules differ, and each caller passes an image identifier through a differently named variable. The service owner wants to reuse the web tier but keep database policy independent. What module boundary best fits the evidence?
A child module for the web tier is the fitting boundary. The repeated lifecycle includes the security group and virtual machine, and the inconsistent rules show why one reviewed implementation and typed input contract would help. Database policy has a separate owner and lifecycle, so including it would expand the module beyond the repeated operational unit. Define clear inputs for the image and approved network settings, manage the web resources inside the child module, and expose only outputs callers need. Then test the module through a root configuration. The evidence supports reuse around the repeated web service, not a generic module for every resource and not a wrapper around a single low-level object.
:::

```oca-lab
{
  "id": "terraform-advanced-029-branch",
  "type": "branch",
  "title": "Choose the module boundary",
  "prompt": "Three teams repeat the same web-tier security group and virtual machine, but image input names and ingress rules differ. Database policy has a separate owner. Which design should the platform engineer propose?",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "Three teams repeat the same web-tier security group and virtual machine, but image input names and ingress rules differ. Database policy has a separate owner. Which design should the platform engineer propose?",
      "choices": [
        {
          "label": "Create a web-tier child module with typed inputs for the image and approved network settings, and outputs callers need.",
          "verdict": "best",
          "outcome": "Evidence-based response selected",
          "explain": "The repeated web lifecycle merits a common interface, while separate ownership argues against absorbing database policy.",
          "next": "followup"
        },
        {
          "label": "Put web resources and database policy into one broad module to maximize reuse.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "The module declaration, rather than caller naming, defines its accepted interface."
        }
      ]
    },
    "followup": {
      "prompt": "The child module is available and its declared input and output names are known. What should the root author verify before adoption?",
      "choices": [
        {
          "label": "Rely on matching variable names in the caller without checking the child interface.",
          "verdict": "avoid",
          "outcome": "The operational risk remains",
          "explain": "A caller cannot safely assume inputs that the child module does not declare."
        },
        {
          "label": "Check that root arguments match declared child inputs and downstream references use declared outputs.",
          "verdict": "best",
          "outcome": "Module reuse depends on an explicit compatible interface.",
          "explain": "The child module contract defines accepted arguments; caller naming alone does not prove a valid call."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- Using loosely typed inputs makes errors harder to locate. Declare the narrowest practical type and document the expected meaning.
- Adding validation that simply repeats a provider's entire schema creates maintenance work. Validate important module-level rules and let the provider validate provider-specific details.
- Naming files as if they control execution order leads to false assumptions. Terraform loads the directory as one configuration.
- Returning a resource's full set of attributes creates a brittle interface. Export only values consumers need.
- Putting credentials in a module couples code to one account and risks disclosure. Let the root execution context provide authentication.
- Extracting already-managed resources without considering their addresses can look like new resources to Terraform. Plan a state-aware refactor separately.
:::

:::exam-lens Exam focus
- Identify when a group of resources forms a coherent reusable module.
- Distinguish inputs, internal implementation, and outputs.
- Recognize the conventional module file layout and that file names do not define evaluation order.
- Keep provider requirements in the module while managing provider configuration at the appropriate caller boundary.
- Review how a module address affects references and managed resource identity.
:::

## Summary

- A module groups resources around a clear purpose and owner.
- Typed variables define the caller-facing input contract.
- Resources implement the module's behavior; outputs expose selected results.
- Standard filenames improve readability, but Terraform loads all `.tf` files in the module together.
- Keep credentials and environment selection in the root execution context.
- Treat migration of existing resources into a module as a state-aware change.
