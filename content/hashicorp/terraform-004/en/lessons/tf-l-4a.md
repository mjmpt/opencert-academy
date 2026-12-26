---
id: tf-l-4a
exam: terraform-004
exam_version: Terraform 1.12
objective_ids:
- tf-4a
lang: en
title: Differentiate resource and data blocks
summary: Choose resource blocks to manage lifecycle and data blocks to read information
  from an external object.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/data-sources
  title: Query data from external sources
  checked: '2026-12-12'
  expect:
  - fetch data from a range of data sources, including APIs, external Terraform workspaces, and function outputs
- url: https://developer.hashicorp.com/terraform/language/resources
  title: Learn about the workflow for creating and managing resources declared with
    the `resource` block in Terraform
  checked: '2026-12-12'
  expect:
  - workflow for creating and managing resources in Terraform configuration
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
An operations team is adding a firewall rule to an application stack that must use an existing virtual network. The network is owned by a central team and must not be recreated or deleted by the application stack. The author needs a resource for the rule and a data source to look up the shared network, with a clear boundary between ownership and reference.
:::

## What you need to know

### Purpose and decision boundary

A resource block declares an object that Terraform manages through a provider. Terraform creates, updates, and can destroy that object as configuration and state change. A resource has a type and local name, such as resource "example_firewall_rule" "app_ingress". The type identifies the provider resource schema, while the local name becomes part of the Terraform address used in references and state.

### Operational behavior

A data block, commonly called a data source, reads information from an external object or system. The configuration describes what to query, and provider logic retrieves the result during planning or another evaluation stage. A data source does not declare lifecycle ownership of the object it reads. Its attributes can then be referenced by managed resources, such as using an existing network identifier when creating a rule.

The ownership question is the reliable selection test. If this configuration should create or manage the lifecycle of the object, declare a resource. If another owner or system controls the object and this configuration only needs its attributes, query it with a data block. Do not create a duplicate resource merely to obtain an identifier. That can result in competing ownership and unintended changes.

### Inputs, scope, and review

Data source arguments constrain the lookup, while computed attributes expose the returned information. For example, a network data source may use a stable name and resource group to find an existing network, then a firewall resource can reference its identifier. The query must uniquely identify the intended object according to the provider schema. If the lookup is ambiguous or returns no match, planning should fail rather than silently selecting a different resource.

Terraform may defer a data source read until apply if its arguments depend on values that are unknown during planning or if dependencies require it. Therefore not every data result is guaranteed to be known in an early plan. A plan can show values as known after apply. This is a timing issue, not a change in ownership semantics: a data source still reads, while a resource still manages.

## How it works in practice

The network team needs to attach an application to an existing shared network. It reads the network as a data source because a separate platform team owns its lifecycle.

```shell
data "example_network" "shared" {
  name                = "prod-shared"
  resource_group_name = "network-platform"
}

resource "example_firewall_rule" "app_ingress" {
  network_id = data.example_network.shared.id
  name       = "app-https"
  protocol   = "tcp"
  port       = 443
}
```

In the firewall example, the central network team publishes a stable naming convention and grants read access to the application deployment identity. The application stack queries that network and manages only its own firewall rule. This separation lets the central team change network internals within its lifecycle while downstream configuration consumes the published identifier. It also avoids adding a second owner for the network.

### Interpret the result

Resource references create implicit dependencies when one resource argument uses another resource attribute. A data source can also participate in references, but it is conceptually a read operation. Use explicit depends_on only when the dependency is real but not expressed by data flow. Unnecessary dependencies can delay reads and obscure why an operation must wait.

A data source is not a general way to import an object into Terraform management. If Terraform must manage an existing object, use the appropriate import workflow and a resource block. Reading an object does not add it to the resource lifecycle in state. Likewise, a resource block is not merely a query: it asserts desired management and can cause create, update, replace, or delete actions.

### Review evidence and handoff

Review block labels and addresses carefully. A resource address includes its resource type and local name. A data source address begins with data and includes its data source type and local name. This distinction appears in expressions and plans. In a large configuration, clear local names such as shared_network and app_rule make ownership easier for operators to recognize.

The exam objective asks you to distinguish lifecycle management from information lookup. Read a scenario for the owner, not just for whether an object already exists. Existing objects can be imported for management or queried for reference, depending on intended ownership. The central network in this scenario is only queried; the application firewall rule is managed.

Ownership decisions should be written down when multiple teams share an environment. Record which state owns each resource, which team publishes identifiers, and which consumers use data lookups. This avoids two configurations independently declaring the same object as a resource. It also simplifies incident response: the owning team changes lifecycle settings, while consumers update their query selectors or references. When ownership changes, plan an explicit handoff that includes state and configuration work. Simply changing a data block into a resource declaration does not transfer ownership safely by itself.

## Comparison

| Block | Terraform role | Lifecycle intent |
| --- | --- | --- |
| resource | Declares an object managed by a provider | Create, update, replace, or destroy as configuration changes |
| data | Queries information from an external object or system | Read attributes without taking lifecycle ownership |

This distinction keeps ownership decisions visible in reviews and prevents accidental adoption.

### Diagnostic follow-up

The plan shows a read for `data.example_network.shared` and a create for `example_firewall_rule.app_ingress`. The application team is expected to own only the rule. Confirm the data lookup resolves the central network name and resource group, and verify the planned rule consumes that exact ID. If the plan proposes replacing or destroying the network, stop: the configuration should be a data block for this ownership model. Check the addresses and state owner rather than assuming that an existing object is already managed by this workspace.

:::predict The plan reads the shared network and creates the rule, but a reviewer sees a proposed network replacement. What should be checked before approval?
Confirm whether the network is declared as a resource in this workspace or only read as data, and inspect the address and state ownership. For this scenario the shared network stays a data source; the application stack should manage only its firewall rule. A read does not transfer lifecycle ownership.
:::

:::warning Common pitfalls
A resource block declares an object whose lifecycle Terraform manages; a data block reads information that another system or configuration owns. If an operator asks Terraform to adopt an existing network, a data source is not a substitute for import because it does not create a managed binding. Conversely, declaring a resource for an object that should remain externally owned can create an unwanted lifecycle claim.
:::

:::exam-lens Exam focus
Data-source results may depend on values that are unknown until apply, so a lookup can be deferred and its attributes remain unknown during planning. A plan that cannot show the final identifier may still be valid, but the dependency should be understood. Prefer a direct resource reference when Terraform manages the producer, and use a data source when querying an independently owned object through the provider's documented lookup.
:::

## Summary

- A resource block declares an object whose lifecycle Terraform manages.
- A data source reads an object or information managed elsewhere.
- Use ownership as the main decision point between resource and data blocks.
- Import is the adoption path when Terraform must manage an existing object.
- Review plans for deferred reads and unexpected lifecycle changes.
