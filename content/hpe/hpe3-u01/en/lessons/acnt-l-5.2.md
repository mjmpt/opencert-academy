---
id: acnt-l-5.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-5.2]
lang: en
title: "The default gateway explained"
summary: "Same subnet traffic goes direct by ARP. Remote traffic goes to the default gateway MAC. The gateway address must live inside the host subnet. Local works plus remote fails is the gateway accent. Verify the triple, then the first hop, then remote by number."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826.txt
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-12-09
    expect: ["Ethernet Address Resolution Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An employee can open the office share and ping the printer, yet every internet site times out. The IP address looks correct and the subnet mask matches the wall chart. The missing line in the host configuration is the default gateway, empty since a manual setup skipped it. Without a gateway, the laptop knows only its own subnet exists, and the entire internet is effectively unreachable.
:::

## What you need to know

### On link versus off link

Every IP host divides destinations into two sets. On link destinations share the host subnet, so the host delivers directly using ARP to learn their MAC addresses. Off link destinations sit in other subnets, so the host must hand packets to a router on its own link, called the default gateway. The decision is pure mask arithmetic: AND the destination with the host mask, compare with the host network address, and delivery mode follows. Same network means direct ARP. Different network means send to the gateway MAC. This single rule explains a family of symptoms. Local share works, internet fails: gateway missing or wrong. Local server also fails: suspect mask, VLAN or link. Remote subnet fails while gateway pings fine: suspect routing beyond the gateway. Exam stems state host address, mask and destination, then ask how the packet leaves. Run the AND comparison and the answer writes itself. The gateway address itself must always be on link, inside the host subnet, or the host cannot resolve its MAC.

### What the gateway does

The default gateway is a router interface, usually on a multilayer switch or edge router, owning the first usable address of the subnet by convention. Receiving off link packets, it routes them toward destinations using its routing table, reaches the internet through its own default route, and returns replies to the host subnet. The gateway also serves as DHCP option 3, so automatic addressing installs it consistently. Hosts learn nothing about remote topologies; they apply one rule to a configured gateway address. That simplicity is the design strength. Change the internet path once at the gateway, and every host benefits. Misconfigure the gateway address on a host, and that host alone fails remotely while neighbours fine. Exam wording varies: default gateway, default router and gateway of last resort all name the same host side concept. The route table entry 0.0.0.0/0 on the host points at the gateway IP, while on the router the same entry points upward toward the provider.

### Gateway fault patterns

Five patterns recur in tickets and stems. One: gateway field blank, local works, remote fails completely. Two: gateway IP from another subnet, a classic copy error, so ARP for the gateway never answers. Three: gateway IP correct but belongs to a dead device, so ARP times out and remote access dies while local survives. Four: mask too small or too large, so the host misjudges on link versus off link boundaries. Five: gateway pings fine but remote still fails, moving suspicion beyond the first hop to routing, NAT or firewall policy upstream. The diagnostic order follows the pattern. Verify host IP, mask and gateway as a triple from the plan. Ping the gateway by IP to prove the first hop. Ping a remote IP by number to separate routing from DNS. Only then investigate services. A wrong mask deserves special attention because it creates asymmetric beliefs: the host thinks a server is local and ARPs into silence, while the server thinks the host is remote and replies through its gateway, producing one way failure stories.

### Gateways in VLAN designs

Each VLAN subnet needs its own gateway address, typically a routed interface on the multilayer switch serving that VLAN. DHCP scopes align gateway option per subnet, and static hosts receive the matching triple of address, mask and gateway. A host moved between VLANs without renumbering fails locally even though its gateway knowledge was perfect before. Multi gateway hosts and redundant gateway protocols such as VRRP present one virtual gateway address backed by physical devices, which changes nothing from the host viewpoint. Exam stems give a VLAN plan and a host symptom, expecting you to match host subnet to gateway subnet. If VLAN 20 hosts use gateway 192.168.10.1 while their subnet is 192.168.20.0/24, that mismatch is the planted fault. Always verify the triple against the VLAN plan before deeper theories. Gateway literacy is mostly plan literacy applied quickly.

## How it works in practice

The failing laptop configuration is audited against the subnet plan. The checks run in the order: triple, first hop, remote by number.

```text
Subnet plan (Accounts): 192.168.10.0/24, gateway 192.168.10.1

Laptop configuration found
 IP address:   192.168.10.44
 Subnet mask:  255.255.255.0
 Default gateway: (blank)

Checks
 ping 192.168.10.1        -> proves first hop path
 ping printer (on link)   -> works, direct ARP
 ping 203.0.113.5 (IP)    -> fails, no off link route

Fix: set gateway 192.168.10.1, retest remote ping,
 then name resolution, then the web service
```

Setting one field repaired internet access for that laptop, because every other element, address, mask, link and gateway device, was already healthy. The ticket teaches the general method: prove the local triple, prove the first hop, then test remote reachability by number before blaming DNS or the application. Most gateway stems collapse once the triple is audited against the plan. Redundant gateway designs do not change host logic. Whether one physical router or a virtual gateway pair answers ARP, the host still checks its mask, decides off link, and frames packets to the gateway MAC it resolved. Host side questions stay stable across gateway redundancy choices.

### Comparison

| Destination | Host decision | Frame addressed to |
| --- | --- | --- |
| Same subnet | On link, ARP for the destination | Destination MAC |
| Different subnet | Off link, send to gateway | Gateway MAC |
| Internet address | Off link via default route | Gateway MAC |
| Gateway IP itself | On link by definition | Gateway answers ARP |
| Broadcast address | Local delivery | Broadcast MAC ff:ff:ff:ff:ff:ff |

Mask comparison decides the row. The gateway must sit inside the host subnet for the second row to work.

```oca-lab
{
  "id": "hpe-u01-52-gateway-check",
  "type": "branch",
  "title": "Trace the default gateway",
  "start": "initial",
  "nodes": {
    "initial": {
      "prompt": "A laptop is 192.168.40.27/24 with gateway 192.168.41.1. It reaches 192.168.40.12 but not remote IP 10.20.8.15. What should be checked first?",
      "choices": [
        {
          "label": "Correct the gateway to an approved on-link address, then test the first hop.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The laptop can resolve its first hop locally.",
          "explain": "The gateway is outside the host /24, while local delivery works. Repair the endpoint first."
        },
        {
          "label": "Change the remote router route.",
          "verdict": "avoid",
          "outcome": "The laptop still has no usable first hop.",
          "explain": "This skips the endpoint first-hop fault."
        }
      ]
    },
    "followup": {
      "prompt": "After correcting the gateway, numeric IP reachability succeeds but the service name fails. What is the next check?",
      "choices": [
        {
          "label": "Revert the gateway change and replace the adapter.",
          "verdict": "avoid",
          "outcome": "Previously working remote connectivity is lost.",
          "explain": "The gateway and numeric tests pass, so rollback contradicts the evidence."
        },
        {
          "label": "Check DNS because numeric IP reachability now succeeds.",
          "verdict": "best",
          "outcome": "You can isolate a missing or incorrect DNS answer.",
          "explain": "The evidence now isolates name resolution from IP forwarding."
        }
      ]
    }
  },
  "trademark": "Illustrative network administration exercise. OpenCert Academy is not affiliated with any network equipment vendor."
}
```

The host uses its mask to decide whether a destination is local. For 192.168.40.12, it resolves the destination directly on the link. For 10.20.8.15, it selects the gateway and must resolve that gateway address to a local hardware address. The configured 192.168.41.1 does not belong to the laptop’s /24. This evidence is more specific than the user report that “the internet is down.” Once the first hop works, test a numeric remote address, then test a name. If the gateway responds but only one remote subnet fails, investigate routing or policy beyond the endpoint.

:::predict A laptop is 192.168.40.27/24 with gateway 192.168.41.1. It reaches 192.168.40.12 but not numeric destination 10.20.8.15. What should be corrected first?
Correct the gateway to the approved on-link address in the laptop subnet, then verify neighbor resolution and remote reachability. The current gateway is outside 192.168.40.0/24.
:::

:::warning Common pitfalls
- Leaving the gateway field blank during manual address setup.
- Copying a gateway IP from another subnet into the host triple.
- Blaming DNS when remote ping by number also fails.
- Using a mask that misclassifies near neighbour subnets as local.
- Assuming one gateway address can serve every VLAN subnet.
:::

:::exam-lens Exam focus
- Decide on link versus off link using mask arithmetic.
- State the gateway role and its usual plan position.
- Diagnose blank, wrong subnet and dead gateway patterns.
- Audit address, mask and gateway as one triple.
:::

## Summary

- Same subnet traffic goes direct by ARP.
- Remote traffic goes to the default gateway MAC.
- The gateway address must live inside the host subnet.
- Local works plus remote fails is the gateway accent.
- Verify the triple, then the first hop, then remote by number.
