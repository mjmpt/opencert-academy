---
id: gcpnet-l-023
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.1
lang: en
title: Selecting Cloud Interconnect and VLAN attachments
summary: Select an Interconnect model and bring its attachment and BGP route exchange into service.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
  title: Cloud Interconnect overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Dedicated Interconnect provides connectivity between your on-premises and VPC networks through a direct physical connection
- url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/partner-overview
  title: Partner Interconnect overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Partner Interconnect provides connectivity between your on-premises network and your Virtual Private Cloud (VPC)
    network through a supported service provider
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
A manufacturing company plans to move production data from its data center to Google Cloud. The existing carrier path cannot meet the required capacity, and the operations team needs a clear owner for each provisioning step. You must select an Interconnect model, provision the connection and VLAN attachment, establish route exchange, and document what happens if a component fails.
:::

## What you need to know

### Choose the connection by endpoints and physical reach

Cloud Interconnect provides connectivity between Google Cloud VPC networks and other networks. Dedicated Interconnect uses a direct physical connection between the customer network and Google's network. It fits an organization that can reach a supported colocation facility and can supply the required equipment and network operations. Partner Interconnect uses a supported service provider's existing connection to Google. It can suit a data center that cannot reach a colocation facility or does not need an entire 10-Gbps connection. The customer separately obtains the provider's service, so provider terms and support responsibilities must be understood.

Cross-Cloud Interconnect connects a network in another cloud to VPC networks through a direct physical connection between Google and the other cloud provider. Partner Cross-Cloud Interconnect uses a supported service provider for that cloud-to-cloud path. Identify both endpoints before choosing: a data center to Google Cloud and another cloud to Google Cloud are different requirements. Do not treat every Interconnect product as an interchangeable circuit.

### Understand the attachment and routing layers

A VLAN attachment connects a VPC network to an Interconnect connection or provider service. It is associated with a region and configured with parameters that must fit the selected connection and routing design. Cloud Router uses BGP to exchange routes with the customer or provider router. These are separate stages: a connection can exist while an attachment is not ready, and an attachment can be provisioned while BGP is down or exchanging an incomplete route set.

For Partner Interconnect, a pairing key associates the Google Cloud VLAN attachment with the provider's provisioning request. Treat it as sensitive operational information and pass it only through the approved provider workflow. Confirm the provider, attachment, location, and requested service against the change record before sharing or accepting provisioning details.

Plan the route exchange before the circuit is activated. List local and remote prefixes, identify who advertises each one, and review filters and route priorities at both ends. Check for overlapping address ranges. A BGP session that is established does not prove that the correct application prefixes are present or that return traffic has a valid path.

### Design for availability and ownership

Translate the business availability target into a topology with independent failure domains and enough capacity after a failure. Count the components from the customer router through the provider or facility to the Google edge, Cloud Router, VPC, and remote network. Two attachments that depend on the same physical circuit do not provide circuit diversity. Redundant links can still share a customer router, power supply, carrier conduit, or provider handoff.

Google publishes service level agreements with configuration requirements. Check the current SLA for the exact Interconnect product and topology being planned. A service commitment applies to its defined configuration. It does not by itself promise end-to-end application availability across customer equipment, third-party providers, and workloads. Keep these responsibility boundaries in the design record and assign incident contacts for each segment.

Private connectivity does not replace security controls. Advertise only approved prefixes, retain firewall segmentation, restrict who can change attachments and routers, and monitor BGP state and traffic. Define a rollback action before cutover. A safe hold point leaves the existing production path in place until the new attachment, routes, and application transaction have all been verified.

### Monitor service state and route behavior

Use resource state and Cloud Router status to check different layers of readiness. Inspect the Interconnect resource or provider status, the VLAN attachment state, BGP session state, and learned and advertised routes. Then inspect the effective route table and test a workload connection in both directions. Keep evidence with the change record: timestamps, route snapshots, monitoring data, and the result of the application check.

