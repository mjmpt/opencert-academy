---
id: gcpnet-l-028
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.3
lang: en
title: Tune BGP attributes, BFD, and best-path behavior
summary: Tune BGP attributes, BFD, and best-path behavior.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/learned-routes
  title: Learned routes
  checked: '2026-12-13'
  expect:
  - Consistent AS path-based routing
- url: https://cloud.google.com/network-connectivity/docs/router/how-to/configuring-bfd
  title: Configure BFD for Cloud Router
  checked: '2026-12-13'
  expect:
  - BFD is not supported in BGP sessions that are configured for HA VPN tunnels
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
A payment platform has redundant Interconnect links. During maintenance, traffic keeps using a link that the team intended as standby, and failure detection takes longer than expected. The engineer must choose supported BGP controls, understand best-path selection scope, and avoid enabling a feature on an unsupported connection type.
:::

## What you need to know

### Attributes influence route choice

BGP exchanges reachability information along with attributes. Cloud Router's route selection considers multiple attributes and settings, including AS path length, origin type, and multi-exit discriminator (MED), with behavior depending on the best path selection mode. First identify the received prefix, attribute difference, and active selection mode. An attribute change can have no effect or a wider effect than expected.

In standard best path selection mode, AS path information is considered across routes learned on all Cloud Routers in the VPC. This makes AS path prepending a more consistent way to influence route preference across routers. Standard mode also supports configuration for MED comparisons, including whether MED is compared regardless of neighbor ASN. Legacy mode has different selection behavior. The current documentation identifies legacy as the default for a newly created VPC and recommends it unless a standard-mode feature is needed. A mode change applies across learned routes in the VPC, so assess all peers before changing it.

MED is a signal used to distinguish paths, commonly between paths from the same neighboring network. Cloud Router's settings determine whether MED is compared only within the same neighbor ASN or always compared. Do not assume a lower MED overrides every other attribute. The selection sequence and route control plane matter. A route policy can filter routes or modify BGP attributes, but it should be tested against the actual learned prefix and peer pair.

### BFD detects forwarding failures

Bidirectional Forwarding Detection (BFD) can detect forwarding path outages faster than waiting for ordinary BGP hold behavior. The Cloud Router BFD feature is supported for BGP sessions on VLAN attachments. It is not supported for HA VPN tunnel sessions or router appliance sessions. Cloud Router supports single-hop BFD only, and the documented setup requires Interconnect Dataplane v2 for the VLAN attachment. BFD authentication and multihop BFD are not supported. These limits make BFD a connection-specific choice, not a generic checkbox for every BGP neighbor.

BFD settings include the session initialization mode, minimum receive and transmit intervals, and multiplier. Both sides need compatible configuration. Align detection timers with the peer and service objectives. BFD detects forwarding failure; BGP attributes still determine preference.

| Control | Purpose | Scope or limitation |
|---|---|---|
| AS path prepending | Make an advertised path appear longer | Selection behavior depends on best path mode and comparison scope |
| MED | Signal preference among paths | Comparison can depend on neighbor ASN and VPC setting |
| Route policy | Filter or modify route attributes | Review effects on all matching prefixes |
| BFD | Detect forwarding path failure | VLAN attachment sessions with Dataplane v2; not HA VPN |
| BGP session state | Exchange routing information | Does not itself validate application reachability |

### Separate convergence from preference

A frequent operational mistake is to use BFD to express a backup preference. BFD answers whether the forwarding path is responsive. Attributes answer which of multiple available routes should be preferred. If the primary path remains healthy but has an undesired preference, changing BFD timers will not correct the policy. Similarly, AS-path prepending does not accelerate failure detection when a link stops forwarding but the BGP session remains established.

Before adjusting either class of control, identify the intended event. For routine traffic engineering, define primary and secondary advertisements and choose attributes whose documented comparison behavior produces that result. For black-hole detection, confirm that the connection supports BFD and that the peer is configured consistently. Then test one condition at a time and record observed route selection and convergence.

## How it works in practice

A company has two Partner Interconnect VLAN attachments, each with a Cloud Router BGP session. The attachments use Dataplane v2. The peer team reports that the secondary path is carrying traffic while both sessions are established. The engineer first compares the received prefix, AS path, origin, and MED on each session. The secondary path is selected because the paths are evaluated under the VPC's configured best-path mode and attributes. The fix is to correct the advertised attributes or route policy, not to change BFD.

