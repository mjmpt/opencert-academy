---
id: nca-l-3.2b
exam: nutanix-nca
exam_version: "NCA 7.5"
objective_ids: [nca-3.2]
lang: en
title: "Coordinate hardware work across platform and facility teams"
summary: "Turn a hardware service ticket into a controlled host transition, physical work plan, and verified return to service."
scenario: "A datacenter team plans to replace a failed storage controller and one network cable during the same window. The administrator must decide whether to combine the work, protect workloads, and verify every dependency before returning the host."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["VMs can be moved between hosts in a cluster", "If a physical host fails, its VMs are automatically restarted"]
  - url: https://www.nutanix.com/products/life-cycle-manager
    title: "Nutanix Life Cycle Manager"
    checked: 2026-12-18
    expect: ["automates pre-upgrade health checks", "preserve availability during the upgrade process"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A datacenter team plans to replace a failed storage controller and a network cable during one maintenance window. The host still runs workloads, and the cluster has an unresolved warning. The technician says both tasks are short. You must decide whether the work can be combined, prepare workload movement, coordinate physical access, and define the evidence required before the host returns to service.
:::

## What you need to know

### A short repair can combine multiple risks

Each hardware task can affect a different dependency. Storage service, network paths, power, and host availability are not interchangeable. Combining a storage repair with network work may reduce access windows, but it can also make a failure harder to isolate. If either task fails, the operator needs to know which change caused the symptom and which rollback or escalation process applies.

Review the change scope with the datacenter and network owners. Confirm the exact node, component, part identifier, cable endpoints, switch port, and work order. Identify whether the parts are redundant and whether the planned action removes one path or several. Do not rely on the phrase “replace cable” without recording which path it serves.

### Protect the cluster before the physical change

AHV supports VM movement between hosts and can restart VMs on healthy hosts after a physical host failure. These capabilities help with planned and unplanned events, but they do not prove that the remaining hosts have enough capacity or that every VM can move. Check the current cluster state, alerts, available resources, workload placement, and migration limitations before starting.

An unresolved warning may reduce resilience or indicate a condition that becomes more serious during maintenance. Read the finding and determine its relationship to the affected node, storage, or network. If the warning is critical or its effect is unknown, defer the physical work or get an explicit risk decision. Do not make a degraded cluster carry an additional unassessed failure without approval.

### Prepare a physical and platform work sequence

The platform transition and physical service need to be coordinated. Confirm the host has entered the supported maintenance state before the technician disconnects components. Identify which interfaces and paths will be affected. Label cables at both ends and compare them with the current design. Confirm switch configuration, storage connections, and power feeds that should remain untouched.

Have the technician report each physical action as completed before moving to the next. If the storage controller replacement requires a vendor procedure or support case, follow that procedure exactly. Do not mix in firmware updates, cabling changes, or configuration cleanup unless they are approved and included in the plan. One controlled change at a time makes it easier to isolate a fault.

### Return to service only after checks pass

After physical work, verify the component identity, connections, link or path status, and any controller health indicator required by the vendor procedure. Then follow the supported process to return the host to normal service. Review Prism tasks, host state, cluster health, storage status, and network connectivity. A host that appears online can still have an unavailable data path or a misconnected cable.

Restore workload scheduling deliberately. First confirm that the host is ready and the cluster has no new critical finding. Then check representative VMs on the host and their actual service paths. Keep a list of workloads that were moved, powered off, or blocked. Application owners should verify service behavior before the maintenance ticket is closed.

| Work stage | Platform owner check | Facility or network owner check |
|---|---|---|
| Before work | Health, capacity, workload placement, maintenance state | Part identifiers, access, cable labels, work order |
| Storage repair | Storage task and cluster status | Correct controller, approved replacement procedure, path state |
| Network work | Host interface and VM connectivity | Cable endpoints, switch port, port profile, link state |
| Return | Host scheduling, alerts, representative workloads | Panels, cables, controller indicators, work completion |
| Handoff | Application validation and exception list | Final work order and replaced part record |

## How it works in practice

For the combined repair, the change owner should decide whether both tasks belong in the same window.

1. Review the unresolved warning and map it to the target node, storage path, and network path.
2. Confirm whether the cluster has enough capacity and resilience for the host to leave service.
3. Ask the hardware vendor or support owner whether the storage controller work has prerequisites or a required sequence.
4. Decide whether the cable replacement can be separated. If combined, document each action and its verification step distinctly.
5. Record current host interfaces, cable labels, switch ports, storage paths, alerts, VM placement, and task state.
6. Enter the supported host maintenance workflow and wait for confirmation before physical work begins.
7. Have the technician replace the approved component and cable, one action at a time, and record each result.
8. Verify all paths, return the host through the supported process, and check cluster and workload state.
9. Ask service owners to validate their application paths and close only after exceptions have named owners.

If the storage path does not return after the controller replacement, do not proceed with the cable change. Preserve the current state and investigate the storage path first. Changing a second dependency before the first is healthy can make troubleshooting ambiguous. If the host cannot safely return to service, keep workloads on their current healthy hosts and contact the designated support owner.

If the cable link is up but the VM network is not working, verify the switch port profile and the network mapping expected for that interface. Compare against the pre-change record. Avoid altering multiple bonds to force connectivity. If the cable is connected to a different port, correct the physical mapping under the approved change and retest before changing virtual configuration.

At handoff, reconcile platform tasks and the facility work order. Note replaced parts, any interface changes, host return time, alerts, workload exceptions, and application owner results. This record helps the next operator understand what changed if the same path fails later.

If physical work must stop unexpectedly, record the exact stopping point and whether any cable or component was left disconnected. Keep the host in the supported state required by the vendor procedure. Do not return it to scheduling just to clear a maintenance indicator. Contact the change owner and support contact, then decide whether workloads remain on other hosts or whether an approved recovery action is needed. A precise partial-work record prevents the next technician from assuming the chassis is untouched.

:::predict A repair is complete, but the cluster still reports a health finding and the replaced component is not confirmed in inventory. Can the node return to service?
Not yet. Verify the physical component and current platform state, then resolve or assess the health finding. Return the node only after the required checks pass.
:::

```oca-lab
{
  "id": "nca-l-3.2b-branch",
  "type": "branch",
  "title": "Decide whether a repaired node can return",
  "start": "readiness",
  "nodes": {
    "readiness": {
      "prompt": "A host repair is complete. Prism shows an active task, a health finding remains, and the replacement part is not confirmed in the record. What should the operator do?",
      "choices": [
        {
          "label": "Keep the host out of service, verify the part and task state, and assess the finding against the repair plan.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "The evidence does not yet establish a known, healthy post-repair state. Verify physical and platform state before service return.",
          "next": "return"
        },
        {
          "label": "Return the host to service because the physical repair is finished.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "Physical completion alone does not confirm component identity, cluster health, or safe workload placement."
        }
      ]
    },
    "return": {
      "prompt": "The component is verified, the task is complete, and relevant health checks pass. What closes the work safely?",
      "choices": [
        {
          "label": "Close the ticket using the vendor part number as the only evidence.",
          "verdict": "avoid",
          "outcome": "Pause and correct the decision.",
          "explain": "A part record does not show cluster health, inventory state, or workload behavior."
        },
        {
          "label": "Compare inventory and cluster state with the plan, then validate workload behavior before closure.",
          "verdict": "best",
          "outcome": "Proceed to evidence review.",
          "explain": "Post-change verification confirms the repair and service outcome against expected state."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Combining repairs without isolating their effects.** Sequence actions and checks separately.
- **Proceeding while an unresolved finding may reduce resilience.** Assess it or defer the window.
- **Disconnecting components before host maintenance is confirmed.** Wait for the supported transition.
- **Changing multiple links to recover one path.** Compare physical mapping and approved network design first.
- **Returning the host based only on an online status.** Validate paths, workloads, alerts, and service owner results.
:::

:::exam-lens Exam focus
- Assess cluster capacity and current resilience before physical service.
- Coordinate maintenance state with component replacement and external teams.
- Verify storage, network, host, and workload state separately after repair.
- Preserve task and work order evidence for the maintenance record.
:::

## Summary

- Hardware repairs can affect several distinct cluster dependencies.
- Separate actions make faults easier to isolate and recover.
- Resolve or explicitly assess warnings before removing a host from service.
- Check physical paths and platform state before restoring workload scheduling.
- Close the change only after application owners validate affected services.
