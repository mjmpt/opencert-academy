---
exam: terraform-advanced
lang: en
level: Professional
summary: Build and review advanced Terraform configurations, state workflows, reusable
  modules, provider setups, automation, and HCP Terraform governance.
audience: Terraform practitioners who can read HCL and operate a terminal, and who
  need to design, review, or troubleshoot shared infrastructure workflows.
goal: Use Terraform CLI and language features safely across resource lifecycle operations,
  dynamic configuration, remote state, modules, providers, automation, and HCP Terraform
  collaboration.
topics:
- Initialize configurations, select providers, create and review plans, apply approved
  changes, and destroy resources safely
- Reconcile state, drift, imports, and resource address changes
- Validate dynamic configuration with data sources, functions, conditions, meta-arguments,
  variables, outputs, and complex types
- Protect sensitive values and integrate Vault without treating Terraform state as
  a secret store
- Constrain Terraform, provider, and module versions and operate remote state
- Build automation workflows and share data across configurations and workspaces
- Create, call, version, and refactor reusable modules
- Configure provider sources, aliases, authentication, upgrades, and troubleshooting
- Review HCP Terraform runs, workspaces, access controls, dynamic credentials, and
  policy enforcement
origin: ai-draft
status: draft
sources:
- url: https://developer.hashicorp.com/certifications/terraform-advanced
  title: Terraform Authoring & Operations Advanced (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Terraform Authoring & Operations Advanced
- url: https://developer.hashicorp.com/terraform/tutorials/pro-cert/adv-review
  title: Advanced exam content list (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Manage resource lifecycle
---
This course covers the full advanced Terraform workflow, from preparing a root configuration through reviewing a controlled infrastructure change. Begin with initialization, provider and module installation, planning, applying, destroying, and the state operations that preserve resource identity. The lessons then develop HCL validation, data sources, functions, conditions, meta-arguments, variable contracts, outputs, and sensitive data practices, including Vault integration.

Later sections address CLI, provider, and module version constraints; remote state; automation; and ways to share data across separate configurations and workspaces. You will create and call reusable modules, manage module releases, and refactor existing resources into modules. Provider lessons cover plugin architecture, source addresses, aliases, upgrades, authentication, and troubleshooting. The final section follows HCP Terraform runs and workspaces, reviews access and dynamic credentials, and applies policy as code.

Use the scenarios to practice deciding what to inspect before a change proceeds. Commands and configuration examples are intended to support a reviewable workflow: initialize the intended root, examine state and plan context, confirm the proposed actions, and apply only after the required review. The course follows the published objective areas and links to HashiCorp documentation for the product behavior described.
