---
id: jsec-l-028
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ha-3
lang: en
title: Understand redundancy groups and chassis cluster roles
summary: Explain node roles, redundancy group independence, priorities, and the objects that move during failover.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-redundancy-groups.html
  title: Chassis Cluster Redundancy Groups (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Each redundancy group x functions as an independent unit of failover
  - A Chassis cluster provides interfaces and services through redundancy groups
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-redundancy-group-failover.html
  title: Chassis Cluster Redundancy Group Failover (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - By default, preemption is disabled
  - show chassis cluster status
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
A regional hospital runs two SRX nodes as a chassis cluster. During a scheduled test, the security team expects all traffic to move when one node is taken out of service, but its design assigns different redundancy groups to different nodes. The engineer must explain what the cluster status means and which traffic objects should become active after a group changes primary.
:::

## What you need to know

### Node roles and redundancy group 0

A chassis cluster has two nodes, identified as node 0 and node 1. Redundancy group 0 (RG0) manages the Routing Engines. The node where RG0 is primary has the active Routing Engine and is commonly described as the primary node of the cluster. The peer Routing Engine is in the backup role. This cluster-level description does not mean every traffic group must also be primary on the same node.

RG0 has a priority for each node. Juniper documents the selection behavior based on configured priority, node ID when priorities tie, and startup order. Preemption is a separate setting. When preemption is enabled for a group, the higher-priority node can initiate a failover to become primary. Preemption is disabled by default. Therefore, a node with a higher configured priority does not necessarily take over an already primary role immediately when preemption is off.

Treat RG0 carefully. A manual RG0 failover is a Routing Engine failover. Processes on the current primary node are terminated and restarted on the new primary Routing Engine. Operational state, such as routing information, can be lost, and system performance can be affected by process churn. A routine test of a data redundancy group should not be confused with moving RG0.

### Redundancy groups for services and interfaces

Redundancy groups numbered 1 through 128 manage collections of objects on the two nodes. A group is primary on one node and backup on the other at a time. Its associated objects are active on the primary side. When the group fails over, the associated objects move together. Redundant Ethernet interfaces are commonly associated with these groups. Their physical child links on the active node forward traffic, while the peer's child links are not active for that group.

Each group is an independent failover unit. A cluster may have RG1 primary on node 0 and RG2 primary on node 1. That arrangement can distribute active traffic between nodes. It does not imply that the cluster has two active Routing Engines: RG0 still selects the active Routing Engine. The word “primary” must always be interpreted with the group number attached.

Redundancy groups can carry different redundant Ethernet interfaces. If traffic enters on an interface associated with one group and must leave through an interface associated with another group, those interfaces may be active on different nodes. Juniper explains that traffic can cross the fabric link to the node that must process or forward it. The fabric is therefore part of the cluster's unified data plane, not an optional substitute for assigning interfaces correctly.

The maximum group count is not the same as the number of groups a specific firewall can use in a practical configuration. Juniper states that the maximum number configurable is limited by the number of redundant Ethernet interfaces. Confirm platform and release support before choosing a design. Do not equate an advertised upper bound with a recommendation to create that many groups.

| Item | Scope | What becomes primary |
|---|---|---|
| RG0 | Cluster Routing Engines | One node's Routing Engine is active |
| RG1 through RG128 | Service and interface objects | The group's objects on one node are active |
| Redundant Ethernet interface | Data interface represented across nodes | Child links on the active group node forward traffic |
| Fabric link | Cross-node data path | Carries traffic when associated objects are on different active nodes |

### Priorities, ties, and preemption

Priority values contribute to primary selection. A higher configured priority is preferred under the documented selection conditions. If priorities are equal, node ID is a selection factor; for a two-node cluster, node 0 takes precedence in the documented tie case. Startup timing also affects selection. These factors are not interchangeable with preemption.

Without preemption, the node that became primary can remain primary even if the other node has a higher configured priority. With preemption enabled, the higher-priority node can initiate failover and take the primary role. Review the group-specific configuration and operational status rather than inferring current roles from priority alone.

## How it works in practice

The hospital's design has RG0 primary on node 0, RG1 primary on node 0, and RG2 primary on node 1. RG1 carries the external-facing redundant Ethernet interface. RG2 carries an internal interface. The split can distribute active traffic, but the team must test paths where packets enter through one group and exit through another.

Start with read-only status commands:

```text
show chassis cluster status
show chassis cluster status redundancy-group 1
show chassis cluster status redundancy-group 2
```

For each group, read the priority, status, preempt value, and manual failover state together. Do not conclude that node 1 is unhealthy merely because it is secondary for RG1. It may be primary for RG2. Confirm the associated interfaces with the cluster interface and information display commands documented for the release.

Suppose a monitored failure causes RG1 to move from node 0 to node 1. The redundant Ethernet child interfaces associated with RG1 on node 1 become active and forward traffic. RG2 does not automatically change primary simply because RG1 moved. Its own state and triggers determine its behavior. This independence is central to understanding a multi-group cluster.

During a planned test, first write down expected roles by group. Confirm the application path, routing dependencies, and fabric health. If the test requires a manual failover, use the documented redundancy-group request and verify the resulting status. A manual failover is an operational action and should be covered by the change plan. In particular, avoid using an RG0 failover as a shortcut for testing a data group.

An example role matrix keeps the meaning explicit:

```text
Group   Intended primary   Objects
RG0     node0              Routing Engine
RG1     node0              External reth interface
RG2     node1              Internal reth interface
```

After the test, compare the live group states to the matrix and inspect whether any group remains manually failed over. Juniper's status command reports manual failover information. Do not change priorities merely to force a preferred layout until you know whether preemption is enabled and what other groups will do. If a failover is unexpected, preserve status output and relevant logs from both nodes before changing the configuration.

### Reading a failover symptom

If the group is primary on node 1 but the external path remains down, first confirm that the relevant redundant Ethernet interface belongs to that group and that node 1's child link is operational. Then check whether the fabric is required for a cross-node path and whether the peer interface is cabled correctly. A primary status identifies ownership of the group's objects; it does not prove that the upstream switch, route, or remote endpoint is healthy.

If two groups show different primary nodes, that can be an intentional design. If RG0 is primary on a different node than a traffic group, this can also be valid. Read each line in relation to its group. The exam tests whether you can separate cluster control roles from service and interface ownership.

:::warning Common pitfalls
- **Calling the RG0 primary node the owner of all traffic.** Check each data redundancy group separately.
- **Assuming the highest priority always wins immediately.** Check current state and whether preemption is enabled.
- **Treating a redundant Ethernet interface as an ordinary single-node port.** Its child links are active according to the group's primary node.
- **Failing over RG0 to test a data path.** RG0 moves the Routing Engine and can disrupt operational state.
- **Assuming every group moves together.** Groups are independent unless their own conditions cause a transition.
:::

:::predict After a maintenance event, RG2 is primary on node1 and RG3 is primary on node0; both nodes are healthy and each service path passes its own test. An operator proposes forcing all groups to node0 for a simpler dashboard. Should the roles be normalized?
Keep the current split ownership unless the approved design or service evidence requires a change. Different redundancy groups can have independent primary nodes, and both paths currently pass their relevant checks. Before any role change, inspect group priorities, preemption settings, interface ownership, capacity, and the intended traffic distribution. A tidy dashboard is not an operational reason to trigger a transition.
:::

:::exam-lens Exam focus
- Explain what RG0 controls and distinguish it from RG1 through RG128.
- Identify which node's group objects are active after a failover.
- Interpret priority, tie selection, startup order, and preemption as related but distinct factors.
- Explain why independent groups may be primary on different nodes.
- Recognize the fabric's role when ingress and egress group objects are on different nodes.
:::

## Summary

- RG0 controls the active Routing Engine for the cluster.
- Other redundancy groups manage service and interface objects independently.
- Each group has one primary node, and its objects are active there.
- Different groups may be primary on different nodes at the same time.
- Preemption is disabled by default, so priority alone does not describe the live state.
- Use group-specific status output to verify ownership and planned failover results.
