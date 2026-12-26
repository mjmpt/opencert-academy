---
id: gcpnet-l-024
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.1
lang: en
title: Interconnect availability and cross-cloud operations
summary: Evaluate Interconnect resilience from eligible topologies, failure domains, and recovery evidence.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/dedicated-overview
  title: Dedicated Interconnect overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Dedicated Interconnect provides direct physical connections between your on-premises network and Google's network
- url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
  title: Cloud Interconnect overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Traffic between your networks doesn't traverse the public internet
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
A payment platform has two Interconnect paths into Google Cloud, but both terminate through the same customer edge router. After a maintenance incident exposed this shared dependency, the network lead asks whether the topology meets its recovery target. You must map failure domains, check the applicable availability requirements, and define a safe failover test.
:::

## What you need to know

### Compare capacity and responsibility

Dedicated Interconnect offers a direct physical path from a customer network to Google. The customer needs colocation access and routing equipment that meets documented technical requirements. Partner Interconnect uses an approved service provider's existing connection to Google and requires a separate relationship with that provider. Cross-Cloud Interconnect targets a direct link between Google and another cloud provider. Partner Cross-Cloud Interconnect uses a provider for the cloud-to-cloud relationship. Select by endpoints, physical reach, capacity, and who operates each segment.

The Google resource model does not erase provider boundaries. Partner provisioning, support, maintenance, and incident ownership involve the provider. A customer should know whether the handoff is Layer 2, Layer 3, or both, and what information the provider expects. In a direct model, the customer coordinates facilities, optics, routing equipment, and circuit readiness.

### VLAN attachment and BGP lifecycle

A VLAN attachment connects a VPC to an Interconnect connection or partner service. It has a region and configuration that must match the intended design. Cloud Router establishes BGP sessions and exchanges routes. Plan the attachment, router, peer ASN, address ranges, route advertisements, and filters as one workflow. Track both the resource state and the session state. A provisioned attachment does not mean all necessary routes have been exchanged.

In Partner Interconnect, the attachment pairing key allows the provider to associate its provisioning request with the right Google resource. Handle it as sensitive operational data. Validate the provider request against the change ticket before accepting it. When provisioning is complete, inspect the attachment, BGP status, received routes, advertised routes, and effective route table. Confirm that the return route exists at the remote site.

### Availability target and failure domains

Availability requirements should be translated into a supported topology. Google publishes availability SLAs with configuration requirements; the applicable commitment depends on product and topology. Consult the current SLA rather than memorizing a generic percentage. A redundant design must place components across independent failure domains and preserve enough capacity when one path is unavailable. Two VLAN attachments sharing a single underlying circuit do not provide physical circuit diversity.

Include the full path in the availability review: local router, local power, carrier or provider, colocation facility, Google edge, Cloud Router, VPC, and remote router. A design may satisfy a Google-side topology and still have a single customer-side failure point. Record these dependencies and decide which are in the team's control. For critical services, rehearse failure and restoration under approved change control.

### Security and operational guardrails

Private connectivity does not replace network security. Apply route filters, firewall rules, IAM boundaries, and monitoring according to the workload requirement. Advertise only needed ranges and confirm that remote systems cannot reach unintended networks. Avoid using an attachment as a shortcut around segmentation. Protect pairing keys, credentials, and provider access. Keep an audit trail for configuration acceptance and route changes.

Before each change, compare the planned route set with the approved address plan. Use a bounded test prefix or test host where possible. Monitor packet loss, latency, throughput, BGP state, and application health. Define a stop condition and a person with authority to roll back. After the window, remove temporary routes and access grants and update the network diagram.



## How it works in practice

```text
For each single failure: identify the lost component, surviving route, remaining capacity,
and the application transaction that proves recovery.
```



### Availability review as a dependency graph

Draw the path as components and failure domains rather than a count of resources. A pair of links that terminate on one router share that router's failure mode. Two provider circuits can share a conduit. A resilient design asks what continues to work after each single failure and whether the remaining capacity is adequate. Include maintenance and human operations as potential failure causes.

Before selecting a topology, read the current SLA's eligibility and configuration conditions. Record the exact product, locations, connection arrangement, and required components. An SLA is a service commitment for a defined configuration; it is not a prediction that every end-to-end application will be available at the same percentage. The customer network, application, and third-party components have their own failure modes.

A controlled failover exercise should verify detection, route withdrawal or preference behavior, application retry behavior, and restoration. Schedule it with both provider and customer operators. Use a test prefix or isolated workload if a production-wide withdrawal would be unsafe. Record the observed convergence and any manual action. If recovery requires an undocumented operator step, automate or document it before treating the topology as operationally resilient.

### Address and route hygiene

