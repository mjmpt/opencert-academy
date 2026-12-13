---
exam: terraform-004
lang: en
level: Associate
summary: Plan infrastructure changes, manage Terraform state and modules, and review runs in HCP Terraform.
audience: Administrators and developers preparing for Terraform Associate 004 who can use a terminal and read infrastructure configuration.
goal: Review a proposed change, explain what Terraform will do and decide when it is safe to apply the plan.
topics:
- Infrastructure as code and provider requirements
- The init, plan and apply workflow
- Configuration, expressions and reusable modules
- State, drift and infrastructure maintenance
- HCP Terraform workspaces and projects
origin: ai-draft
status: draft
sources:
- url: https://developer.hashicorp.com/terraform/tutorials/certification-004/associate-review-004
  title: Terraform Associate review (HashiCorp)
  checked: '2026-12-12'
  expect:
  - terraform associate
- url: https://developer.hashicorp.com/terraform/intro
  title: Terraform Overview (HashiCorp)
  checked: '2026-12-12'
  expect:
  - terraform is an infrastructure as code tool
---

A pull request changes the network range for a service. How can you tell which resources Terraform will replace? Start with the configuration and provider requirements, then read the plan alongside the state that links those resources to real infrastructure.

The 37 lessons cover all eight domains of Terraform Associate 004. Work through the examples in a disposable environment. Before applying a change, identify the workspace, check which state it uses and review the proposed actions. The 111 practice questions include decisions about module versions, drift and team workflows in HCP Terraform.
