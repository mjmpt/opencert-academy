---
id: lfcs-l-013
exam: lfcs
exam_version: No version identifier published on the current official pages checked
objective_ids:
- lfcs-networking-5
lang: en
title: Filter and translate traffic at a Linux gateway
summary: Build a minimal nftables policy for forwarded traffic, port redirection, and outbound address translation.
origin: ai-draft
sources:
- url: https://www.netfilter.org/projects/nftables/manpage.html
  title: nftables manual page (Netfilter Project)
  checked: '2026-12-13'
  expect:
  - masquerade makes sense only in postrouting
  - The nat statements are only valid from nat chain types
- url: https://docs.kernel.org/networking/ip-sysctl.html
  title: IP Sysctl (Linux kernel documentation)
  checked: '2026-12-13'
  expect:
  - "ip_forward"
  - "Forward Packets between interfaces"
- url: https://netfilter.org/projects/nftables/manpage.html
  title: "Netfilter nftables command manual"
  checked: '2026-12-23'
  expect:
  - "without actually applying the changes"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Controlled traffic through a site gateway
A small distribution center has a Linux gateway between its workstation VLAN and an uplink. Workstations can reach the gateway, but they cannot reach an approved software mirror. The change ticket also asks the gateway to publish an internal status service on TCP port 8443. You need to identify the packet path, allow only the required forwarding, and make the changes inspectable before loading them.
:::

## Forwarding, filtering and translation

### Filtering and translation solve different problems

Packet filtering decides whether traffic may continue. Network address translation (NAT) changes address or port fields as a packet crosses a boundary. A filter rule that accepts a packet does not automatically translate it. A NAT rule does not replace a deliberate filtering policy. Keep these questions separate: which packets are permitted, and what destination or source should those packets use?

The Linux nftables ruleset groups rules into tables and chains. A base chain attaches to a packet processing hook, such as input, forward, output, prerouting, or postrouting. The input hook handles packets delivered to the local machine. The forward hook handles packets routed through the machine. The output hook handles locally generated packets. Prerouting runs before the route decision, while postrouting runs after it. These positions explain why destination translation generally happens before forwarding and source translation happens as traffic leaves.

Filter chains can use a policy such as drop as a default and then add specific accept rules. NAT chains have a different role: the first packet of a connection establishes translation state, and conntrack applies the mapping to later packets in that connection. Consequently, changing a NAT rule does not rewrite packets from an already established connection in the same way a new flow is evaluated. When testing a change, use a new connection and inspect counters or conntrack state where available.

### Port forwarding and outbound access

Destination NAT (DNAT) changes a packet's destination before routing. A public service address and TCP port can be mapped to an internal server address and port. The gateway must have a route to that server, and the server's return path must traverse the gateway or otherwise preserve symmetric translation. The filter policy must also permit the forwarded flow. If either condition is missing, a correct DNAT rule still produces a failed connection.

Source NAT (SNAT) changes the source address as traffic exits. Use an explicit SNAT address when that address is stable and known. Masquerade is a form of source translation that uses the outgoing interface's current address, which suits a link with a changing address. Masquerading belongs in a postrouting NAT chain. It is not a generic way to translate destinations or traffic destined for the gateway itself.

Redirect is a special destination translation to the local machine. It can send traffic arriving at a router to a local daemon, such as a proxy listening on another port. DNAT instead selects another destination address, often a separate host. Choose based on where the service runs. A proxy on the gateway calls for redirect; an application server on a LAN host calls for DNAT.

### Forwarding is a kernel setting

A host does not necessarily route packets between interfaces merely because it has addresses and routes on both networks. IPv4 forwarding is controlled by the kernel `net.ipv4.ip_forward` setting. The kernel documentation specifies that its default is disabled. Setting it enables packet forwarding, and changing this special variable resets related IPv4 configuration parameters to host or router defaults. Therefore, inspect the related settings after changing it rather than assuming a single sysctl write is isolated.

The sysctl setting is not the firewall policy. Enabling forwarding allows the kernel to route eligible packets, while nftables determines which forwarded traffic the ruleset accepts. Persistent configuration is normally stored under `/etc/sysctl.d/` on systemd-based distributions, then applied with the distribution's sysctl mechanism. Verify both the live value and the file that will restore it after reboot. Do not turn a single outage into a broad permanent routing change without confirming the approved interfaces and networks.

### Packet path guides rule placement

For an incoming connection to a forwarded service, the packet first reaches the gateway's ingress interface. A prerouting NAT chain can change its destination. The route lookup then selects the internal interface. The forward filter chain decides whether this routed packet may pass. A postrouting rule can change its source if the design requires it. The reply returns through the gateway, where connection tracking reverses the translation.

