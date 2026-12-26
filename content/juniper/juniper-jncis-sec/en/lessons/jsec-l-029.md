---
id: jsec-l-029
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ha-4
lang: en
title: What a chassis cluster synchronizes during live traffic
summary: Distinguish configuration synchronization from runtime object and session state synchronization
  during failover.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-overview.html
  title: Chassis Cluster Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - synchronizing configuration files
  - dynamic, runtime session state
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/security-chassis-cluster-control-plane-interfaces.html
  title: Chassis Cluster Control Plane Interfaces (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - control link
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
A regional retailer operates an SRX chassis cluster at the edge of its payment network. During a planned failover test, new connections work through the secondary node, but several established application sessions reset. The change ticket asks whether the cluster copied the policy configuration, live flow state, or both, and what the operator should verify before the next test.
:::

## What you need to know

### Configuration and runtime state are different

A cluster must coordinate more than the text of its security configuration. Configuration synchronization keeps relevant committed configuration consistent between nodes. Runtime synchronization shares operational information needed to continue service after a redundancy-group transition. These functions are related, but one does not prove the other is healthy. A matching policy on both nodes cannot demonstrate that existing flow entries or related runtime objects have reached the peer.

Configuration synchronization is associated with the control plane and the control link. Runtime state synchronization depends on cluster communication and the relevant services and platform capabilities. The exact synchronized object types depend on Junos release and device features. Do not promise that every transient value, application behavior, or external dependency is preserved. Validate the specific service and release during a controlled test.

A firewall session represents a tracked conversation and its associated forwarding and security decisions. When the cluster can synchronize suitable session information, a peer can handle traffic for an established flow after ownership changes. The receiving node still needs working interfaces, routes, security policy, and return-path reachability. If the application has its own timers or uses behavior that cannot continue across a device transition, the client can see a reset even while cluster synchronization is functioning as designed.

### Real-time objects and flow continuity

Think of runtime objects as the live context that is not captured by a static configuration commit. Session entries are a key example for stateful firewall behavior. Other platform-specific operational objects may also be exchanged. Their purpose is to let the peer make informed forwarding decisions without rebuilding every conversation from its first packet. The cluster does not synchronize the remote server's application memory, client state, or upstream network state. Those remain outside the firewall pair.

Synchronization is an ongoing process. The peer must receive updates while flows are created and changed, not merely a one-time copy at boot. A control or fabric communication fault can therefore affect new synchronization even when an older configuration still appears intact. The cluster's role and redundancy group status are useful context, but they are not a detailed per-session proof. Correlate state observations with cluster logs, interface health, and a test flow.

### Failover is a sequence, not a single switch

When a monitored fault or administrative action causes a redundancy group to change ownership, the peer assumes responsibility for the interfaces and traffic associated with that group. The result depends on the state available at transition time and on the rest of the path. A flow that existed before failover may continue if the needed state is available and the network path remains valid. A new flow after failover tests a different condition: whether the new primary can create and process sessions under its current policy and routing state.

This distinction makes test design important. Use one controlled long-lived session and one new connection. Record timestamps, source and destination, application behavior, active primary, and failover count. If only long-lived sessions fail, investigate state continuity and application expectations. If new sessions also fail, examine policy, routing, interface ownership, address resolution, and reachability on the active node.

### Similar mechanisms have separate purposes

| Mechanism | Main information or role | What it does not prove |
|---|---|---|
| Configuration synchronization | Keeps supported committed configuration aligned | That every live session is present on the peer |
| Runtime state synchronization | Shares supported live objects needed for continuity | That an application or upstream router preserves its own state |
| Redundancy group status | Shows node roles and failover state | That a particular client flow survived |
| Interface and fabric monitoring | Reports health of relevant cluster links | That policy and routing are correct end to end |

## How it works in practice

For the retailer's test, first establish a baseline before changing ownership. From operational mode, inspect cluster status and configuration synchronization status using the documented commands. Confirm that the expected node is primary for the payment redundancy group and that the peer is present. Review relevant logs and interface status. The status command is a health snapshot, not an assurance that every flow can survive a transition.

A disciplined test sequence is:

1. Select a non-production test client and a permitted service endpoint. Confirm the test is in the approved window.
2. Start a long-lived application exchange and a second, separate new connection. Record both endpoints and start times.
3. Capture the current primary and redundancy-group failover count. Check that the peer is healthy and synchronization indicators show no active fault.
4. Perform only the approved failover action. Do not combine a software upgrade, policy commit, or cabling change with the test.
5. Observe whether the long-lived flow continues, stalls, resets, or reconnects. Independently attempt the new connection.
6. Record the active node, logs, interface state, and exact timestamps. Compare application results with firewall observations.

The operational command family provides distinct views. `show chassis cluster status` summarizes node and redundancy-group roles. The configuration synchronization information command reports synchronization status for configuration. Use the release-specific Juniper operational documentation to select detailed statistics and log checks for runtime and interface problems. Avoid inferring session continuity from the word “synchronized” in a configuration view.

In this example, the new connection succeeds and the existing payment test resets. The team should not immediately change policy. First determine if the test flow was expected to be stateful across this particular transition and whether the peer had the relevant state. Next examine interface and fabric events at the failure timestamp. Then compare server and client logs. If a security policy denies the reconnect, that is a separate policy result. Make one corrective change at a time and repeat the same controlled test.

For a production incident, preserve evidence before clearing counters or restarting components. A useful record includes Junos version, cluster roles, redundancy-group status, synchronization output, relevant log messages, test endpoints, and whether each flow was established before or after transition. Redact secrets and customer payloads. Escalate a reproducible platform-specific synchronization defect with the support bundle and the smallest possible timeline.

```oca-lab
{
  "id": "jsec-runtime-continuity-review",
  "title": "Separate session and configuration evidence",
  "prompt": "Use a controlled failover record to distinguish synchronized configuration from live session continuity.",
  "start": "compare_flows",
  "nodes": {
    "compare_flows": {
      "prompt": "After RG failover, the new connection succeeds and the established session resets. Config synchronization is healthy; no server restart is recorded. What should be compared next?",
      "choices": [
        {
          "label": "Treat healthy configuration synchronization as proof the old session was present and change the security policy.",
          "verdict": "avoid",
          "outcome": "A configuration view is mistaken for runtime proof.",
          "explain": "Configuration alignment does not demonstrate that a particular live session reached the peer. A policy edit is unsupported by the current evidence."
        },
        {
          "label": "Correlate the old session timeline with documented runtime/session evidence, cluster events, and client/server timeout records.",
          "verdict": "best",
          "outcome": "Evidence targets the state and application boundary.",
          "explain": "The split result distinguishes new-session processing from continuity of an existing flow. Runtime, path, and endpoint timing evidence can separate the plausible causes.",
          "next": "retest"
        }
      ]
    },
    "retest": {
      "prompt": "The timeline shows no interface transition after ownership moved, but the application timeout is shorter than the observed pause. What is the defensible next step?",
      "choices": [
        {
          "label": "Document the application timeout explanation and repeat a permitted controlled test with one established and one new flow.",
          "verdict": "best",
          "outcome": "The leading explanation is tested without conflating flows.",
          "explain": "A bounded repeat can confirm whether the timeout explains the reset while preserving the distinction between pre-existing and newly created sessions."
        },
        {
          "label": "Clear cluster counters and declare synchronization defective based on the single reset.",
          "verdict": "avoid",
          "outcome": "Evidence is destroyed and the cause is overstated.",
          "explain": "Clearing counters removes timeline context, and one reset with an endpoint timeout does not establish a synchronization defect."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Treating a matching configuration as proof of session continuity.** Check runtime synchronization and test an established flow separately.
- **Treating any reset as a policy failure.** Compare existing-flow and new-flow behavior before editing security rules.
- **Testing several changes together.** Keep failover, upgrades, and policy edits in separate windows so evidence remains interpretable.
- **Assuming the firewall copies application state.** The cluster cannot transfer remote server memory or client application timers.
- **Reading status without timestamps.** Correlate the role change, synchronization events, and application logs on one timeline.
:::

:::predict After an RG failover at 08:32, a new test connection succeeds through the peer but a long-lived session resets; configuration synchronization was healthy before and after the event, and the application server logged no restart. What evidence distinguishes runtime-state loss from a path or application timeout?
Compare the session's establishment and reset timestamps with cluster synchronization and interface events, then inspect the firewall's documented runtime or session evidence and the client and server logs. Healthy configuration synchronization says the committed configuration aligned; it does not prove that the peer held every live session object. A reset limited to the old connection points toward state continuity or application timeout, while route or interface changes can still affect that flow. Repeat only with an approved controlled test and record both an established and a new connection.
:::

:::exam-lens Exam focus
- Distinguish committed configuration synchronization from runtime state synchronization.
- Explain why flow continuity after a redundancy-group transition depends on state and path health.
- Select evidence that separates an existing-session issue from a new-session issue.
- Avoid claiming that cluster synchronization covers external application state.
:::

## Summary

- Configuration and runtime synchronization serve different operational purposes.
- Live session state can help a peer continue supported flows after ownership changes.
- Cluster health output does not guarantee that an individual application session survives.
- Compare pre-existing and newly created connections during controlled testing.
- Use timestamps, role status, synchronization evidence, and endpoint logs together.
