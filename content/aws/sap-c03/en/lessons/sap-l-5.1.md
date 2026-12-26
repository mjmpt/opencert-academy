---
id: sap-l-5.1
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-5.1]
lang: en
title: "Design infrastructure as code: templates, modules and reusable patterns"
summary: "Templates are the auditable source of truth. Parameters carry environment variation, modules carry reuse. Change sets preview impact before execution. Drift detection makes manual edits visible. Secrets belong in a secrets store, not in templates."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation (AWS)"
    checked: 2026-12-10
    expect: ["cloudformation"]
  - url: https://docs.aws.amazon.com/cdk/v2/guide/home.html
    title: "What is the AWS CDK (AWS)"
    checked: 2026-12-10
    expect: ["aws cdk", "cloud development kit"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/stacksets-concepts.html
    title: "CloudFormation StackSets concepts (AWS)"
    checked: 2026-12-10
    expect: ["stacksets"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Engineers build each environment by hand in the console. Production was patched in place during an incident, staging differs from production in undocumented ways, and a new account takes six weeks of tickets to reach a known state. You need infrastructure as code design with reviewed templates, parameterised environments and reusable modules that make environments reproducible.
:::

## What you need to know

### Templates as the source of truth

Infrastructure as code describes AWS resources in declarative templates that a service such as CloudFormation provisions in dependency order. A template declares resources, parameters, mappings, conditions and outputs, and CloudFormation creates a stack whose resources are tracked as a unit. Drift from the template is detectable and correctable, which solves the production patch problem by making manual changes visible defects rather than tribal knowledge. Templates belong in version control with review, automated validation and deployment pipelines, so infrastructure change receives the same discipline as application change. Console creation remains useful for learning, but console only production estates cannot be audited or rebuilt reliably.

Parameterisation separates environment variation from resource logic. One template with parameters for CIDR ranges, instance sizes, compliance tags and environment name provision development, staging and production differently without template forks. Conditions deploy optional resources per environment, mappings hold regional values such as AMI identifiers that must stay account and Region correct. Outputs export shared values such as VPC identifiers for consuming stacks. Sensitive values are never plain parameters stored in version control; they reference Secrets Manager or SSM Parameter Store secure strings. The exam expects templates that are reviewed, parameterised and drift managed, not a screenshot of console clicks converted to a file once.

Template testing separates durable IaC practice from file throwing over the wall. Linting catches syntax and common misconfigurations, policy scanning catches security defects, and plan or change set previews across a sandbox account catch dependency and replacement surprises before production. Unit style tests for CDK constructs and module contract tests for Terraform or nested stacks protect reusable patterns when teams refactor them, because a network module change that breaks subnet outputs breaks every consuming application stack at deployment. Parameter validation belongs in the same gate, so an invalid CIDR or environment name fails in pipeline validation rather than mid stack creation with partial resources. Documentation generated from templates, including parameter descriptions and output contracts, keeps consumers aligned without tribal knowledge. Ownership metadata in every template, such as team, service and cost allocation tags applied by default, makes drift and cost reports actionable from day one. Organisations that invest in these pipeline gates discover that infrastructure change velocity rises rather than falls, because reviewers trust previews and tests, and production stack operations become routine deployments instead of negotiated risks. The exam expects IaC answers to include this testing and validation layer alongside template authorship.

### Modularity and stack composition

Large templates become unmaintainable as single files, so design composes stacks by layer: network, shared services, data, application tiers and observability. Nested stacks and CloudFormation StackSets deploy the same template across accounts and Regions from a central account, which is how an organisation standardises landing zones and workload baselines. The AWS Cloud Development Kit lets teams define infrastructure in familiar programming languages and synthesises to CloudFormation templates, adding constructs, testing and reusable libraries at the price of a synthesis step the team must understand and control. Terraform is the multi cloud alternative with its own state and provider model, and the professional design point is consistent tooling, reviewed modules and state discipline rather than tool loyalty.

Module design answers reuse questions with discipline. A VPC module owns CIDR carving, subnet tiers, route tables and gateway placement so application modules consume subnets by output rather than redefining networks. A database module owns encryption, backup, Multi AZ and parameter group choices per environment class. Change impact is contained because a module update flows through its owning stacks with change sets and tests. Circular dependencies between stacks are a design smell solved by layering outputs in the correct direction, typically network outputs consumed downward by application stacks. The scenario staging drift is prevented when both environments are parameter instances of the same module versions.

### Guardrails in code

Code alone does not make infrastructure safe, so IaC design pairs templates with policy. CloudFormation templates are validated in pipelines, cfn lint style checks and security scanners such as Checkov or tfsec equivalents for other tools catch public buckets and unencrypted volumes before deployment, and SCPs plus Config rules provide the runtime backstop when a template mistake reaches an account. Change sets preview stack updates before execution, which is the IaC equivalent of a deployment dry run. Stack policies can protect critical resources from accidental deletion or update during stack operations.

Ownership and lifecycle complete the pattern. Every stack has an owner, a pipeline, a drift review cadence and a deletion procedure that respects data retention and dependent stacks. Decommissioning is a template change too, with snapshots and exports handled deliberately. Naming and tagging standards live in the templates and tag policies so cost allocation from the Domain 3 lesson survives rebuilds. The professional IaC answer is therefore a reviewed, modular, policy checked codebase with pipelines and drift correction, where environments are regenerated rather than remembered.

## How it works in practice

Split the estate into layered stacks with parameters per environment and deploy through StackSets for accounts. The command block creates a stack from the network template with environment parameters.

```bash
aws cloudformation create-stack --stack-name prod-network --template-body file://network.yaml --parameters ParameterKey=Environment,ParameterValue=prod ParameterKey=VpcCidr,ParameterValue=10.40.0.0/16 --capabilities CAPABILITY_NAMED_IAM --region us-east-1
```

Step 1: move existing production resources under template control by importing or rebuilding in a maintenance window, and record every manual change found during import as a defect to prevent recurrence.

Step 2: factor templates into network, data, application and observability stacks with explicit outputs and parameters per environment. Remove secrets from parameters and reference the secrets store instead.

Step 3: deploy stacks through pipelines with validation, security scanning and change set review. Use StackSets to roll baseline stacks to new accounts from the central account.

Step 4: enable drift detection on a schedule, alert on drift, and correct drift by template change or planned import, never by accepting console edits as the new truth.

### Comparison

| IaC element | Design purpose | Failure it prevents |
| --- | --- | --- |
| Parameterised templates | One design, many environments | Forked templates that drift apart |
| Layered stacks with outputs | Contained change and clear dependencies | Circular stacks and accidental cross layer edits |
| StackSets across accounts | Standard landing zone and baselines | Hand built accounts with inconsistent settings |
| Change sets and scanning | Preview and policy check before applying | Surprise destructive updates to production |
| Scheduled drift detection | Console edits become visible defects | Production patched in place and forgotten |

:::predict A reviewed template change proposes a public storage setting and embeds a database password as a parameter default. What should the reviewer require before approving the infrastructure change?
Reject the public exposure unless an approved requirement justifies it, and remove the password from the template. Put the secret in a managed secrets store and grant the deployment or workload role only the access it needs. Review the change set for its actual resource impact, validate the template and policy checks, then promote the same reviewed artefact through the environments. Parameters should express non-secret environment variation. The template and its change history remain the auditable source of truth.
:::

:::warning Common pitfalls
- Building production in the console and documenting it afterwards from memory.
- Forking a template per environment until staging and production encode different systems.
- Storing database passwords as plain template parameters in version control.
- Applying stack updates without change sets on stateful production resources.
- Accepting drift as normal instead of correcting it through the template.
:::

:::exam-lens Exam focus
- Define infrastructure in reviewed, parameterised templates under version control.
- Compose stacks by layer with outputs flowing to consuming stacks.
- Deploy baselines across accounts and Regions with StackSets.
- Validate, scan and preview changes with change sets before applying.
- Detect and correct drift on a schedule.
:::

## Summary

- Templates are the auditable source of truth.
- Parameters carry environment variation, modules carry reuse.
- Change sets preview impact before execution.
- Drift detection makes manual edits visible.
- Secrets belong in a secrets store, not in templates.
