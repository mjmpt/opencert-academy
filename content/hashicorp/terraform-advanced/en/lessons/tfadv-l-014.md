---
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-2b
lang: en
title: Query provider data safely across environments
summary: Control provider context, query timing, and data-source selection when configurations
  consume shared services.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/language/data-sources
  title: Query data from external sources (HashiCorp)
  checked: '2026-12-13'
  expect:
  - data sources fetch data from the provider
  - Alternate provider configurations
- url: https://developer.hashicorp.com/terraform/language/meta-arguments/depends_on
  title: depends_on meta-argument reference (HashiCorp)
  checked: '2026-12-13'
  expect:
  - hidden resource or module dependencies
  - data blocks
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: tfadv-l-014
---

:::brief Scenario
A logistics company runs a central DNS zone and separate application accounts for staging and production. A new service must read the zone identifier from the central account, then create records in the application account. An earlier review found that a data lookup used the default provider and silently queried the wrong region, so the team now requires explicit provider context and a plan review of every returned identifier.
:::

## What you need to know

### Provider context is part of the query

A data source is implemented by a provider and uses a provider configuration to contact the relevant API. If the root module has multiple configurations for the same provider, a data block can select an alias through its `provider` meta-argument. That selection controls settings such as account credentials, region, or endpoint according to the provider's schema. A data-source label such as `central_zone` is descriptive text only. It does not select an account or establish authorization.

Without an explicit provider reference, Terraform associates a data block with the default provider configuration for that provider type. That behavior is convenient for a single-account root module but can be dangerous in a multi-account configuration if the default changes. For cross-account reads, make the intended alias visible and verify its actual authentication context. An alias named `central` does not prove that credentials represent the central account. Use the organization's approved identity mechanism and check identity through its normal controls.

Child modules add another boundary. Provider configurations are generally configured in the root module and passed to child modules through the module call. A child module can declare provider requirements and aliases it expects, but the caller decides which configured provider instance it supplies. When a module must read from one account and create in another, document and pass both provider configurations deliberately. Do not assume that defining an alias in the root automatically makes it available inside every child module.

### Query result timing affects plans

A data source with fully known arguments can usually be read during Terraform's planning refresh. The refreshed attributes then appear in the plan's expression evaluation. If one or more arguments depend on a resource value that will only be known after apply, Terraform cannot complete the query during planning. It defers the read and marks attributes as computed until apply. Downstream resources using those values may also have arguments that cannot be fully shown in the plan.

This is not necessarily an error. It is a property of the dependency graph and available information. The operational question is whether reviewers can still understand the planned effect before approval. If the lookup is intended to identify an existing shared object, prefer a known stable input such as a published identifier or a controlled variable. If the object is created in the same operation, use the newly created resource's attributes directly when possible instead of querying for it again.

An explicit `depends_on` can order a data read after an upstream resource when there is a genuine dependency that Terraform cannot infer from argument references. It should be used sparingly. A broad dependency on a module can delay many operations, obscure the reason for ordering, and cause values to be unknown for longer. Prefer a direct expression reference, because it both communicates the data flow and gives Terraform a precise graph edge.

### Data sources are not a security boundary

A lookup can expose attributes to plans, outputs, logs, or downstream resources. Treat returned values according to their sensitivity. Marking a value sensitive affects presentation in Terraform output, but does not replace access controls or secure state handling. A data source also does not grant least privilege by itself. The provider identity needs read permissions for the query, and separate permissions for any managed changes.

Remote-state data sources deserve special attention. They can provide outputs from another Terraform state, but access to the state backend may expose more than the specific output being consumed, depending on backend and state handling. Use them only when the producer-consumer contract and access model are acceptable. When a stable identifier can be exchanged through a more narrowly scoped interface, consider whether that interface better fits the organization's boundary.

