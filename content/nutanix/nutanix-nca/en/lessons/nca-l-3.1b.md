---
id: nca-l-3.1b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.1]
lang: en
title: "Choose a cluster design from workload and failure needs"
summary: "Compare site role, capacity, resilience, and placement before selecting a valid cluster option."
scenario: "A company wants to add a small cluster at a remote office and expand a production cluster at the same time. The administrator must distinguish their workload needs and verify the failure design before approving hardware."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nci
    title: "Nutanix Cloud Infrastructure (NCI)"
    checked: 2026-12-18
    expect: ["NCI editions are determined at the cluster level", "compute, storage, and networking resources"]
  - url: https://www.nutanix.com/library/datasheets/nci-edge
    title: "Nutanix Cloud Infrastructure (NCI) Edge"
    checked: 2026-12-18
    expect: ["Tunable Redundancy Factor with choice of RF2 or RF3", "Built-in data replication and recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A company plans a compact Nutanix cluster for a remote office and a capacity expansion for its production environment. The remote office runs local business applications during a WAN disruption. Production hosts larger services with defined recovery needs. The project list names hardware models but does not state workload growth, acceptable failure exposure, or which site owns recovery. You need to translate those requirements into cluster design checks.
:::

## What you need to know

### Cluster options start with workload profile

NCI combines compute, storage, and networking resources. A valid cluster option must fit the workload, site role, growth, operations, and resilience requirements. Do not select a configuration because it is the smallest available or matches a neighboring site. First identify what the cluster will run, how much demand is expected, and how the service behaves during failure or maintenance.

Separate the site's purpose from its physical size. A remote cluster may prioritize local operation and simpler administration, while production may prioritize service continuity, headroom, and recovery coordination. Those are design requirements, not automatic guarantees of a particular topology. Document them so the architecture can be checked against current supported configurations and product entitlements.

### Capacity must include operational headroom

Estimate compute, memory, storage, and network needs from current workload data and planned growth. Include the resources required while a host or component is unavailable for maintenance. A design that meets today's average demand can still fail during a peak, maintenance action, or additional workload placement.

Use the workload's actual shape. A database may need sustained storage performance and memory, while a branch service may need a small but reliable local footprint. Avoid using total cluster capacity without considering placement. Confirm which workloads can share a host and which must remain isolated by business or availability requirements.

### Redundancy and failure domains affect usable design

Nutanix documents tunable redundancy options and built-in data replication and recovery. These capabilities help protect data, but the chosen design needs to match the failures it must tolerate. A redundancy setting may address component or node failure while leaving a site outage, upstream network failure, or application defect to a separate recovery process.

Check whether the design uses physical locations such as racks or blocks as failure domains. Confirm that the infrastructure actually matches that model and that nodes will be placed correctly. A configuration that depends on distinct locations cannot deliver the intended separation if every component is in the same failure area. Review the current vendor guidance for the target release and hardware before choosing a supported topology.

### Hardware compatibility is part of the cluster option

The proposed node family is not enough to validate an expansion. Record the server model and relevant component versions. Check CPU generation, storage and network components, firmware, hypervisor, and software versions against the current supported configuration. Do this before purchase or installation. A cluster can have enough capacity in theory but still be an unsupported combination.

Confirm cluster-level product scope and license requirements as part of the option review. A management dashboard across several clusters does not make their hardware, licenses, or redundancy settings identical. Keep an inventory for each target cluster and identify its owner and site. This makes the change plan specific and helps avoid applying one site's design assumptions to another.

| Design dimension | Remote office cluster | Production cluster |
|---|---|---|
| Workload profile | Local services and branch applications | Business critical or shared services |
| Failure question | Which services must continue during WAN interruption? | Which local failures and maintenance actions must be tolerated? |
| Capacity evidence | Local peak use, growth, and support model | Peak demand, maintenance headroom, and placement constraints |
| Resilience evidence | Data protection and recovery path to another site | Redundancy, fault domains, recovery objectives, and dependencies |
| Compatibility check | Supported node and software combination | Supported expansion combination and license scope |

## How it works in practice

For the two-site project, create a separate design worksheet for each cluster.

1. List services, owners, expected growth, peak profile, and recovery requirement for each site.
2. Record current node models, components, software, cluster health, redundancy, and capacity.
3. Estimate post-change compute, memory, storage, and network demand, including maintenance headroom.
4. Identify which failure domains the design relies on and verify the physical rack or block placement.
5. Check the proposed node and component combination against the current vendor compatibility guidance.
6. Confirm cluster-level edition and entitlement, then compare the design with the service requirement.
7. Approve only after the plan identifies expected states, stop conditions, and post-change validation.

For the remote office, the WAN is not the only failure to consider. Ask what local applications must continue if the central site is unreachable and what data can be recovered later. Confirm that local capacity and protection design fit that service expectation. Do not assume that replication automatically solves application recovery. The team needs a tested process for restarting or reconnecting services.

For production, compare headroom before and after the planned expansion. If the new node adds CPU but leaves storage capacity below the expected protected requirement, the design does not satisfy the workload. If storage grows but a maintenance event cannot be completed without exhausting memory headroom, the design is also incomplete. Record the capacity dimension that limits the change rather than reporting one blended free-space number.

If the proposed node uses a different adapter or firmware revision, check the exact combination before ordering. Ask the platform owner to confirm whether the node joins the intended fault domain. Stop if the supported matrix or physical placement is uncertain. Resolving these questions early is safer than discovering an unsupported configuration during a maintenance window.

After the expansion, compare actual membership, health, capacity, redundancy, and placement with the worksheet. Ask workload owners to validate their services. If the cluster state differs from the planned state, pause workload placement and resolve the discrepancy. A change record with expected and actual state makes later troubleshooting and capacity planning more reliable.

Keep the worksheet version with the change ticket. If a hardware model or software release changes during procurement, update the compatibility review rather than relying on the old approval. Record who reviewed the revision and whether it changes the expected capacity or fault-domain placement. The final installed inventory should match the approved design. A substitution that appears equivalent to procurement may use a different component or firmware combination that changes supportability.

:::predict The remote office must keep a local service available during WAN loss, but its proposal only lists node count and replication. What evidence is still needed?
Confirm local workload demand and failure tolerance, plus the service recovery path during WAN loss. Replication alone does not establish that the local service can continue.
:::

```oca-lab
{
  "id": "nca-l-3.1b-branch",
  "type": "branch",
  "title": "Review the two cluster proposals",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "The remote site must run local services during WAN loss. The production expansion adds CPU, but the protected storage projection is below service demand. Which review should come first?",
      "choices": [
        {
          "label": "Create separate site worksheets for local continuity and production headroom, then verify protection and compatibility.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "The sites have distinct workload and failure requirements. Separate evidence tests both designs before hardware approval.",
          "next": "validation"
        },
        {
          "label": "Approve both from node count and the combined cluster capacity total.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "Aggregate capacity and node count do not establish local continuity or protected capacity for either service."
        }
      ]
    },
    "validation": {
      "prompt": "The production node model is supported, but its planned rack differs from the fault domain in the worksheet. What is the next action?",
      "choices": [
        {
          "label": "Proceed because the node model passed compatibility review.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "Model compatibility does not confirm that placement meets the resilience design."
        },
        {
          "label": "Correct the placement plan or reassess the fault-domain design, then validate the supported configuration.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "The physical placement must match the failure-domain assumptions before approval."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Copying a production design to a remote site without a workload review.** Confirm local and recovery requirements.
- **Using average demand as the only capacity measure.** Include peaks, growth, and maintenance headroom.
- **Treating a redundancy option as complete disaster recovery.** Review site and application recovery separately.
- **Checking only the server family before an expansion.** Validate components, firmware, software, and placement.
- **Using one aggregate capacity number.** Review compute, memory, storage, and network separately.
:::

:::exam-lens Exam focus
- Compare cluster options against workload, site, and failure requirements.
- Explain how redundancy and fault domains affect design and usable capacity.
- Check component compatibility and cluster-level license scope.
- Identify expected state and validation evidence for an expansion.
:::

## Summary

- A cluster option must fit workload, site role, growth, and recovery needs.
- Include maintenance headroom in compute, memory, and storage planning.
- Redundancy handles selected failure conditions and does not replace site recovery.
- Validate exact hardware and software combinations before expansion.
- Compare actual post-change state with the design worksheet before placing workloads.
