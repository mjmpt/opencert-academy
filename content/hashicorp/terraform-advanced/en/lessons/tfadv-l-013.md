---
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2b
lang: en
title: Discover shared network identifiers with data sources
summary: Query an existing network by stable criteria, then pass its returned identifier
  into a managed resource.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/data-sources
  title: Query data from external sources (HashiCorp)
  checked: '2026-12-13'
  expect:
  - data sources fetch data from the provider
  - Terraform attempts to query data sources during the planning phase
- url: https://developer.hashicorp.com/terraform/language/block/data
  title: data block reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - data source
  - arguments
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: tfadv-l-013
---

:::brief Scenario
A regional health services company is moving a reporting worker into an existing cloud network managed by another team. The worker configuration must find the approved private subnet without taking ownership of it. Reviewers need to see the lookup criteria and confirm that the plan uses the expected network identifier before the worker is created.
:::

## What you need to know

### A data source reads; a resource manages

Terraform configurations describe both objects Terraform manages and information it reads. A `resource` block represents an object whose lifecycle Terraform tracks and can create, update, or destroy. A `data` block represents a read query implemented by an installed provider. It does not declare ownership of the returned object and does not make that object subject to the resource lifecycle in this configuration. This distinction matters when a team consumes a platform built by a separate team.

A data block has a provider-defined type and a local label. For example, `data "aws_subnet" "reporting"` asks the AWS provider to evaluate its `aws_subnet` data source and makes that result available under the local label `reporting`. The provider documentation defines the accepted arguments and returned attributes. Terraform's common reference form is `data.<TYPE>.<LABEL>.<ATTRIBUTE>`, such as `data.aws_subnet.reporting.id`. The type, label, and attribute are not interchangeable. The label is chosen by the author, while type and supported schema come from the provider.

### Make queries narrow and stable

A reliable lookup expresses identity using criteria that distinguish the intended object from other objects. A network ID is usually more specific than a broad name, while tags and parent identifiers can provide useful constraints where IDs vary by environment. The exact filters are provider-specific. Before writing a filter, check the selected provider version's documentation and confirm accepted names, values, and result behavior.

Avoid a query that can match multiple candidates unless the provider's data source explicitly supports and documents that result. Some data sources return a single object and report an error if no matching object exists or if the query is ambiguous. Others return collections. Do not assume that `most_recent` is universally available or appropriate. It is an argument on particular provider data sources, not a general Terraform language feature. For shared infrastructure, a deterministic identifier or a documented tag contract is usually easier to review than a query that silently chooses among changing candidates.

### Data is evaluated as part of the graph

Terraform attempts data-source reads during planning when their arguments are known. The query result then participates in expression evaluation and can appear in the proposed plan. When an argument depends on a value that is unknown until apply, Terraform defers the read until apply. For instance, a lookup whose filter uses an identifier assigned to a resource being created cannot be completed before that identifier exists. The plan indicates that the data will be read later, and resources depending on its result cannot have all arguments resolved during planning.

Terraform infers dependencies from references. If the data source reads a known subnet ID, a resource that uses the returned ID depends on the read result. Explicit `depends_on` is for hidden behavioral dependencies that cannot be expressed through data references. Adding it without need can make a query happen later and reduce what the plan can show. A dependency should explain a real ordering requirement, not compensate for unclear lookup criteria.

### Know the operational boundary

A successful lookup proves only that the configured identity could read a matching object at the time of the operation. It does not prove that the identity can create the new worker, that the subnet has capacity, or that a security policy permits the workload. Those are separate provider permissions and platform checks. Likewise, a data-source result is not a permanent inventory snapshot. A later plan can return different values if the remote object or query inputs change.

| Need | Suitable configuration | What Terraform does |
|---|---|---|
| Create a subnet and manage its lifecycle | `resource` block | Plans changes to the subnet represented in state |
| Reuse an existing subnet by documented criteria | Provider `data` block | Reads and exposes provider-returned attributes |
| Use a value supplied by an operator | Input variable | Accepts a value without querying the provider |
| Share outputs from another Terraform state | Remote-state data source | Reads published state outputs subject to backend access |

## How it works in practice

The platform team tags one subnet with `Purpose = reporting` and publishes its VPC ID through an environment variable or workspace variable. The application team pins and installs its chosen AWS provider version separately. The following illustrates the lookup pattern. Check the provider's version-specific schema before relying on any provider argument, and replace the example variable values with the approved environment inputs.

```hcl
variable "vpc_id" {
  type        = string
  description = "VPC identifier published by the platform team"
}

data "aws_subnets" "reporting" {
  filter {
    name   = "vpc-id"
    values = [var.vpc_id]
  }

  tags = {
    Purpose = "reporting"
  }
}

output "candidate_subnet_ids" {
  value = data.aws_subnets.reporting.ids
}
```