For outbound workstation traffic, the gateway receives the packet on the LAN interface. A route lookup selects the uplink. The forward chain evaluates the selected interface, destination and protocol. Postrouting masquerade can then replace the private source with the uplink address. The receiving service sees the translated address. If the route is wrong, NAT cannot create reachability. If the filter drops the flow, NAT cannot make it permissible.

| Requirement | Mechanism | Typical hook or setting |
|---|---|---|
| Permit only selected routed packets | Filter rule | `forward` chain |
| Send an incoming port to another host | DNAT | NAT `prerouting` chain |
| Send traffic to a local daemon | Redirect | NAT `prerouting` or `output` chain |
| Translate a stable outgoing source | SNAT | NAT `postrouting` chain |
| Use the uplink's current source address | Masquerade | NAT `postrouting` chain |
| Allow IPv4 packets to cross interfaces | Kernel forwarding setting | `net.ipv4.ip_forward` |

## Check the approved gateway ruleset

Assume `lan0` is `10.24.8.0/24`, `wan0` is the uplink, and the internal status server is `10.24.8.40`. First inspect interfaces, routes, current rules, and forwarding state. Save the current ruleset in the change record before editing. A rules file is safer to review than a sequence of undocumented one-off commands.

```sh
ip -br address
ip route
nft list ruleset
sysctl net.ipv4.ip_forward
```

A minimal example illustrates the objects and order. The actual service port, addresses, existing table ownership, and distribution firewall manager must be confirmed before adapting it. Do not blindly load a new ruleset over a host managed by firewalld or another ruleset owner.

```nft
 table inet site_filter {
   chain forward {
     type filter hook forward priority filter; policy drop;
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ct state established,related accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.0/24 ct state established,related accept
     iifname "lan0" oifname "wan0" ip saddr 10.24.8.0/24 ip daddr 198.51.100.60 tcp dport 443 ct state new accept
     iifname "wan0" oifname "lan0" ip daddr 10.24.8.40 tcp dport 8443 ct state new accept
   }
 }
 table ip site_nat {
   chain prerouting {
     type nat hook prerouting priority dstnat; policy accept;
     iifname "wan0" tcp dport 8443 dnat to 10.24.8.40:8443
   }
   chain postrouting {
     type nat hook postrouting priority srcnat; policy accept;
     oifname "wan0" ip saddr 10.24.8.0/24 masquerade
   }
 }
```

This policy intentionally limits new outbound connections to TCP 443 in the example and permits established replies. Add only ticketed traffic, then validate syntax using the target system's nftables tooling before applying it. Maintain console access and confirm an unrelated port remains closed.

For a temporary lab test of forwarding, use a controlled maintenance window and inspect the live state:

```sh
sysctl -w net.ipv4.ip_forward=1
sysctl net.ipv4.ip_forward
nft list table inet site_filter
nft list table ip site_nat
```

The Netfilter manual documents `nft --check` for validating commands without applying them. In this example the initial outbound HTTPS allowance is scoped to the approved mirror at the documentation address `198.51.100.60`. The two directional established rules allow subsequent packets after an approved flow starts. A route lookup selects the egress before the forward filter sees the packet. After applying reviewed rules through the authorized firewall manager, test a new connection to the mirror and a new connection to the published status service, including the reply path. Check an unapproved destination as a negative control.

```console
$ sudo nft --check --file site-gateway.nft
```

## Route order and reply traffic

- **Putting masquerade in the forward chain.** It is a NAT action for postrouting. Place it after route selection on the egress path.
- **Assuming an accept rule enables routing.** The kernel forwarding setting must permit IPv4 forwarding as well.
- **Adding DNAT without a filter allowance.** Translation changes the destination; the forward filter still needs to allow the flow.
- **Using redirect for a separate server.** Redirect sends the packet to the local host. Use DNAT when the target is another machine.
- **Forgetting the return route.** The reply must return through the translating gateway for conntrack to reverse the mapping.
- **Replacing a managed ruleset.** Identify the owner first. A firewalld reload or network manager may overwrite manually inserted rules.

:::exam-lens Choose the packet hook
- Identify the packet hook that matches a filtering or translation requirement.
- Distinguish DNAT, SNAT, masquerade, and redirect by the address changed and target location.
- Explain why IP forwarding and a forward-chain allowance are separate controls.
- Read a packet path in order and locate whether a route, filter, or translation is missing.
:::

## Prove allowed and denied flows

- Filtering permits or rejects traffic; NAT rewrites packet addresses or ports.
- DNAT normally changes a destination before routing, while SNAT and masquerade act on egress.
- Redirect targets a local service; DNAT can target another host.
- IPv4 forwarding is disabled by default in the documented kernel behavior.
- Confirm filter policy, route, return path, persistence, and ruleset ownership before deployment.
