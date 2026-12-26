---
id: gcpnet-l-027
exam: google-cloud-network-engineer
exam_version: Course based on Professional Cloud Network Engineer exam guide v2.6
objective_ids:
- gcp-nw-4.3
lang: en
title: Control Cloud Router advertisements and learned routes
summary: Control Cloud Router advertisements and learned routes.
origin: ai-draft
sources:
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/overview
  title: Cloud Router overview
  checked: '2026-12-13'
  expect:
  - manage corresponding BGP sessions
- url: https://cloud.google.com/network-connectivity/docs/router/concepts/learned-routes
  title: Learned routes
  checked: '2026-12-13'
  expect:
  - Cloud Router doesn't re-advertise learned routes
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
A company connects two data centers to a shared VPC. Both sites can reach the same application subnet, but one site also receives a development aggregate that should remain private. The network engineer must control the prefixes exchanged with BGP peers and understand how learned routes become VPC routes.
:::

## What you need to know

### Cloud Router is the control plane

Cloud Router is a managed BGP speaker and responder. It works with HA VPN, Cloud Interconnect, and router appliances. It manages BGP sessions and helps create dynamic routes from BGP-received or custom learned prefixes. It does not forward packets. Google Cloud's network handles packet forwarding after routes are installed. This distinction prevents a common diagnosis error: restarting or inspecting the router resource does not establish that a workload's packet path is permitted or that the selected next hop is healthy.

A BGP peer session has local and peer autonomous system numbers (ASNs), link addresses, and route exchange settings. Each session exchanges prefixes according to what each side advertises and what the other side accepts. The route advertisement configuration should be treated as a security and reachability boundary. Announcing an unintended aggregate can make remote systems send traffic toward Google Cloud for destinations that are not reachable there. Failing to advertise a needed range can leave return traffic without a route.

### Advertised and learned routes

Cloud Router can advertise subnet ranges and custom IP ranges, depending on the advertised-route configuration. A team's design should state which network ranges each peer is expected to learn. On the receiving side, Cloud Router can learn routes from BGP peers. It also supports custom learned routes, which simulate learned routes when the remote device cannot be configured to advertise them. These custom routes are associated with a BGP peer and are withdrawn when the associated session goes down, unlike a static VPC route that remains until separately removed.

Learned routes are processed by Cloud Router's dynamic route control plane and then by the VPC network control plane. The result can be a dynamic route in the VPC. A learned route is not automatically re-advertised to every other peer. Google documents that Cloud Router does not re-advertise learned routes unless Network Connectivity Center site-to-site data transfer is enabled for the relevant hybrid spoke design. Do not treat a Cloud Router as a general route reflector.

VPC dynamic routing mode affects route distribution across regions. Regional mode limits a region's dynamic route processing to Cloud Router BGP tasks in that region, producing next hops within that region. Global mode can distribute best paths between regions, so routes can have next hops in another region. Choose the mode against workload regions and required route visibility.

### Route selection and route policy

Cloud Router exposes learned-route and advertised-route controls, and BGP route policies can filter prefixes or modify BGP attributes. Attribute changes can influence route selection, but exact behavior depends on the configured best path selection mode and where the route is processed. Standard mode considers AS path across Cloud Routers in a VPC and supports more consistent AS-path-based influence. Legacy mode has different processing behavior and is the default in a new VPC network according to the current documentation. Before changing selection mode, inspect the whole VPC because the setting affects learned routes across the network.

| Route item | Meaning | Operational question |
|---|---|---|
| Advertised prefix | Range sent from Google Cloud to a peer | Does the remote site need this destination? |
| BGP-learned prefix | Range received from a remote BGP peer | Is the source trusted and the range expected? |
| Custom learned prefix | Manually supplied route associated with a peer | Is the peer/session relationship correct? |
| VPC dynamic route | Forwarding entry created after route processing | Is the next hop usable in this region? |
| Static VPC route | Manually configured forwarding entry | Could it take precedence over a dynamic route? |

### Filters and least privilege

Use route filters and advertisements to exchange only required prefixes. Keep an approved list of local subnets and remote networks. For each BGP session, compare the live route list with that list. A route policy changes which destinations are reachable, so prefer explicit ranges over broad aggregates.

Avoid duplicate or overlapping route sources unless the design intentionally uses them. A static route and dynamic route can coexist, and the VPC routing order determines which is used. Inspect the effective route table after the change.

## How it works in practice

The company has two sites, East and West. The VPC contains 10.40.0.0/16. East should receive that VPC range and advertise 10.80.0.0/16. West should receive the same VPC range but advertise only 10.90.16.0/20. Development uses 10.120.0.0/16 and must not be sent to either peer. The network engineer records the expected routes by peer before making changes.

The engineer checks each Cloud Router and BGP peer. For outgoing routes, the engineer configures the advertised ranges that belong to the relevant VPC and any approved custom ranges. For incoming routes, the engineer reviews the peer's advertised prefixes and applies supported route filters or policies so the development aggregate is not accepted. The remote teams apply the complementary export policy. The team then inspects BGP status and the learned route list for both sessions. It checks that East has 10.80.0.0/16, West has 10.90.16.0/20, and neither learned list contains the development prefix.

