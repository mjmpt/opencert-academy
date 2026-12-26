---
id: gcpnet-l-034
exam: google-cloud-network-engineer
objective_ids:
- gcp-nw-5.2
lang: en
title: Diagnose hybrid network failures with layered evidence
summary: Correlate VPN, BGP, flow log, firewall, and packet evidence to isolate a hybrid connectivity fault.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/vpn/concepts/overview
  title: Cloud VPN overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - HA VPN is a high-availability (HA) Cloud VPN solution that lets you securely connect your on-premises network
    to your VPC network through an IPsec VPN connection
  - Network Topology is a visualization tool that shows the topology of your VPC networks
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/overview
  title: Cloud Router overview (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Cloud Router overview
  - BGP sessions
- url: https://cloud.google.com/vpc/docs/flow-logs
  title: VPC Flow Logs (Google Cloud)
  checked: '2026-12-13'
  expect:
  - VPC Flow Logs
- url: https://cloud.google.com/vpc/docs/packet-mirroring
  title: Packet Mirroring (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Packet Mirroring copies traffic from mirrored sources
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
---

:::brief Scenario
A regional hospital reports that its scheduling application can reach a database in a Google Cloud VPC only intermittently. The site-to-site VPN dashboard shows one tunnel established, but the application team sees timeouts from a new on-premises subnet. The network engineer must determine whether the fault is tunnel state, route exchange, packet filtering, or the application path, and preserve enough evidence for the maintenance review.
:::

## What you need to know

### Work from the lower network layers upward

Cloud VPN uses IPsec to securely connect a VPC network with an on-premises network. HA VPN depends on correctly configured gateway interfaces, peer addresses, IKE parameters, and routes. A tunnel that is established confirms part of the encrypted transport path. It does not prove that the correct prefixes are exchanged, that firewall rules permit the flow, or that the destination application is listening.

Cloud Router exchanges routes with the peer router using BGP. Check the BGP session state and the routes learned and advertised on both sides. A session can be up while a needed route is absent because the prefix was not advertised, a route filter rejected it, or the advertised range differs from the workload's subnet. Verify both directions. Return traffic needs a valid route too. A one-way path often appears to an application as a timeout.

Route selection and policy can affect which path is used when multiple VPN tunnels or interconnects exist. Confirm the destination prefix, next hop, priority, and effective route in the VPC. On the peer device, inspect its route table and any route maps or prefix lists. Avoid changing route priority until you know which route the packet actually follows. An unplanned route change can move unrelated traffic.

### Use logs to test a specific hypothesis

VPC Flow Logs provide sampled records about traffic to and from VM instances and other supported resources. They help establish whether traffic was observed and what addresses, ports, and disposition appear in the record. Sampling and aggregation mean that an absent record is not proof that no packet was sent. Configure logging and sampling with the required coverage before an incident if you need reliable operational evidence. Review the applicable limitations and retention settings for the environment.

Firewall rule logging can identify traffic evaluated by a logged firewall rule. Start with the source and destination tuple, protocol, port, direction, and target identity. Then determine which hierarchical and network firewall policies apply. A rule that appears permissive in one VPC may be shadowed or constrained by a higher-level policy. Logging is evidence about evaluated traffic, not a substitute for checking effective policy and rule order.

Use a narrow time range and a known test flow. For example, ask the application owner to make one connection from a named source VM to the database address and port. Note the UTC time, source address, destination address, protocol, and expected result. A reproducible tuple makes log searches and packet capture comparisons useful. Broad searches across an entire project create noise and make correlation harder.

### Escalate to packet-level inspection carefully

Packet Mirroring copies selected traffic from configured sources to a collector destination for analysis. It is useful when flow records do not explain resets, negotiation behavior, retransmissions, or application protocol symptoms. A mirror is not a general-purpose capture of every packet in every network. Its source selection, collector design, filters, and capacity determine what evidence is available. Coordinate with security and privacy owners because packet contents can include sensitive information.

Network Topology can show VPC and hybrid connectivity relationships and associated metrics, including VPN elements. It helps identify broad path and health changes. It does not replace checking route tables or per-flow policy. Likewise, a tunnel metric can show degradation without explaining whether a particular workload subnet is routed correctly. Combine an overview with targeted tests and logs.

| Evidence source | Best question it can answer | Important limit |
|---|---|---|
| VPN tunnel status and metrics | Is the encrypted tunnel established and carrying expected activity? | Does not prove correct workload routing or application health |
| Cloud Router BGP details | Which routes are exchanged with the peer? | A session can be established while the needed prefix is missing |
| VPC Flow Logs | Was a flow observed, and what tuple and disposition were recorded? | Sampling and aggregation affect what appears |
| Firewall logs and policy review | Which logged rules evaluated the traffic? | Must include higher-level policies and effective rule behavior |
| Packet Mirroring collector | What packet-level behavior occurred at selected sources? | Only configured traffic is copied; protect captured data |

## How it works in practice

For the hospital incident, first capture the exact source and destination tuple and compare the time with tunnel and BGP metrics. Confirm both HA VPN tunnels' state and inspect the Cloud Router session associated with the relevant attachment. If BGP is up, inspect advertised and learned prefixes on the Google and peer sides. Verify that the on-premises subnet is advertised, accepted, and installed, and that the VPC has a return route to it.

Next, inspect the VPC's effective routes for the database address and the relevant source range. Confirm the next hop and priority. A learned route that is not selected may lose to a more specific or preferred route. Check the peer route table for the return path. Record current routes before any adjustment so the change can be reviewed and reversed safely.

Then use a single controlled connection attempt. Search VPC Flow Logs and relevant firewall logs for the five tuple and timestamp. If the flow is absent, verify that logging is enabled for the instance or subnet and that the query uses the correct resource and time. If it is recorded as denied or does not reach the expected target, inspect the effective firewall policies and applicable rule targets. If the logs indicate permitted traffic in both directions, ask the application owner to confirm listener state and host-level firewall behavior.

If the failure remains unexplained, request a narrowly scoped Packet Mirroring capture at the appropriate source and deliver it to an approved collector. Agree on the capture window, retention, access, and stop condition first. Compare packet timestamps across the source and destination sides where supported. Look for whether SYN packets leave, whether replies return, and where resets or retransmissions begin. Packet evidence can show a path symptom, but application owners still interpret protocol semantics.

After a correction, repeat the same test from the original source and verify the reverse direction. Monitor the tunnel and route state through an observation period, then document the changed route or policy, the test tuple, the evidence used, and the application owner's confirmation. This gives the next operator a known-good reference rather than a vague note that the VPN was “fixed.”

```oca-lab
{
  "id": "gcpnet-l-034-hybrid-evidence-branch",
  "title": "Triage the hospital connection",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "A hospital test from 10.61.7.24 to the database times out. VPN and BGP are up, and both route tables contain the hospital prefix. Which evidence should the operator correlate next?",
      "choices": [
        {
          "label": "Raise the VPN route priority and change both tunnel settings before collecting flow evidence.",
          "verdict": "avoid",
          "outcome": "An unsupported route change may move unrelated traffic",
          "explain": "No evidence shows the selected route is wrong. Save current state and identify the actual disposition before changing priorities or tunnel configuration."
        },
        {
          "label": "Search flow and firewall logs for the exact tuple and UTC timestamp, then inspect effective policy.",
          "verdict": "best",
          "next": "policy",
          "outcome": "The next check distinguishes policy from workload failure",
          "explain": "The route evidence makes a missing advertisement less likely. Correlated records can show a deny or confirm that traffic reached the destination path."
        }
      ]
    },
    "policy": {
      "prompt": "The exact flow has a firewall deny record; route state remains valid. What should happen before any policy edit?",
      "choices": [
        {
          "label": "Review inherited and VPC policy scope, target, direction, protocol and port with the database owner, then propose a narrow change.",
          "verdict": "best",
          "outcome": "The deny is handled within its actual policy scope",
          "explain": "A deny record identifies policy as the current blocker. Effective policy and owner approval prevent an overly broad exception."
        },
        {
          "label": "Mirror all hospital traffic indefinitely because packet capture is always required for a firewall deny.",
          "verdict": "avoid",
          "outcome": "Capture scope exceeds the evidence need",
          "explain": "The firewall log already explains the disposition. If packet evidence later becomes necessary, arrange a limited approved capture window and retention plan."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Treating tunnel-up as end-to-end success.** Check route exchange, effective routes, policy, and the application listener.
- **Checking only the BGP session state.** Confirm the exact prefixes learned, advertised, filtered, and selected.
- **Assuming no flow-log record means no packet existed.** Review logging coverage, sampling, aggregation, and query scope.
- **Changing route priority before tracing the selected path.** Save the current route state and identify the actual next hop first.
- **Capturing broad packet data without controls.** Use a limited source and time window with approved retention and access.
- **Closing the incident after one-way connectivity returns.** Test the response path and application transaction from the original client.
:::

:::predict The hospital’s VPN tunnel is established and BGP is up. A controlled attempt from 10.61.7.24 to the database produces a firewall deny record at the exact timestamp; the required on-premises prefix is present in both route tables. Which hypothesis is best supported, and what should be checked before editing routes?
The deny record supports a policy issue more strongly than a tunnel or route exchange fault. Inspect the effective hierarchical and VPC firewall policy, including rule targets, direction, protocol and destination port, then confirm the intended database flow with the service owner. Preserve the route state because the required prefix is already present in both directions. Packet mirroring is unnecessary until logs and effective policy leave packet behavior unexplained.
:::

:::exam-lens Exam focus
- Separate IPsec tunnel state from BGP route exchange and application reachability.
- Correlate a known flow tuple and timestamp across flow and firewall logs.
- Choose Packet Mirroring when packet-level evidence is required and configure its scope deliberately.
- Verify forward and return routing before changing priorities or policy.
:::

## Summary

- An established VPN tunnel is only one part of hybrid connectivity.
- Cloud Router BGP details help verify the actual routes exchanged.
- Flow and firewall logs should be searched with a specific test tuple and time.
- Packet Mirroring can provide deeper evidence for selected traffic.
- Confirm both directions and the application path after the repair.
