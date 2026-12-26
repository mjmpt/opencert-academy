---
id: jn-l-6.2
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-6.2]
lang: en
title: "Lab: configuring and checking static routes, next-hop options and a backup default route"
summary: "Static and default routes under routing-options, qualified next hops for a floating backup, discard and reject next hops, useful static route options, and the commands that prove which route is active."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/static-routing/topics/topic-map/config_static-routes.html
    title: "Configuring static routes (Juniper documentation)"
    checked: 2026-11-24
    expect: ["static route"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-route.html
    title: "show route (Juniper CLI reference)"
    checked: 2026-11-24
    expect: ["show route"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/routing-overview/topics/concept/routing-instances-overview.html
    title: "Routing instances overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["routing instance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A small office router, `of-rtr`, has two ways to the internet: a fiber link to the ISP on `ge-0/0/0` (next hop 203.0.113.1) and a backup LTE router on the LAN at 192.168.1.254. Last month the fiber failed and the office was offline for six hours, although the LTE router was working the whole time, because nobody had configured a backup route. The ticket also asks for a summary route of 10.80.0.0/16 toward the head office VPN and a guarantee that traffic to unused parts of that range does not loop. This lab builds and verifies all of it.
:::

## What you need to know

### Where static routes live

Static routes for the master instance are configured under `[edit routing-options static]`. Each route has a destination prefix and at least one next hop. Routes for a routing instance go under `[edit routing-instances <name> routing-options static]`.

### Next-hop types

| Next hop | Behavior | Typical use |
|---|---|---|
| `next-hop <address>` | Forward to that address, which must be reachable on a directly connected subnet | Normal static and default routes |
| `qualified-next-hop <address> preference <n>` | Add another next hop with its own preference | Backup next hop for the same prefix |
| `discard` | Drop matching packets silently | Summary routes; black-holing |
| `reject` | Drop and send ICMP unreachable | Tell senders the destination does not exist |
| `next-hop <interface>` | Forward out of a point-to-point interface | Tunnels and serial-style links |

### How the backup works

A normal `next-hop` uses the route's preference, 5 by default. A `qualified-next-hop` has its own preference. If you set it to 7, the primary next hop wins while it is usable. When the fiber interface goes down, its directly connected subnet disappears, the primary next hop becomes unreachable, and the qualified next hop takes over. When the fiber returns, traffic moves back.

This protects against a failure of the local link. It does not detect a failure deeper in the ISP's network while the link stays up. That needs a dynamic protocol or features such as BFD or route monitoring, which are outside this lab.

### Useful static route options

- `preference <n>`: change the preference of the whole route, for example to float it behind a dynamic route.
- `no-readvertise`: keep the route out of routing protocol exports, even if an export policy would match it.
- `resolve`: allow a next hop that is not directly connected, resolved through another route.
- `retain`: keep the route in the forwarding table when the routing process restarts.

Options can be set per route or under `routing-options static defaults` for all static routes.

### Why the discard route does not black-hole real traffic

A summary with `discard` might look dangerous: it drops everything in 10.80.0.0/16. In practice it only catches what no more specific route covers, because longest match always prefers the /24 routes for the subnets that exist. When a new head office subnet is added, the engineer adds a /24 static route for it, and that subnet stops matching the discard route at once. The same pattern is common on routers that advertise one summary to a provider: the discard route makes the summary exist in the routing table even if some subnets are down, and prevents loops for addresses that are not in use.

### Documenting static routes

Static routes are easy to forget: a "temporary" static route can quietly override a dynamic protocol for years. Add an `annotate` comment or a ticket number in a description wherever your process allows it, and review `show route protocol static` during each quarterly audit. A static route that nobody can explain is a future outage.

## How it works in practice

### The configuration

```text
[edit routing-options static]
user@of-rtr# set route 0.0.0.0/0 next-hop 203.0.113.1
user@of-rtr# set route 0.0.0.0/0 qualified-next-hop 192.168.1.254 preference 7
user@of-rtr# set route 10.80.0.0/16 discard
user@of-rtr# set route 10.80.1.0/24 next-hop 10.255.255.2
user@of-rtr# set route 10.80.2.0/24 next-hop 10.255.255.2
user@of-rtr# top
user@of-rtr# show | compare
user@of-rtr# commit confirmed 5 comment "CHG-6650 backup default and summary"
```

10.255.255.2 is the far end of the VPN tunnel on a directly connected tunnel subnet. The /24 routes carry real traffic. The /16 `discard` route catches anything else in 10.80.0.0/16 and drops it, instead of sending it to the default route and the internet, where it could loop back.

### Verifying the default route

```text
user@of-rtr> show route 0.0.0.0/0 exact

inet.0: 14 destinations, 15 routes (14 active, 0 holddown, 0 hidden)

0.0.0.0/0          *[Static/5] 00:03:12
                    > to 203.0.113.1 via ge-0/0/0.0
                    [Static/7] 00:03:12
                    > to 192.168.1.254 via ge-0/0/1.0
```

Now the failover test, during the window, with the ISP link unplugged:

```text
user@of-rtr> show interfaces ge-0/0/0 terse
ge-0/0/0                up    down

user@of-rtr> show route 0.0.0.0/0 exact

0.0.0.0/0          *[Static/7] 00:00:04
                    > to 192.168.1.254 via ge-0/0/1.0
```

The LTE next hop became active within seconds. After the fiber is reconnected, the preference 5 next hop returns.

### Verifying longest match and the discard route

```text
user@of-rtr> show route 10.80.1.20
10.80.1.0/24       *[Static/5] 00:05:01
                    > to 10.255.255.2 via st0.0

user@of-rtr> show route 10.80.99.1
10.80.0.0/16       *[Static/5] 00:05:01
                      Discard
```

The /24 is chosen for a used subnet. The /16 discard is chosen for an unused part of the range. This is longest match in action.

### Checking the forwarding table

```text
user@of-rtr> show route forwarding-table destination 0.0.0.0/0
user@of-rtr> show route protocol static terse
```

### Worked diagnostic: the active default changes only after the primary next hop is unusable

Before a planned failover test, `show route 0.0.0.0/0 exact` displays the fiber next hop as `*[Static/5]` and the LTE next hop as `[Static/7]`. The backup is configured but inactive because the lower preference value wins while the primary is usable. In the approved test window, synthetic post-failure evidence shows the fiber interface link down and the LTE entry starred at preference 7. That is the expected local-link behavior. It does not prove that the qualified next hop detects a deeper ISP failure while the interface stays up. For the office summary, a lookup for `10.80.1.20` should select the more specific `/24`; an unused `10.80.99.1` should select the `/16` discard. Verify each claim with its exact route lookup rather than assuming the default route or summary behaves as intended.

:::predict The default lookup shows fiber as `*[Static/5]` and LTE as `[Static/7]`; synthetic post-failure evidence shows the fiber link down and LTE starred. What does this prove, and what does it not prove?
It shows the qualified next hop takes over when the primary's directly connected next hop becomes unreachable. It does not prove detection of an upstream ISP failure while the local fiber link remains up. Separately verify a used `/24` selects the VPN next hop and an unused address selects the `/16` discard.
:::

```oca-lab
{
  "id": "jn-l-6.2-verify-static-failover-and-summary",
  "type": "branch",
  "title": "Verify static failover and summary behavior",
  "prompt": "Use synthetic route-table evidence to distinguish the active next hop and longest match.",
  "trademark": "Illustrative Junos routing exercise based on the lesson's supplied configuration and output.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Before failure, `show route 0.0.0.0/0 exact` marks fiber `[Static/5]` with `*` and lists LTE `[Static/7]` without `*`. What does this evidence mean?",
      "choices": [
        {"label": "LTE is preferred because it has the larger preference value.", "verdict": "avoid", "outcome": "For Junos route preference, the lower value wins while its next hop is usable.", "explain": "The star marks the active fiber route at preference 5."},
        {"label": "Fiber is active and LTE is the qualified backup; the preference 7 next hop can take over when the primary becomes unreachable.", "verdict": "best", "outcome": "This matches the active marker and the configured higher backup preference.", "explain": "The local-link failover behavior does not test a deeper ISP failure.", "next": "second"},
        {"label": "Both next hops forward every packet because they are in the same route entry.", "verdict": "avoid", "outcome": "The output marks only one active route next hop for this configured case.", "explain": "Do not infer load balancing from the presence of two next-hop lines."}
      ]
    },
    "second": {
      "prompt": "Synthetic lookups show `10.80.1.20` using `10.80.1.0/24` through the VPN and `10.80.99.1` using `10.80.0.0/16 Discard`. What do the two results confirm?",
      "choices": [
        {"label": "Longest match selects the used /24, while the summary discard catches an unused address in the /16.", "verdict": "best", "outcome": "The more-specific route carries the configured subnet and the less-specific discard prevents fallback for unused space.", "explain": "A route lookup for each address demonstrates the distinct outcomes."},
        {"label": "The /16 always wins because it covers more addresses than the /24.", "verdict": "avoid", "outcome": "Prefix length, not address-space size, determines the more-specific longest match.", "explain": "The /24 is longer and wins for addresses inside that subnet."},
        {"label": "The discard route sends unused addresses to the LTE next hop.", "verdict": "avoid", "outcome": "A discard next hop silently drops matching traffic.", "explain": "Keep default-route failover separate from the summary route."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Giving the backup next hop a lower preference than the primary.** Then the backup carries traffic all the time.
- **Using a next hop that is not directly connected.** The route becomes hidden unless you use `resolve`.
- **Expecting a static backup to detect upstream failures.** It reacts only when the local next hop becomes unreachable.
- **Using `reject` where `discard` was meant.** `reject` sends ICMP messages, which can help an attacker map the network and costs RE work.
- **Forgetting the summary discard route.** Without it, traffic to unused addresses in the range can follow the default route and loop.
- **Testing failover only in theory.** Pull the cable in a window and record the result.
:::

:::exam-lens Exam focus
- Configure static and default routes with correct syntax under `routing-options static`.
- Build a backup route with `qualified-next-hop` and a higher preference.
- Choose between `discard` and `reject` next hops.
- Verify the active route with `show route` and `show route forwarding-table`.
- Explain why a static route is hidden or inactive.
:::

## Summary

- Static routes go under `routing-options static`, or under a routing instance.
- `qualified-next-hop` with a higher preference gives a floating backup next hop.
- `discard` drops silently; `reject` drops and sends ICMP unreachable.
- Options like `no-readvertise`, `resolve` and `retain` change how a static route behaves.
- Longest match chooses between a specific route and a covering summary.
- Prove failover with a real test and `show route ... exact`.
