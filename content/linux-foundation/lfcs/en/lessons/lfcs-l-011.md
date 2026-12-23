---
id: lfcs-l-011
exam: lfcs
objective_ids:
- lfcs-networking-3
lang: en
title: Trace network state from interface to neighbor
summary: Use live event monitoring and targeted interface, route, and neighbor checks to isolate intermittent Linux
  network failures.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/ip-monitor.8.html
  title: ip-monitor(8), iproute2
  checked: '2026-12-13'
  expect:
  - The ip utility can monitor the state of devices, addresses and routes continuously.
  - OBJECT-LIST is the list of object types that we want to monitor.
- url: https://man7.org/linux/man-pages/man8/ip-neighbour.8.html
  title: ip-neighbour(8), iproute2
  checked: '2026-12-13'
  expect:
  - The ip neigh command manipulates neighbour objects
  - failed max number of probes exceeded without success
- url: https://man7.org/linux/man-pages/man8/ip-route.8.html
  title: ip-route(8), iproute2
  checked: '2026-12-13'
  expect:
  - ip route show
- url: https://man7.org/linux/man-pages/man8/ip-neighbour.8.html#get
  title: "iproute2 neighbor lookup syntax"
  checked: '2026-12-23'
  expect:
  - "ip neigh get ADDR dev DEV"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief An interface appears up but traffic fails
A regional warehouse reports that a Linux inventory server loses access to one subnet for several seconds at a time. The link stays up, and a manual retry often succeeds. The on-call administrator needs to capture changing kernel network state and decide whether the fault is local to the interface, neighbor resolution, or route selection.
:::

## Link, address, route and neighbor state

### Build a layered picture before changing anything

Network troubleshooting is more reliable when each observation answers one question. Start with link and address state, then inspect the route the kernel would use, then check neighbor resolution on the directly connected link. Finally, test the remote service and inspect packet or socket evidence if the earlier layers look correct. A successful ping to a gateway does not prove that an application port is reachable. A failed name lookup does not prove that the IP path is broken.

The `ip` command exposes kernel networking objects. `ip -details link show dev ens192` reports link flags and device details. `ip address show dev ens192` shows assigned addresses and scope. `ip route get 192.0.2.44` asks the kernel to resolve the route for a destination, including the selected output device and source address. This is more useful than reading a route table without considering policy rules or the specific destination.

### Watch changes as they happen

`ip monitor` listens for route netlink events. It can report link, address, route, neighbor, and other object changes. This makes it useful for intermittent problems that disappear before an administrator can run a one-time `ip addr` or `ip route` command. Use a focused object list or device filter to limit unrelated events. `ip -ts monitor link address route neigh dev ens192` adds compact timestamps and limits output to relevant state on one interface.

Monitoring reports changes; it is not a continuous health probe and does not explain why another component changed the state. Pair it with logs from the network manager or service that owns configuration. Start capture before reproducing the symptom. Record the time, destination, interface, and workload action. If the event stream shows a route deletion at the failure time, investigate configuration ownership and logs rather than repeatedly adding the route by hand.

### Interpret neighbor state carefully

For IPv4, the neighbor table is commonly called the ARP table. It maps protocol addresses to link-layer addresses for hosts sharing a link. IPv6 uses neighbor discovery for the corresponding local-link resolution. `ip neigh show dev ens192` lists entries for one interface. States such as `REACHABLE`, `STALE`, `INCOMPLETE`, and `FAILED` describe resolution and reachability validation, not end-to-end application health.

An `INCOMPLETE` entry means resolution has not completed. `FAILED` indicates that neighbor validation exhausted its probes without success. A `STALE` entry remains a usable but suspect cached mapping until traffic causes validation. Do not flush the whole neighbor table as a first diagnostic step. Flushing destroys useful evidence and can trigger a burst of new address resolution. First capture the current entry, the destination's MAC address where independently known, and any switch or hypervisor events.

### Separate path selection from packet delivery

The route lookup answers where the kernel intends to send a packet. `ip route get 192.0.2.44` can reveal an unexpected source address, interface, or next hop. The route table itself can be inspected with `ip route show` and, for IPv6, `ip -6 route show`. A correct route is necessary but does not confirm that frames cross a switch, firewall, tunnel, or remote host.

When a route points to a gateway on the local Ethernet, check that gateway's neighbor entry. When it points through a tunnel, inspect the tunnel device and its peer state using the tools for that implementation. A destination outside the local subnet usually has a neighbor entry for the next-hop router, not for the final remote host. This distinction prevents a common misdiagnosis: looking for the remote server's MAC address on a routed network.

| Observation | What it establishes | Next useful check |
|---|---|---|
| Link reports `UP` and `LOWER_UP` | The interface and lower layer report carrier | Address state, counters, and switch port events |
| Route lookup selects an unexpected device | Kernel path selection differs from the intended path | Policy rules, route metrics, and manager configuration |
| Neighbor entry is `FAILED` | Local-link resolution did not validate the neighbor | VLAN, peer address, duplicate address, and L2 path |
| Route and neighbor look right, TCP fails | Local path selection and next-hop resolution appear plausible | Firewall counters, packet capture, listener, and return route |

