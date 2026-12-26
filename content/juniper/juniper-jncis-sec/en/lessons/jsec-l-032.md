---
id: jsec-l-032
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-identity-2
lang: en
title: Trace JIMS ports and protocols across the identity path
summary: Map each documented transport to its communicating components and use that map to constrain firewall
  changes.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/jims/JIMS/topics/topic-map/how-jims-works.html
  title: JIMS User Guide, collector communication
  checked: '2026-12-13'
  expect:
  - dynamic ports 49152 through 65535
- url: https://www.juniper.net/documentation/us/en/software/jims/JIMS/topics/topic-map/jims-installation.html
  title: JIMS User Guide, transport configuration
  checked: '2026-12-13'
  expect:
  - JIMS server's HTTPS server port number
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
A financial services change board receives a request to open “the JIMS ports” between a server VLAN and several SRX devices. The request names no direction, transport, or source system, and a previous rule permitted broad traffic between those networks. The firewall administrator needs a precise flow map before approving any access.
:::

## What you need to know

### A port belongs to a specific conversation

A port number has meaning only when paired with a protocol, direction, and communicating components. JIMS uses multiple conversations for collection and delivery. A single catch-all rule obscures which dependency is needed and can expose services that are not required. Begin with the source, destination, initiating side, transport protocol, and purpose of each flow. Validate that map against the deployed JIMS configuration because some listener ports are configurable.

For Active Directory collection, Juniper documents LDAP over TCP port 389 or LDAPS over TCP port 636. These are alternatives selected according to the directory connection design. Do not open both automatically if the deployment uses only one. JIMS also communicates with domain controllers or Exchange servers using Microsoft RPC over TCP port 135 and dynamic ports 49152 through 65535 for the documented event collection path. Dynamic RPC requirements must be assessed with the Windows administrators and the actual host firewall design. A rule for TCP 135 alone does not represent every RPC exchange described by the guide.

For syslog sources, the guide identifies TCP and UDP port 514 for incoming syslog messages. The correct transport depends on the configured sender and listener. Do not infer that every source sends both. Confirm the event source, destination listener, and protocol in the JIMS configuration and the sending server’s configuration.

JIMS sends collected data to JIMS servers using TLS over TCP port 443 in the collector-server path described in the guide. The server’s SRX-facing HTTPS listener also defaults to TCP port 443, but the documented settings allow that port to be changed. A custom value must match the corresponding SRX WebAPI configuration. Do not confuse the collector’s communication with the SRX client query connection simply because both may use HTTPS.

| Conversation | Documented transport | Operational check |
|---|---|---|
| JIMS to directory service | TCP 389 LDAP or TCP 636 LDAPS | Which directory method is configured? |
| JIMS to domain controller or Exchange event source | TCP 135 and dynamic TCP 49152 through 65535 for RPC | Are the required RPC paths available between these hosts? |
| Syslog source to JIMS | TCP or UDP 514 | Which transport does the sender use? |
| Collector to JIMS server | TLS over TCP 443 | Is the configured destination listener reachable? |
| SRX to JIMS server | HTTPS listener, default TCP 443 and configurable | Do server and SRX WebAPI port settings agree? |
| JIMS debug listener | HTTP default TCP 8082, disabled by default | Is debugging explicitly enabled and restricted? |

### Secure transport and configurable listeners

Juniper’s guide recommends HTTPS rather than HTTP for SRX communication. The debug HTTP port is disabled by default and is described primarily for debugging. If it is enabled or changed, the corresponding SRX setting must agree. A firewall rule should not enable a protocol merely because the software supports it. Keep debug access off when it is not required, and limit any temporary diagnostic access to the management path and approved endpoints.

The server HTTPS and HTTP values are configurable within documented valid TCP port ranges. This means a port matrix copied from another site may be wrong. Check the actual listener configuration, the SRX WebAPI configuration, and the network policy. A mismatch can look like a generic reachability problem even when routing is correct. Make the port agreement explicit in the change record.

### Use the direction of initiation

A useful rule description says who initiates a connection. For example, “JIMS collector to directory service, TCP 636, LDAPS” is clearer than “allow 636.” Return traffic is normally handled by the relevant stateful device behavior, but the requested initiating direction must still match the architecture and policy. Where the product uses a client query or API, identify which endpoint initiates it from the documented workflow rather than guessing from the noun names.

Network teams should verify each flow at both the endpoint and the intervening control. A listening socket does not prove that the right source can reach it. A permissive firewall rule does not prove that the server is listening on that port. Correlate timestamps from a connection test, firewall logs, and the JIMS or Windows service logs. Keep the tests narrow and avoid scanning production services broadly.

## How it works in practice

During the change review, the JIMS owner confirms that this deployment uses LDAPS for the directory, receives syslog from two appliances over UDP, and uses the default HTTPS listener for SRX communication. The Windows team confirms the documented RPC event collection requirement for its domain controllers. The network engineer records each source and destination subnet, transport, port, direction, and business purpose before editing policy.

