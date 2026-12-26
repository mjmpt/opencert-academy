---
id: jsec-l-026
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ha-1
lang: en
title: Read HA roles and failover behavior in an SRX cluster
summary: Interpret chassis cluster roles, redundancy groups, and monitoring evidence before a failover.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-overview.html
  title: Chassis Cluster Overview
  checked: 2026-12-13
  expect:
  - A chassis cluster provides high availability (HA)
  - two physical firewall nodes are interconnected
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-redundancy-groups.html
  title: Chassis Cluster Redundancy Groups
  checked: 2026-12-13
  expect:
  - Redundancy groups operate as independent failover units
  - By default, preemption is disabled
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
A regional credit union plans maintenance on one SRX node after repeated alarms from a monitored uplink. The change review asks whether all traffic will move together, whether a healthy peer can take over, and whether the preferred node will reclaim traffic automatically afterward. The network engineer must explain the cluster’s high availability model and verify its current roles before the maintenance window.
:::

## What you need to know

### A cluster presents coordinated firewall nodes

An SRX chassis cluster links two physical firewall nodes so they operate as one logical system for high availability. Junos synchronizes configuration files and dynamic runtime session state between the firewalls. Session state matters because a new primary node needs context for existing flows. Synchronization improves continuity, but it does not guarantee that every failure is invisible to users. The exact result depends on the failed component, configured monitoring, platform behavior, and whether the peer has usable resources and links.

Do not describe the cluster as two independent firewalls that happen to share an address. The cluster has node roles and a control plane relationship. Chassis clustering also has physical links between nodes for control and fabric functions. The control link supports cluster coordination. The fabric carries traffic and synchronization between nodes as needed. A failure in a cluster link can change node eligibility and traffic handling, so link state belongs in a pre-change check.

### Redundancy groups define units of activity

A redundancy group (RG) is a logical set of related objects managed across both nodes. At a given time, each group is primary on one node and backup on the other. Objects associated with that group are active on its primary node. If the group fails over, its objects move together. RG0 controls Routing Engine primacy. RG1 through RG128 are data-plane groups for redundant Ethernet interfaces, subject to platform limits.

Groups can be primary on different nodes at the same time. This permits traffic distribution across a cluster when the design uses multiple groups. It also means the phrase “node 0 is primary” may be incomplete. A node can be primary for RG0 while RG1 is primary on node 1. Always name the group when describing a role. The traffic path follows the group associated with the relevant redundant Ethernet interface.

### Priority and preemption shape role selection

Each node receives a priority within a group. When the relevant role selection rules compare priorities, the higher priority normally determines which node is primary. If priorities are equal, the lower node ID takes precedence in a two-node cluster. Startup timing also affects initial selection when one node comes online sufficiently earlier. Do not rely on an assumed preferred node without checking the actual state and configuration.

Preemption changes failback behavior for RG1 through RG128. By default, preemption is disabled. A recovered node with higher configured priority does not automatically take primary solely because it returned, unless preemption is enabled or an operator initiates an appropriate action. This default can prevent unnecessary repeat transitions after a recovery. Enabling preemption may restore a preferred traffic distribution, but it can also cause a later role transition. RG0 does not support preemption; changing its primary requires a manual failover.

### Monitoring turns health signals into failover decisions

A redundancy group can monitor interfaces and other health signals. Interface monitoring assigns a weight to each monitored interface. A group has a threshold tolerance value, initially 255. When a monitored interface fails, its weight is subtracted. When the threshold reaches zero, the group can fail over to its peer. This model allows the design to express how much monitored failure the group tolerates before moving its objects.

The monitoring configuration must reflect the service’s real dependencies. If only one upstream path matters, monitoring an unrelated port may cause a needless transition. If a critical uplink is omitted, the group may remain primary while unable to forward useful traffic. Monitoring must also be considered with RG assignment and platform support. For example, Juniper cautions against configuring data-plane features such as interface and IP monitoring on RG0 for SRX firewalls. RG0 failover affects the Routing Engine and has broader process consequences than an RGx traffic failover.