| Situation | Preferred approach | Review point |
|---|---|---|
| Query in one account with a single provider context | Default provider configuration | Confirm the selected workspace and provider inputs |
| Query a central account from a multi-account root | Explicit aliased provider | Verify alias mapping and authenticated identity |
| Use an object created in the same graph | Reference the resource attribute | Avoid a redundant lookup and preserve dependency visibility |
| Read a value published by another state | Remote-state data source | Confirm backend access and output contract |
| Enforce hidden ordering | Narrow `depends_on` | Explain why argument references do not express the dependency |

## How it works in practice

The root configuration declares two AWS provider configurations. Authentication values are intentionally omitted because the execution environment supplies them through an approved mechanism. The central alias performs the read; the default configuration creates an application record. Provider-specific arguments must be checked against the exact AWS provider version selected by the project.

```hcl
provider "aws" {
  region = var.application_region
}

provider "aws" {
  alias  = "central"
  region = var.dns_region
}

data "aws_route53_zone" "shared" {
  provider     = aws.central
  name         = var.zone_name
  private_zone = false
}

resource "aws_route53_record" "service" {
  zone_id = data.aws_route53_zone.shared.zone_id
  name    = "api.${var.zone_name}"
  type    = "A"
  ttl     = 60
  records = [var.service_address]
}
```

The key Terraform-language decision is explicit provider selection on the data block. The example's zone lookup arguments and resource arguments belong to the AWS provider schema and should be validated against its documentation. The root module should also constrain the provider version and commit the dependency lock file according to team policy. A lock file makes provider selection reproducible, but it does not ensure the credentials point to the intended account.

The data reference in `zone_id` gives Terraform a direct dependency. When the zone name and provider configuration are known, Terraform can normally query the zone while planning. The plan can then display the record change using the returned zone identifier. If the zone name or another query argument is unknown until apply, the read may be deferred. Review the plan indicator and identify the source of the unknown value rather than assuming the query occurred already.

A disciplined change review checks four pieces of context together. Confirm the root module and workspace first, because variables and state selection are environment-dependent. Inspect the provider blocks and the identity mechanism next. Then inspect data-source arguments, provider alias, and expected result cardinality. Finally, inspect the managed resource's reference and planned action. The returned identifier should match the intended zone, and the planned record name and type should match the ticket.

Use `terraform plan` to preview the operation, and retain the plan according to the team's approval controls. If the read is deferred, decide whether the workflow allows approval with that uncertainty or whether a stable input would make the plan more informative. Avoid running exploratory applies against production to discover a data-source result. Use a read-only plan where available, and consult the platform owner if the query criteria are ambiguous.

Troubleshooting starts with context rather than syntax changes. A not-found response can mean a wrong alias, region, account, zone name, or permission. An ambiguous response can mean the query lacks a discriminating filter. A plan-time authorization error can identify a missing read action even though the later resource write permission is separate. Correct the specific context or access policy, then regenerate the plan. Do not broaden the lookup merely to suppress an error, and do not paste credential material into configuration or incident notes.

When the lookup is inside a child module, trace provider passing from caller to module. The child module should declare the provider requirement and document any alias it needs. The parent module call should map the child provider name to the intended root alias. Review this mapping with the module source and version. A syntactically valid mapping can still send the query to an unintended account if the root alias is configured incorrectly.

### Change ticket: the same query in the wrong account

Change CHG-5032 reads a shared image and creates application instances in a separate environment. The plan fails to find the image. A prior successful run exists, so the first hypothesis is that the image was deleted. The platform inventory still lists the image, and its identifier is unchanged. Review of the provider configuration shows the data source is using the default provider configuration associated with the deployment account, while the shared image is visible through the explicitly configured catalog account. The evidence supports a context mismatch, not deletion.

The team assigns the alternate provider configuration to the data source and leaves the resource provider mapping for the deployment account. It then verifies both contexts independently in the configuration and reviews the plan's selected image identifier before creating anything. A second possible explanation was timing: the image might be created in the same operation. That explanation does not fit this ticket because the image already exists and is managed by another team. If a data source must read a value created in the same configuration, Terraform may defer the read until apply when dependencies require it. That is a different situation from a persistent cross-account read failure.