A safe review sequence is:

1. Read the actual JIMS listener and source configuration.
2. Confirm whether directory access uses LDAP or LDAPS.
3. Identify configured syslog senders and their selected transport.
4. Confirm the RPC dependencies with the Windows service owner.
5. Verify the configured HTTPS port on JIMS and the SRX WebAPI side.
6. Add the narrow flows, commit in a maintenance window, and test each dependency.

For a Junos policy review, inspect the candidate configuration and the active policy context. The following commands show relevant configuration areas; they do not prove application-level connectivity.

```text
show configuration security zones
show configuration security policies
show configuration services user-identification
show security policies
```

If SRX communication fails after a server port change, compare the listener value with the SRX WebAPI value first. Then test reachability between the exact endpoints and inspect logs on both sides. A port mismatch is more likely than a need to permit all traffic. If the debug listener was enabled during diagnosis, remove or disable that temporary exposure after the test and document the final state.

A change ticket should retain a matrix with columns for source, destination, protocol, destination port, initiator, owner, and validation result. For dynamic RPC, state the host scope and the approved Windows firewall handling rather than reducing the requirement to a misleading single port. If an endpoint changes, revisit the matrix rather than broadening the destination to an entire server network.

:::predict Directory queries succeed over TCP 636, but JIMS does not receive logon events from one domain controller; the request proposes opening every port from the server VLAN to the firewall VLAN. What should the change owner validate first?
Keep the directory path separate from event collection. Confirm the configured event source, initiating host, destination, and RPC requirements with the Windows and JIMS owners, including TCP 135 and the documented dynamic TCP range where that collection design requires it. A successful LDAPS query proves only the directory conversation. It does not show that event collection works. Compare the approved flow map with host and network firewall logs, then permit only the required source and destination pairs. Do not solve a missing domain-controller event path by broadening SRX-facing access, because that changes a different conversation and leaves the original evidence gap unexplained.
:::

```oca-lab
{
  "id": "jsec032-jims-flow-review",
  "type": "branch",
  "title": "Review the JIMS flow request",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "LDAPS works, but domain-controller events are missing. Which evidence should guide the change?",
      "choices": [
        {
          "label": "Map the configured event source, initiating host, destination, and RPC requirements with Windows and JIMS owners.",
          "next": "scope",
          "verdict": "best",
          "outcome": "classify choice 1: Evidence isolates the decision.",
          "explain": "LDAP success verifies directory access only. Event collection has a separate path, so confirm the deployed source and RPC requirements."
        },
        {
          "label": "Permit all traffic from the server VLAN to every SRX.",
          "verdict": "avoid",
          "outcome": "classify choice 2: The proposed shortcut lacks support.",
          "explain": "The report concerns a domain-controller event path, not every SRX listener. Broad access hides the missing dependency."
        }
      ]
    },
    "scope": {
      "prompt": "The required event flow is verified. What next?",
      "choices": [
        {
          "label": "Add only verified source, destination, protocol, and ports, then confirm event arrival.",
          "verdict": "best",
          "outcome": "scope choice 1: The next action is bounded and verifiable.",
          "explain": "A bounded rule has a measurable result."
        },
        {
          "label": "Open both LDAP variants and all ports from every management subnet.",
          "verdict": "avoid",
          "outcome": "scope choice 2: The alternative exceeds or ignores the evidence.",
          "explain": "The deployment uses a specific directory method and source set. Extra paths expand exposure."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Opening only TCP 135 for the documented RPC collection path.** Account for the associated dynamic TCP range and confirm it with Windows owners.
- **Treating LDAP and LDAPS as simultaneous requirements.** Verify which directory transport is configured.
- **Assuming every JIMS deployment uses port 443 unchanged.** Check the configured listener and matching SRX WebAPI value.
- **Leaving debug HTTP open after troubleshooting.** It is disabled by default and intended primarily for debugging.
- **Ignoring syslog transport choice.** Confirm whether the sender uses TCP or UDP 514.
- **Writing a rule without direction or endpoints.** Record who initiates, which service receives, and why.
:::

:::exam-lens Exam focus
- Match documented JIMS communications to their protocol and port.
- Distinguish directory traffic, RPC event collection, syslog, and HTTPS delivery.
- Recognize that listener values can be configurable and must agree across peers.
- Prefer HTTPS and treat the debug HTTP listener as an explicitly controlled diagnostic path.
:::

## Summary

- JIMS depends on several distinct flows, not one generic “JIMS port.”
- Directory access uses TCP 389 LDAP or TCP 636 LDAPS as configured.
- The documented RPC collection path includes TCP 135 and dynamic TCP ports.
- Syslog sources use TCP or UDP 514 according to their configuration.
- HTTPS defaults to TCP 443 in documented paths, but listener settings can be changed.
- Validate endpoints, direction, protocol, and matching configuration before changing policy.