| Feature | Role in HA | Operational implication |
|---|---|---|
| RG0 | Selects the active Routing Engine | Manual movement can restart control-plane processes and affect routing state |
| RG1 through RG128 | Groups data-plane objects and redundant Ethernet interfaces | Groups can move independently and may be split across nodes |
| Node priority | Influences primary selection | Verify per group, not just per node |
| Preemption | Allows a higher-priority node to reclaim primary for RGx | Disabled by default; recovery may not mean automatic failback |
| Interface monitoring | Tracks selected interface state and weights | A threshold reaching zero can trigger group failover |

## How it works in practice

Before the credit union maintenance, capture current cluster status and interface state. Check both the group of the affected uplink and RG0. Confirm that the peer is eligible, its monitored paths are healthy, and the control and fabric links are up. The key status command is read-only:

```text
show chassis cluster status
show chassis cluster status redundancy-group 1
show chassis cluster interfaces
show chassis cluster information
```

The first command reports the cluster’s redundancy groups and node states. The filtered form narrows the output to the relevant data group. Interface and information views help confirm monitoring and link conditions. Save the output with a timestamp and compare it with the approved topology. If a status line shows monitor failures or an unexpected priority, stop and resolve that discrepancy before initiating maintenance.

For example, the service uplink belongs to an RG1 redundant Ethernet interface. The change plan predicts that disabling the monitored child interface will reduce the configured threshold to zero, causing RG1 objects to become active on the peer. The engineer should verify that the expected interface is actually monitored by RG1, the peer has a nonzero usable priority, and the peer’s corresponding child interface is operational. A group transition is only useful if the receiving node has the connectivity needed to forward traffic.

Groups need not move in unison. RG1 can be primary on node 0 while RG2 is primary on node 1. A flow crossing group boundaries may use the fabric, so account for these paths and their capacity.

After a planned event, run the same status commands and compare failover count, primary node, monitor failures, and interface status with the baseline. If the group did not move as expected, investigate whether the monitored object failed, whether its weight was sufficient to reach the threshold, and whether the peer was eligible. Avoid forcing an RG0 transition just to test a data-plane path. An RG0 movement transfers Routing Engine activity and can terminate processes on the former primary.

The post-change record should state whether preemption is enabled for the affected RG. If disabled, the recovered node may remain secondary after the active group has moved away. That can be the intended stable behavior. If the design requires restoration to the preferred node, document the planned failback method and its impact. Do not change preemption during an incident without reviewing how a priority recovery could trigger an additional transition.

A maintenance test needs rollback criteria. Confirm service health, normal monitoring, and expected routing after the event. An ineligible peer or failed cluster link means redundancy is not ready, even if a command completes successfully.

:::warning Common pitfalls
- **Calling one node “the primary” without naming the group.** State RG0 and the data group separately.
- **Assuming the whole cluster fails over as one unit.** RG1 through RG128 can operate independently.
- **Expecting automatic failback after recovery.** Preemption is disabled by default for RGx.
- **Treating a group’s priority as cluster-wide.** Priorities and roles are evaluated for each group.
- **Using RG0 as a casual traffic test.** Its transition affects Routing Engine activity.
- **Ignoring monitored interface weights.** A failed link causes transition only when the configured threshold behavior calls for it.
:::

:::predict During a scheduled test, RG1 moved to node1 after a monitored uplink alarm, while RG0 stayed on node0; users saw a brief interruption and the failover counter increased by one. Which role and health evidence should guide the review?
Review RG1 ownership, its configured monitor and weight, the exact uplink state, and the event timeline on both nodes. RG0 staying on node0 is not by itself evidence that the data plane transition failed because redundancy groups can have different owners. The counter confirms a transition but not whether the interruption came from the SRX, upstream convergence, or the application. Compare a controlled path test and return-path evidence before changing priorities or disabling a monitor.
:::

:::exam-lens Exam focus
- Explain how two SRX nodes coordinate configuration and runtime session state.
- Distinguish RG0 control-plane responsibility from RG1 through RG128 data-plane groups.
- Predict how priority, node ID, startup timing, and preemption affect primary selection.
- Relate interface monitoring weights and threshold to group failover.
- Read cluster status in terms of a specific group and its node roles.
:::

## Summary

- Chassis clustering combines two firewall nodes into one logical high-availability system.
- Redundancy groups are separate failover units, and each has one primary node.
- RG0 manages Routing Engine primacy; RGx groups manage data-plane objects.
- Priority, preemption, startup order, and node ID affect role selection.
- Monitoring can trigger failover when its configured threshold is reached.