Do not infer throughput or resilience from a successful control-plane state alone. Test the agreed workload and observe latency, loss, and capacity under the intended load. If a redundant path is part of the design, run an approved failover exercise and confirm that traffic uses the surviving path, that remaining capacity is adequate, and that restoration returns the preferred route.

## How it works in practice

The team first records source and destination prefixes, expected traffic, required capacity, locations, and the availability target. It determines that the data center cannot reach a suitable colocation facility and selects Partner Interconnect after confirming that a supported provider serves the site. The provider's Layer 2 or Layer 3 handoff, lead time, support process, and provisioning responsibilities are captured in the change plan.

The cloud engineer creates the Cloud Router and VLAN attachment in the intended region and project. The provider receives the pairing key through its approved channel and completes its side of provisioning. Before cutover, operators check the attachment and BGP status, verify the expected prefixes in each direction, and compare effective routes with the approved address plan. A narrow test prefix is used if the production route set is not yet approved.

A sample verification sequence is:

```sh
gcloud compute interconnects describe INTERCONNECT_NAME --format="yaml(state,location,googleReferenceId)"
gcloud compute routers get-status ROUTER_NAME --region=REGION
```

The team then runs a permitted application transaction from a test workload and confirms the return path. It records packet loss, latency, throughput, and route state. Production traffic moves only after the network and application owners accept the evidence. For failure testing, operators withdraw or disable one path only under the approved plan, verify traffic on the surviving path, then restore service and confirm normal route preference.

## Comparison

| Model | Connection path | Customer planning focus |
|---|---|---|
| Dedicated Interconnect | Direct physical connection at a colocation facility | Facility access, equipment, physical diversity, and routing |
| Partner Interconnect | Supported provider connects the customer network to Google | Provider service, handoff type, pairing workflow, and support boundary |
| Cross-Cloud Interconnect | Direct physical connection between Google and another cloud provider | Cloud endpoint readiness and route exchange on both sides |
| Partner Cross-Cloud Interconnect | Supported provider connects the cloud networks | Provider availability and ownership of each cloud-side handoff |

:::warning Common pitfalls
- Choosing Dedicated without confirming colocation access and equipment readiness. Validate physical prerequisites first.
- Treating provider provisioning as proof that the Google attachment and BGP session are ready. Check each state separately.
- Sharing a pairing key through an unapproved channel. Use the provider's controlled workflow.
- Assuming an established BGP session means the correct routes are exchanged. Compare learned and advertised prefixes with the approved plan.
- Counting attachments instead of independent physical failure domains. Trace shared routers, facilities, carriers, and power.
- Quoting an availability commitment without checking its current configuration requirements. Record the applicable SLA and topology assumptions.
:::

:::predict A site needs a private connection to Google Cloud, and the design review shows the customer router is in a colocation facility that can reach a supported Google point of presence. Which Interconnect model should be evaluated first?
Evaluate Dedicated Interconnect first because the customer equipment can reach a supported point of presence directly. Confirm physical reach, capacity, redundancy, lead time, and operational ownership before choosing it. If that physical condition or delivery model does not fit, evaluate Partner Interconnect through a supported service provider. The endpoint evidence distinguishes the models more reliably than a generic preference for one service.
:::

:::exam-lens Exam focus
- Select Dedicated, Partner, Cross-Cloud, or Partner Cross-Cloud based on endpoints and physical reach.
- Explain how VLAN attachments connect VPC networks to Interconnect and how Cloud Router exchanges routes.
- Separate resource provisioning, attachment readiness, BGP state, and usable route exchange.
- Assess resilience through independent failure domains and test the surviving path.
:::

## Summary

- Choose the Interconnect model from the endpoints, location, capacity, and operational responsibilities.
- VLAN attachments and Cloud Router BGP have distinct roles and readiness states.
- Validate both directions of route exchange and application reachability before cutover.
- Availability depends on independent paths, sufficient degraded capacity, and tested recovery.
- A Google Cloud SLA covers its stated configuration, not every customer or provider component.