## Watch the failing path one layer at a time

Assume the inventory server uses `ens192`, has address `198.51.100.18/24`, and reaches an API at `192.0.2.44` through gateway `198.51.100.1`. The report says failures occur during a nightly sync. Capture state before starting the sync:

```sh
ip -ts monitor link address route neigh dev ens192
```

In a second terminal, save a baseline in the ticket:

```sh
ip -details link show dev ens192
ip address show dev ens192
ip route get 192.0.2.44
ip neigh show dev ens192
```

Suppose the route lookup says `via 198.51.100.1 dev ens192 src 198.51.100.18`, but the neighbor entry for `198.51.100.1` changes from `STALE` to `FAILED` during the incident. That points toward local next-hop resolution. It does not by itself prove whether the cause is a switch VLAN change, a gateway outage, or a host-side filtering rule. Correlate timestamps with switch telemetry and the gateway's status. Avoid adding a permanent neighbor entry as a workaround unless the network design explicitly requires one.

If the neighbor remains reachable but the route lookup selects a different interface than expected, inspect route policy:

```sh
ip rule show
ip route show table all
ip -6 route show
```

These commands are observational. If a configuration manager owns routes, correct the source configuration through its normal change process. A temporary `ip route add` may restore service but can be lost at reboot or conflict with that manager. Document a temporary route separately from the durable correction.

For a service-specific test, use the actual protocol and port. `getent ahosts api.example.test` tests host name resolution through the system's configured name service. `curl --connect-timeout 3 https://api.example.test/health` tests name resolution, TCP establishment, TLS, and the HTTP endpoint together, but a failure still needs separation into those layers. `ss -tn state established` shows established TCP sockets; it does not show packets dropped before a socket exists. If packet capture is authorized, a short capture filtered to the gateway and service port can show whether requests leave and replies return. Protect captures because payloads may contain sensitive data.

Keep the evidence narrow and time-bound. Capture counters before and after the sync with `ip -s link show dev ens192`; counter names and usefulness depend on the driver. Compare deltas rather than treating a large lifetime count as proof of the active incident. Preserve command output, UTC timestamps, and the exact destination. Reproduce once if safe, then stop monitoring to avoid an unbounded terminal log.

The iproute2 neighbor manual defines `FAILED` as exhausted neighbor probes. A record in that state does not identify which device dropped the probes. After `ip route get` shows an on-link destination or next hop, use `ip neigh get ADDRESS dev DEVICE` to inspect that exact entry. Capture the route, interface, and timestamp before disturbing the cache. In the simulated example, the route picks `ens192`, and the neighbor cache shows the selected on-link destination has failed validation.

```oca-lab
{
  "id": "lfcs-011-link-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Inspect the failed neighbor entry",
  "prompt": "Read-only terminal simulation. The route has already selected ens192.",
  "promptText": "[learner@link-check ~]$",
  "hostTitle": "learner@link-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The route has already selected ens192.",
  "tasks": [
    {
      "id": "read-neighbor",
      "prompt": "Read the neighbor entry for 192.0.2.44 on ens192.",
      "hint": "Use ip neigh get ADDRESS dev DEVICE.",
      "accept": [
        "^ip\\s+neigh\\s+get\\s+192\\.0\\.2\\.44\\s+dev\\s+ens192$"
      ]
    }
  ],
  "commands": {
    "ip neigh get 192.0.2.44 dev ens192": "192.0.2.44 dev ens192 FAILED"
  }
}
```

## Misreading carrier, routes and neighbors

- **Treating `UP` as proof of working connectivity.** Carrier state says little about routing, name resolution, filtering, or the remote application.
- **Testing only the final host with ping.** ICMP may be filtered, and a successful response does not test the application's port or protocol.
- **Flushing neighbors before recording them.** Capture states and timestamps first because a flush removes evidence and changes network behavior.
- **Reading the route table without a destination.** Use `ip route get` for the actual address to see selected source and device.
- **Assuming the remote host has a local MAC entry.** A routed path resolves the next hop on the local segment.
- **Making a manual route change while a manager owns configuration.** Correct the durable source and document temporary recovery actions.

:::exam-lens Reachability evidence by layer
- Use `ip` observations to separate interface, address, route, and neighbor problems.
- Monitor relevant kernel events during an intermittent failure and correlate timestamps.
- Explain what neighbor states show and what they do not prove.
- Choose a protocol-level test that matches the reported service.
:::

## Record the affected hop

- Start with read-only state collection at the interface, address, route, and neighbor layers.
- `ip monitor` captures state transitions that a one-time query can miss.
- A failed neighbor entry points to local-link resolution, not automatically to a specific cause.
- `ip route get` identifies the kernel's selected path for a particular destination.
- Correlate kernel state with manager logs, network telemetry, and service-level tests before changing configuration.