Next, the engineer inspects the VPC route table from the regions where workloads run. The presence of a learned route in one BGP session does not prove that the route was installed in every region. If global dynamic routing is required, validate the route in a second region. If regional mode is intended, confirm workloads use the appropriate regional next hop. The team tests an approved service flow and confirms that the return route follows the intended peer.

A change record might use a small route matrix:

```text
Peer East receives: 10.40.0.0/16
Peer East advertises: 10.80.0.0/16
Peer West receives: 10.40.0.0/16
Peer West advertises: 10.90.16.0/20
Denied from both peers: 10.120.0.0/16
```

These are example ranges. After an advertisement update, verify the peer's received route table as well as the Cloud Router view. A remote router may reject a prefix because of its own import policy, even when Google Cloud sent it. If a route is missing, determine which side failed to advertise or accept it before changing unrelated priorities. If a route is present but traffic fails, check VPC firewall policy, return routes, and the actual next hop.

For a peer that cannot advertise a required static prefix, a custom learned route may be appropriate. Tie it to the correct peer and set the prefix and priority deliberately. Since the custom learned route is withdrawn when the associated BGP session goes down, test that withdrawal behavior in a controlled environment and ensure an alternate path exists if service continuity requires it. Do not use a custom learned route as a substitute for a route advertisement that the remote operator can and should maintain.

```oca-lab
{
  "id": "gcpnet-027-cloud-router-prefix-review",
  "type": "branch",
  "title": "Resolve a missing advertised prefix",
  "start": "start",
  "nodes": {
    "start": {
      "prompt": "BGP is established, the VPC route exists, and the peer cannot see `10.80.0.0/16`; a broader aggregate is advertised. What should you inspect before changing configuration?",
      "choices": [
        {
          "label": "Reset the BGP session because an established session cannot omit a valid VPC route.",
          "verdict": "avoid",
          "outcome": "Resolve a missing advertised prefix: start decision 2 misses the evidence requirement",
          "explain": "A healthy BGP session can omit a prefix because of advertisement or policy settings."
        },
        {
          "label": "Compare Cloud Router advertised prefixes and policy with the peer import policy and learned routes for the exact subnet.",
          "verdict": "best",
          "outcome": "Resolve a missing advertised prefix: start decision 1 meets the evidence requirement",
          "explain": "This separates advertisement from acceptance and keeps the review tied to the missing prefix.",
          "next": "validate"
        }
      ]
    },
    "validate": {
      "prompt": "The exact subnet is absent from the Cloud Router advertisement list, while the peer accepts that prefix length. What is the next controlled step?",
      "choices": [
        {
          "label": "Add the approved subnet to the Cloud Router advertisement configuration and verify both route tables after propagation.",
          "verdict": "best",
          "outcome": "Resolve a missing advertised prefix: validate decision 2 meets the evidence requirement",
          "explain": "The evidence isolates the Cloud Router advertisement list; validate the result on both sides."
        },
        {
          "label": "Update the approved advertisement configuration for the required subnet, then verify the peer learned route and return route.",
          "verdict": "avoid",
          "outcome": "Resolve a missing advertised prefix: validate decision 1 misses the evidence requirement",
          "explain": "The peer policy is not the cause; this choice leaves the missing Cloud Router advertisement uncorrected."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming Cloud Router forwards packets.** It manages BGP; Google's network performs forwarding.
- **Expecting learned routes to be re-advertised to other peers automatically.** That requires the supported NCC data-transfer design.
- **Advertising a broad aggregate without validating ownership.** Limit the route set to documented destinations.
- **Treating BGP established as proof that routes are correct.** Inspect advertised, learned, and installed VPC routes.
- **Ignoring dynamic routing mode.** Check route visibility in each workload region.
- **Using custom learned routes without a peer relationship plan.** Confirm the route is attached to the intended BGP peer and understand withdrawal behavior.
:::

:::predict A Cloud Router peer is established, but the on-premises team cannot see `10.80.0.0/16`; the VPC route table contains that subnet and a separate `10.0.0.0/8` aggregate is advertised. Which evidence should be checked before changing the peer session?
Inspect the Cloud Router advertised route configuration and policy for the exact subnet, then inspect the remote peer import policy and learned routes. The established session and VPC route establish neither advertisement nor acceptance. The broad aggregate may also affect what the peer installs, so confirm the intended prefix set with the change owner before altering it. Change only the route policy implicated by the evidence and verify both directions.
:::

:::exam-lens Exam focus
- Distinguish BGP advertised routes from learned routes and VPC forwarding entries.
- Explain Cloud Router's control-plane role and what it does not do.
- Select regional or global dynamic routing based on route visibility needs.
- Use route filters and policies to constrain exchanged prefixes.
- Recognize that route propagation between peers requires the supported NCC design.
:::

## Summary

- Cloud Router manages BGP sessions and route exchange, but is not a packet-forwarding appliance.
- Advertisements should include only approved Google Cloud prefixes.
- Learned routes become dynamic VPC routes after control-plane processing.
- Regional and global dynamic routing produce different cross-region visibility.
- Check the peer route table and VPC route table after every route change.