Provider context is part of the query's meaning. A correct filter sent to the wrong account or region can return no object, or a different object with a familiar name. Make the intended context visible in review and map it deliberately. Use explicit `depends_on` only when a real dependency is hidden from the expression, not to disguise an incorrect provider selection. If the query remains empty, compare the effective provider context, filter values, and authoritative inventory record. Do not copy an identifier from another environment simply to make the plan continue.

:::predict CHG-5032 cannot find an inventoried image, and the data source uses the deployment account while the image belongs to the catalog account. Which configuration should change?
Map the data source to the catalog account's provider configuration and retain the deployment account mapping for resources. Then review the returned image identity. The inventory evidence and distinct account ownership explain the failure; adding a dependency or substituting a remembered identifier would not correct the query context.
:::

:::warning Common pitfalls
- Relying on the default provider in a multi-account root without checking its identity and region.
- Assuming an alias name enforces an account boundary. Verify the authentication context independently.
- Using a data source to rediscover an object created in the same graph. Reference the resource output where appropriate.
- Ignoring a deferred read marker in the plan. Find which argument is unknown and assess review impact.
- Adding a broad `depends_on` instead of referencing the value that creates the dependency.
- Treating remote-state access as access to one isolated output. Review backend permissions and the producer-consumer contract.
:::

:::exam-lens Exam focus
- Explain how provider aliases affect data-source queries.
- Identify when Terraform can read during planning and when it must defer.
- Recognize that provider configuration and credentials determine the query context.
- Choose an inferred reference dependency before adding an explicit dependency.
- Evaluate the security and review implications of sharing values through state.
:::

## Summary

- A data source queries through a provider configuration, including any selected alias.
- Alias labels describe intent but do not validate identity or authorization.
- Known arguments usually allow planning-time reads; unknown arguments can defer reads.
- Direct references communicate dependencies and expose data flow.
- Review provider context, result, downstream change, and state access as one operational decision.

```oca-lab
{
  "id": "terraform-advanced-014-provider-context-branch",
  "type": "branch",
  "title": "Resolve the shared image lookup",
  "prompt": "Use the inventory and provider context evidence at each decision.",
  "start": "context",
  "nodes": {
    "context": {
      "prompt": "CHG-5032 shows the image in the catalog account inventory, but the data source uses the deployment account. What should change?",
      "choices": [
        {
          "label": "Add depends_on to the data source and keep the default provider.",
          "verdict": "avoid",
          "outcome": "The query still targets the wrong account",
          "explain": "Ordering cannot correct provider context. The image already exists, so the evidence points to account selection rather than timing."
        },
        {
          "label": "Assign the catalog provider configuration to the image data source, keeping resource creation mapped to deployment.",
          "next": "plan",
          "verdict": "best",
          "outcome": "Read and create contexts are explicit",
          "explain": "The inventory confirms the image exists in a different account. The data source must query that account while resources remain in their intended context."
        }
      ]
    },
    "plan": {
      "prompt": "The query now returns an image ID. What evidence is needed before proceeding?",
      "choices": [
        {
          "label": "Check the returned image identity against the catalog inventory and review the plan's selected ID.",
          "verdict": "best",
          "outcome": "The query result is matched to the request",
          "explain": "A successful data query can still select the wrong object. Comparing identity and planned use verifies that the correction resolved the intended lookup."
        },
        {
          "label": "Accept any nonempty ID and create the instances.",
          "verdict": "avoid",
          "outcome": "A plausible but wrong image may be used",
          "explain": "Presence alone does not establish that the object is the approved catalog image. Verify its identity before dependent changes."
        }
      ]
    }
  },
  "trademark": "Terraform is a trademark of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```