This plural data source illustrates the collection case. It returns matching IDs, not ownership of those subnets. The plan reviewer should establish whether the provider's query gives a useful, deterministic result for this use. If the worker must use exactly one subnet, the configuration should enforce or select exactly one according to the provider schema and the team's policy. It should not pass an uncontrolled list into a field that expects one ID.

For a single known subnet, a provider may offer a singular data source accepting an ID. A managed resource can then consume the returned field:

```hcl
data "aws_subnet" "approved" {
  id = var.approved_subnet_id
}

resource "aws_instance" "reporting" {
  ami           = var.approved_ami_id
  instance_type = "t3.small"
  subnet_id     = data.aws_subnet.approved.id
}
```

These provider-specific names and arguments must be checked against the selected AWS provider documentation and version. The Terraform language feature is the data block and reference expression; the provider supplies the AWS schema. The resource block remains managed by this configuration, while the subnet remains an object that this configuration only reads.

A careful review proceeds in stages. First, inspect the provider requirement and lock file to confirm which provider schema Terraform will install. Second, inspect the data block and its variables. Confirm the VPC identifier and the tag contract come from the intended workspace or environment. Third, run `terraform init` in the intended root module if provider requirements changed, followed by `terraform validate` to check configuration structure. Validation does not contact every API and cannot prove that the query will succeed.

Next, create a plan with the same workspace and inputs intended for the change. Read the plan's data-source section. A known query may show the result during planning. A deferred query may be marked for reading during apply. Inspect downstream resource arguments and confirm they reference the expected attribute. If the plan says a data source will be read later, identify which unknown input caused that deferral and whether the resulting uncertainty is acceptable for the change window.

For a production rollout, use a stable plan artifact and the team's normal approval process. Do not treat an output from an earlier plan as proof about a later plan, because the remote object can change between runs. If a lookup fails, first check provider authentication, region or project context, read permissions, filter names, and whether the object exists. Do not broaden filters until you understand why the exact query failed. A broader query can make a broken change appear to work while selecting an unintended object.

### Incident: a data source returns two plausible networks

During incident INC-274, a deployment selected the wrong shared network even though the data source query returned successfully. The module filters networks by a short name fragment, and both `prod-app-east` and `prod-app-east-legacy` match. The deployment log shows the returned identifier belongs to the legacy network. One engineer argues that the provider returned stale data; another points out that the filter itself is not unique. The inventory record and the returned network name settle the question: the query selected a valid object under an ambiguous criterion. There is no evidence of a stale response.

The team changes the selection contract to use an exact environment label and an owner tag that are maintained by the network group. It first checks the inventory for duplicate matches, then runs a plan with the intended environment input and reviews the resulting identifier in context. The module passes that identifier into the managed resource instead of copying a literal ID into multiple configurations. The data source remains a read of existing infrastructure; it does not create or repair the shared network. The owning team must resolve missing or duplicate inventory attributes before the consumer can safely select one object.

A successful lookup proves only that the provider returned data for the configured query. It does not establish that the object is the one the ticket intended. For a useful query, record the criteria, expected owner, environment, and returned identifying attributes in the review. Avoid relying on display names that can be reused. If multiple matches are possible, make that ambiguity visible and tighten the criteria rather than choosing an arbitrary result. If no match is returned, investigate provider context and source inventory before inventing a replacement identifier.

:::predict INC-274 shows a successful lookup whose returned name is `prod-app-east-legacy`, while the ticket calls for the active production network. What is the correct next step?
Treat the successful response as a valid lookup of the wrong candidate. Tighten the data source criteria using the maintained environment and owner attributes, verify that the intended object is unique, and confirm the returned identity before planning dependent resources. A successful query does not certify that the selected object matches the ticket.
:::

:::warning Common pitfalls
- Declaring an existing object as a resource merely to obtain its ID. Use a provider data source for a read-only lookup, or follow the documented import workflow if Terraform should adopt management.
- Treating the local data label as a provider object name. The label only names the result inside the configuration.
- Assuming all data sources accept the same filters. Check the provider documentation for the exact provider version.
- Allowing a query to match several objects when the consuming argument expects one. Constrain the query or validate the result explicitly.
- Expecting `terraform validate` to prove cloud access. It checks configuration consistency, not live API authorization or object existence.
- Adding `depends_on` to every data block. Prefer references that expose dependencies naturally and add explicit ordering only for a real hidden dependency.
:::

:::exam-lens Exam focus
- Distinguish a read-only data source from a managed resource.
- Read a data address as provider type, local label, and returned attribute.
- Recognize when known query arguments allow a read during planning.
- Explain why computed arguments can defer a query until apply.
- Trace a data attribute into a resource argument and identify the dependency.
:::

## Summary

- Provider data sources query remote or external information and expose attributes to expressions.
- A data block does not manage the remote object's lifecycle.
- Provider documentation defines each data-source type's arguments and results.
- Terraform reads during planning when possible and defers when required values are unknown.
- Review the query context, match cardinality, returned fields, and downstream plan actions.
