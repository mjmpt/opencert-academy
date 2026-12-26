---
id: ccst-l-2.2b
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-2.2]
lang: en
title: "Subnetting workshop: sizing, splitting, and verifying"
summary: "Practice subnet sizing, splitting, variable length assignments, and verification for IPv4 networks without a calculator."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Windows Commands)"
    checked: 2026-12-09
    expect: ["subnet mask", "default gateway", "Dynamic Host Configuration Protocol (DHCP)"]
  - url: https://www.rfc-editor.org/rfc/rfc1918.txt
    title: "Address Allocation for Private Internets (RFC 1918)"
    checked: 2026-12-09
    expect: ["private address space"]
  - url: https://man7.org/linux/man-pages/man8/ip-address.8.html
    title: "ip-address(8) Linux manual page"
    checked: 2026-12-09
    expect: ["protocol address management", "ip address command"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A four branch firm needs address plans before routers arrive. Head office needs 180 hosts. Each branch needs 50 hosts. Printers need stable ranges. Router links need tiny subnets. The design meeting produces one whiteboard of numbers and three opinions about every boundary. A methodical workshop settles the argument with block sizes, host counts, and written network tables. Exam subnetting items are the same workshop compressed into single questions. Fluency comes from repeating one verified procedure until boundaries become visible at a glance.
:::

## What you need to know

### Sizing subnets from host requirements

Start from the largest requirement. Need 180 usable hosts plus gateway and infrastructure headroom. Add network and broadcast to the count mentally: 182 addresses minimum. Seven host bits give 128 total addresses, too few. Eight host bits give 256 total and 254 usable, written /24. Head office therefore takes a /24. Each branch needs 50 usable hosts. Six host bits give 64 total and 62 usable, written /26. A /27 gives only 30 usable and fails the requirement despite looking close on paper. Router links need 2 usable hosts. Two host bits give 4 total and 2 usable, written /30, unless a vendor standard reserves /31 point to point links by design agreement.

Growth headroom belongs in the requirement. A branch at 50 hosts today that hires aggressively may outgrow a /26 within a year, forcing renumbering during expansion pain. Experienced designers ask about staffing plans and add a size step where address space is plentiful. Private space is abundant in RFC 1918 blocks, so wasting a /24 block on a growing branch is cheaper than renumbering during growth. Public space scarcity reverses the calculus. State assumptions in the plan so future staff can audit intent.

Address block allocation from a parent network must respect boundaries. From 192.168.0.0/22, which spans four /24 sized blocks in the third octet from mask 255.255.252.0, allocate 192.168.0.0/24 to head office, 192.168.1.0/26 and sibling /26 blocks to branches, and reserve remaining space for growth and links. Overlapping allocations are design errors that later become routing incidents. A written allocation table with parent, prefix, network, broadcast, usable range, gateway, and purpose prevents overlap arguments.

### Splitting and variable length design

Splitting one network into equal children borrows host bits for subnetting. Splitting 192.168.10.0/24 into four /26 networks uses two borrowed bits and yields .0, .64, .128, and .192 networks of 62 usable hosts each. Splitting into eight /27 networks uses three borrowed bits. Exam questions state the child count or child size and expect borrowed bit arithmetic plus boundary listing. Unequal children need variable length subnet masking, where larger subnets are allocated first at aligned boundaries and smaller subnets fill remaining gaps without overlap.

VLSM allocation order matters. Allocate largest requirement first. Place each block at the next aligned boundary for its size. Record broadcast addresses to prove gaps. Example from 10.20.0.0/24: sales needs 100 hosts and takes 10.20.0.0/25 with usable .1 to .126. Support needs 50 hosts and takes 10.20.0.128/26 with usable .129 to .190. A printer group needs 20 hosts and takes 10.20.0.192/27 with usable .193 to .222. A router link takes 10.20.0.224/30 with usable .225 and .226. Remaining space .228 to .255 stays reserved. Every boundary aligns to its block size, which verifies the plan visually.

Supernetting or aggregation travels in the opposite direction. Adjacent equal aligned blocks can summarise into a larger prefix for routing tables, such as four /26 branch networks inside one /24 summary toward head office. Summaries must cover every child and no foreign space, or traffic for unrelated addresses follows the summary into a black hole. Interior designs summarise at site boundaries. Exterior advertisements summarise at provider edges under addressing policy. Entry level items mostly test recognition that summaries need aligned complete blocks.

### Verification drills that catch boundary errors

Verify every allocation with four checks. Network address equals host bits zero. Broadcast address equals host bits one. First usable follows network by one. Last usable precedes broadcast by one. Check alignment by dividing the variable octet value by block size and confirming an integer quotient. Check overlap by sorting networks numerically and confirming each broadcast ends before the next network begins. Check gateway addresses sit inside usable ranges. Check DHCP pools exclude network devices and reserved infrastructure blocks.

Drill patterns build speed. Convert mask to prefix by counting 1 bits across octets. Convert prefix to host count by subtracting from 32. Compute block size as 256 minus the interesting octet mask. List networks in a range by stepping block size. Decide local versus remote for address pairs by masking both addresses and comparing network results. Each drill answers a family of exam stems. Worked examples in tickets build the same reflexes under real pressure.

Documentation is the deliverable of the workshop. Publish one table per site with parent block, allocations, gateways, DHCP ranges, reservations, and growth reserves. Mark planned blocks as reserved so future improvisation does not collide. Review the table after every change. Most production addressing incidents trace to undocumented allocations that looked reasonable locally. The workshop habit of writing boundaries down converts subnetting from exam trickery into operational safety.

## How it works in practice

Design the firm plan in text. Parent block 192.168.0.0/22 serves all sites. Verify each allocation by alignment and usable ranges.

```
Allocation table
Head office 180 hosts: 192.168.0.0/24 gateway .1 usable .1 to .254
Branch A 50 hosts: 192.168.1.0/26 gateway .1 usable .1 to .62
Branch B 50 hosts: 192.168.1.64/26 gateway .65 usable .65 to .126
Branch C growth reserve: 192.168.1.128/26 plus 192.168.1.192/26
Router links from 192.168.2.0/30 blocks stepping by 4
```

Head office /24 satisfies 180 hosts with growth room. Branch /26 blocks satisfy 50 hosts with 62 usable each. Third octet value 1 splits by block size 64 into .0, .64, .128, and .192 networks, all aligned. Router /30 blocks step by four inside the third site block. Overlap checks pass because sorted broadcasts precede following networks. The parent /22 boundary at third octet multiples of four contains every allocation. One table answers sizing, splitting, and verification in a single artefact.

| Requirement | Prefix choice | Total and usable | Boundary rule |
| --- | --- | --- | --- |
| 180 hosts | /24 | 256 total, 254 usable | Third octet steps by 1 |
| 50 hosts | /26 | 64 total, 62 usable | Last octet steps by 64 |
| 20 hosts | /27 | 32 total, 30 usable | Last octet steps by 32 |
| 2 hosts router link | /30 | 4 total, 2 usable | Last octet steps by 4 |

:::predict Evidence: head office needs 180 hosts and each branch needs 50; the proposed branch block is /27. Does that allocation meet the stated need?
A /27 has 32 total addresses and 30 ordinarily usable, so it cannot serve 50 hosts. Assign each branch at least a /26, which has 64 total and 62 usable addresses, then record the network boundary, gateway reservation, and DHCP range. Keep the larger head office allocation separate and check every child block against the parent range for overlap before routers are configured.
:::
```oca-lab
{
  "id": "ccst-22b-branch-plan-v1",
  "type": "branch",
  "title": "Size and place the branch subnet",
  "start": "size",
  "nodes": {
    "size": {
      "prompt": "A branch must support 50 hosts. Which prefix should the address plan reserve?",
      "choices": [
        {
          "label": "Reserve a /27 with 30 usable addresses.",
          "verdict": "avoid",
          "outcome": "The branch cannot address all required hosts.",
          "explain": "A /27 provides fewer than the 50 usable addresses requested."
        },
        {
          "label": "Reserve a /26 with 62 usable addresses.",
          "verdict": "best",
          "outcome": "The stated host requirement fits with room for the gateway.",
          "explain": "A /26 has 64 total addresses and 62 ordinarily usable.",
          "next": "boundary"
        }
      ]
    },
    "boundary": {
      "prompt": "The parent is 192.168.0.0/22 and an unused aligned /26 is available at 192.168.1.64. What should the technician verify before recording it?",
      "choices": [
        {
          "label": "Reuse the head office network because both sites belong to one company.",
          "verdict": "avoid",
          "outcome": "The sites have duplicate network space.",
          "explain": "Separate routed sites need non-overlapping subnet allocations."
        },
        {
          "label": "Check the block is inside the parent and does not overlap another allocation.",
          "verdict": "best",
          "outcome": "The branch receives a distinct subnet in the approved range.",
          "explain": "A written boundary and overlap check prevents conflicting assignments."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Sizing from total addresses while forgetting network and broadcast subtraction.
- Placing a /26 block at an unaligned offset such as .32 inside its parent.
- Allocating the same range twice to two departments.
- Reserving no growth space and renumbering during expansion.
- Letting DHCP pools include gateway and infrastructure addresses.
:::

:::exam-lens Exam focus
- Usable hosts equal two to the host bits minus two.
- Block size equals 256 minus the interesting mask octet.
- Allocate largest blocks first in VLSM designs.
- Boundaries must align to block size multiples.
- Summaries need complete aligned sibling blocks.
:::

## Summary

- Written allocation tables prevent overlap incidents.
- Headroom assumptions belong in the plan.
- Alignment checks verify boundaries visually.
- Parent prefix containment audits every child.
- DHCP exclusions protect fixed infrastructure.