Private connectivity makes route planning more important because it creates paths between address domains. Compare VPC, data center, and other-cloud ranges for overlap before provisioning. Identify which side owns each prefix and which prefixes should be advertised. Use explicit route filters and review both accepted and rejected routes. A broad advertisement can unintentionally expose management or backup networks.

Keep route policy changes separate from physical provisioning where possible. First prove the link and BGP session with a limited route set. Then add approved workload ranges and verify both directions. If a route is missing, do not widen every filter as a quick fix. Compare the intended prefix, peer policy, and effective route selection. Remove temporary test routes after validation and confirm that the service still works through the approved production route.


### Documenting an SLA decision

A design record should cite the current SLA page and list the exact topology assumptions it satisfies. Include the number and placement of connections, attachments, and required router configuration as specified by Google. State which portions remain outside the commitment, such as a customer router or third-party provider segment. This keeps procurement and operations aligned about what the availability figure covers.

Review the topology after any change to locations, circuit ownership, attachment count, or routing design. A small change can invalidate a prior availability assumption. Reassess the failover test when the remote network changes its route policy. Store the test date and results alongside the network diagram, and assign an owner for repeating the test after major maintenance.

### Recovery evidence

A recovery test should include an observed route change and a successful application transaction on the surviving path. Preserve timestamps and monitoring graphs for the test window. If traffic returns only after a manual router action, document that dependency and decide whether automation is required. Repeat the test after major topology changes.

Include the customer router and provider handoff in the recovery diagram. Test restoration after failover so the normal route preference is also verified.

## Comparison

| Resilience evidence | What it establishes | What it does not establish |
|---|---|---|
| Independent circuits and edge locations | Diversity across documented Google-side failure domains | Customer router or provider diversity |
| BGP withdrawal and recovery test | Route convergence on surviving paths | Application recovery without an application check |
| Current SLA eligibility review | Topology meets published service conditions | End-to-end service availability |

```oca-lab
{
  "id": "gcpnet-024-interconnect-failure-domains",
  "type": "branch",
  "title": "Review Interconnect path independence",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "Two VLAN attachments use separate edge availability domains but share one customer router and power feed. What should the change review do first?",
      "choices": [
        {
          "label": "Approve the design because two attachments always establish end-to-end independence.",
          "verdict": "avoid",
          "outcome": "Review Interconnect path independence: start decision 2 misses the evidence requirement",
          "explain": "This overlooks the explicitly shared router and power dependency."
        },
        {
          "label": "Map the end-to-end dependencies and record the router and power feed as common failure domains before accepting the availability claim.",
          "verdict": "best",
          "outcome": "Review Interconnect path independence: start decision 1 meets the evidence requirement",
          "explain": "Attachment separation alone does not remove shared customer-side dependencies.",
          "next": "validate"
        }
      ]
    },
    "validate": {
      "prompt": "The service owner confirms the shared router is an accepted temporary limitation and requests a documented recovery plan. What evidence should close the review?",
      "choices": [
        {
          "label": "Mark the service fully redundant because the attachments occupy distinct edge domains.",
          "verdict": "avoid",
          "outcome": "Review Interconnect path independence: validate decision 2 misses the evidence requirement",
          "explain": "That claim contradicts the documented shared customer-side failure domain."
        },
        {
          "label": "Record the dependency, owner, recovery steps, and validation criteria, then label the remaining availability gap for remediation.",
          "verdict": "best",
          "outcome": "Review Interconnect path independence: validate decision 1 meets the evidence requirement",
          "explain": "The exception is explicit and has an owner and verifiable recovery criteria."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Equating two attachments with two physical paths. Map the actual shared failure domains.
- Quoting an SLA without checking its eligible topology. Read the current requirements.
- Validating only the forward route. Check the return path and application transaction.
- Advertising broad prefixes during a test. Use an approved limited route set.
:::

:::predict Two VLAN attachments use separate edge availability domains, yet both depend on one customer router and one power feed. Does the attachment count establish the intended high availability?
No. The shared router and power feed remain common failure domains. Map the full path from customer equipment through provider edge, attachment, Cloud Router, and workload before accepting the design. Separate attachments improve availability only when their dependencies are sufficiently independent for the target. Record the single-router dependency and resolve it with the customer network owner, or document the accepted service limitation.
:::

:::exam-lens Exam focus
- Relate availability targets to supported topology requirements.
- Distinguish Google service commitments from end-to-end availability.
- Test route exchange, failure, and restoration under change control.
:::

## Summary

- Availability depends on independent paths and adequate degraded capacity.
- The current SLA applies only to specified configurations.
- Cross-cloud changes require coordination on both provider sides.
- Test the surviving route and application before accepting resiliency.