The engineer confirms the VPC's best path selection mode and MED comparison setting. In a lab or controlled maintenance window, the team applies an approved attribute change to the secondary advertisement, such as a longer AS path where standard mode provides the intended comparison. It inspects the learned route and effective VPC route after the update. The peer team independently verifies its outbound policy. If the route is learned but the VPC route differs, the team checks dynamic routing mode and route processing rather than repeatedly changing the peer advertisement.

Separately, the team wants faster detection of a physical forwarding failure on one VLAN attachment. The engineer describes the attachment and confirms Dataplane v2. The peer supports single-hop BFD. The engineer enables BFD on the Cloud Router BGP peer in active initialization mode and sets timer values agreed with the peer. The change is not applied to HA VPN tunnels, because Cloud Router BFD does not support those sessions. A planned test disables one forwarding path while keeping the test bounded. The operators observe BFD state, BGP state, route withdrawal, and the service probe. They restore the path and confirm normal state before ending the window.

A safe operational record separates the two desired outcomes:

```text
Traffic preference: primary Interconnect path preferred by reviewed BGP attributes
Failure detection: BFD on Dataplane v2 VLAN attachment sessions
Unsupported target: HA VPN BGP sessions
Validation: learned routes, VPC routes, peer routes, application probe
```

This distinction helps future responders identify whether a problem concerns route ranking or failure detection. If both paths are up but the wrong one wins, inspect selection configuration and attributes. If the primary path fails to withdraw after forwarding loss, inspect BFD eligibility and state. If routes move correctly but the application fails, examine firewall policy, return routing, and application dependencies.

### Reviewing best-path outcomes

Capture before-and-after route information for the exact prefix. A BGP session dashboard is not sufficient because the issue may affect only one destination. Record peer ASN, prefix, attributes, mode, and installed next hop. Verify in the workload region because global routing can change cross-region path selection.

Use a maintenance window for disruptive attribute or BFD tests. Define the stop condition before starting, such as a failed health check or failure to restore the preferred route. Keep an out-of-band management path so that a routing change cannot lock operators out. Roll back the attribute or BFD configuration and verify the original route state. Do not perform a failure injection against production services without the service owner's approval and a recovery plan.

:::warning Common pitfalls
- **Using AS path prepending without checking the VPC best-path mode.** Confirm the selection behavior across all Cloud Routers.
- **Assuming MED always compares across different ASNs.** Check the configured MED comparison setting.
- **Enabling BFD on HA VPN.** Cloud Router BFD supports VLAN attachments, not HA VPN tunnels.
- **Ignoring Dataplane version.** BFD requires a provisioned VLAN attachment using Interconnect Dataplane v2.
- **Using BFD to set primary and backup preference.** Use route attributes and policy for preference; BFD detects path failure.
- **Changing timers without peer coordination.** Agree compatible values and test convergence in a controlled window.
:::

:::predict Two Interconnect BGP paths carry the same prefix; the preferred path has a shorter AS path, while the backup is reporting intermittent forwarding loss and BFD is not enabled. Should an AS-path change be the first response?
No. First confirm the installed route and investigate the forwarding loss independently from preference. BFD can detect eligible forwarding failures on supported VLAN attachment sessions using Interconnect Dataplane v2, while route attributes influence path selection. Check platform eligibility and peer coordination before considering BFD. After recovery detection is addressed, validate the desired preference with the applicable best-path behavior and route evidence.
:::

:::exam-lens Exam focus
- Explain how AS path, origin, and MED participate in Cloud Router best-path processing.
- Distinguish legacy and standard best path behavior and understand VPC-wide scope.
- Select BFD only for supported VLAN attachment sessions and eligible dataplane versions.
- Separate route preference engineering from failure detection.
- Verify exact prefix attributes, installed route, and application result after a change.
:::

## Summary

- Route attributes affect selection; BFD detects forwarding path outages.
- Standard best path selection evaluates AS path across Cloud Routers in a VPC.
- MED comparison depends on configured behavior and neighbor ASN.
- BFD is for supported Interconnect VLAN attachment sessions using Dataplane v2.
- HA VPN BGP sessions do not support Cloud Router BFD.
- Validate route choice and failure response as separate outcomes.
