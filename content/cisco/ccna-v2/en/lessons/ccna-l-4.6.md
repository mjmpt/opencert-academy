---
id: ccna-l-4.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.6]
lang: en
title: "IPv4 access control lists: standard, extended, numbered and named"
summary: "How ACLs match traffic with wildcard masks, the difference between standard and extended ACLs, where to place each type, the implicit deny, and how to read, edit and apply them on interfaces and VTY lines."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Internet Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-25
    expect: ["Transmission Control Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A school's network team gets a ticket from the head of IT after an incident in which a student accessed the grades server. The rules are now written down. Students on 192.168.20.0/24 may browse the web but must never reach the grades server at 10.1.1.10. Staff on 192.168.10.0/24 may reach everything. Only the IT subnet 192.168.99.0/24 may open SSH sessions to the routers. You must write the ACLs, choose where to apply them, and prove with counters that they work, without breaking DNS for the students.

## What you need to know

### What an ACL is

An **access control list (ACL)** is an ordered list of permit and deny statements. Each statement is an **access control entry (ACE)**. Routers use ACLs to filter traffic on interfaces, to restrict management access, and to select traffic for other features such as NAT.

### How matching works

- ACEs are checked **from top to bottom**. The **first match** decides, and no further lines are checked.
- Every ACL ends with an invisible **implicit deny any**. Traffic that matches no line is dropped.
- An ACL with only deny lines blocks everything, because the implicit deny catches the rest.
- An ACL is applied to an interface in one direction: `ip access-group NAME in` or `out`. Each interface can have one IPv4 ACL per direction.
- An ACL that is referenced but does not exist permits all traffic on most IOS versions, which hides mistakes.

### Wildcard masks

ACLs match address ranges with **wildcard masks**, the inverse of a subnet mask: a 0 bit means "must match", a 1 bit means "ignore".

| Range | Address and wildcard | Keyword form |
|---|---|---|
| 192.168.20.0/24 | `192.168.20.0 0.0.0.255` | |
| 10.1.1.0/26 | `10.1.1.0 0.0.0.63` | |
| One host 10.1.1.10 | `10.1.1.10 0.0.0.0` | `host 10.1.1.10` |
| All addresses | `0.0.0.0 255.255.255.255` | `any` |

To get the wildcard for a subnet mask, subtract each octet from 255: 255.255.255.192 becomes 0.0.0.63.

### Standard and extended ACLs

| | Standard | Extended |
|---|---|---|
| Matches | Source address only | Protocol, source, destination, ports, and more |
| Numbered ranges | 1 to 99, 1300 to 1999 | 100 to 199, 2000 to 2699 |
| Placement | **Close to the destination** | **Close to the source** |
| Typical use | VTY access, NAT and routing filters | Interface traffic filtering |

A standard ACL near the source would block that source from everywhere, because it cannot look at the destination. An extended ACL near the source drops unwanted traffic before it crosses the network.

### Numbered and named ACLs

Numbered ACLs are created with `access-list 101 ...` in global configuration. **Named ACLs** use `ip access-list standard NAME` or `ip access-list extended NAME` and have their own configuration mode. Named ACLs are easier to read and to edit: each line has a **sequence number** (10, 20, 30 by default), so you can insert a line between two others or delete one line without rewriting the list. `remark` lines document the purpose of each entry.

### Extended ACE syntax

```text
permit|deny protocol source wildcard [operator port] destination wildcard [operator port]
```

Protocols include `ip`, `tcp`, `udp` and `icmp`. Operators include `eq`, `gt`, `lt`, `neq` and `range`. Ports can be numbers or names such as `www` or `domain`.

## How it works in practice

### The student ACL

The students' gateway is the switch virtual interface for VLAN 20. Applying an extended ACL inbound there filters traffic as it enters the routed network, close to the source.

```text
ip access-list extended STUDENTS-IN
 remark Block the grades server
 10 deny   ip 192.168.20.0 0.0.0.255 host 10.1.1.10
 remark Web browsing
 20 permit tcp 192.168.20.0 0.0.0.255 any eq 80
 30 permit tcp 192.168.20.0 0.0.0.255 any eq 443
 remark Name resolution
 40 permit udp 192.168.20.0 0.0.0.255 any eq 53
interface Vlan20
 ip access-group STUDENTS-IN in
```

Order matters: if the permit for port 443 came first, and the grades server listened on 443, students could reach it. Line 10 must stay above the permits. Without line 40, students could not resolve names and browsing would fail. Staff traffic is not affected, because the ACL sits only on VLAN 20.

### Restricting SSH to the routers

```text
access-list 10 remark IT subnet only
access-list 10 permit 192.168.99.0 0.0.0.255
line vty 0 15
 access-class 10 in
 transport input ssh
```

A standard ACL fits here: the router only needs to check the source, and the destination is the router itself. `access-class` applies it to the VTY lines.

### Editing without rewriting

A week later, students need ping for a lab. The team inserts a line:

```text
ip access-list extended STUDENTS-IN
 15 permit icmp 192.168.20.0 0.0.0.255 any echo
```

`no 30` would remove line 30. `ip access-list resequence STUDENTS-IN 10 10` renumbers the lines after many edits.

### Proving it works

```text
School-R1# show access-lists STUDENTS-IN
Extended IP access list STUDENTS-IN
    10 deny ip 192.168.20.0 0.0.0.255 host 10.1.1.10 (12 matches)
    15 permit icmp 192.168.20.0 0.0.0.255 any echo (40 matches)
    20 permit tcp 192.168.20.0 0.0.0.255 any eq www (1830 matches)
    30 permit tcp 192.168.20.0 0.0.0.255 any eq 443 (25410 matches)
    40 permit udp 192.168.20.0 0.0.0.255 any eq domain (9102 matches)

School-R1# show ip interface Vlan20 | include access list
  Outgoing access list is not set
  Inbound  access list is STUDENTS-IN
```

The 12 matches on line 10 show blocked attempts to the grades server. The counters go in the ticket as evidence.

## Common pitfalls

- **Forgetting the implicit deny.** A list of denies with no permit blocks everything.
- **Wrong order.** A broad permit above a specific deny makes the deny useless.
- **Wrong wildcard**, for example 0.0.0.255 when the subnet is a /26.
- **Standard ACL placed near the source**, which blocks the source from all destinations.
- **Using `ip access-group` on VTY lines.** VTY lines use `access-class`.

## Exam focus

- Write standard and extended ACEs with correct wildcard masks.
- Predict the result of an ACL using top-down, first-match logic and the implicit deny.
- Choose placement: standard near the destination, extended near the source.
- Configure numbered and named ACLs, edit named ACLs by sequence number.
- Apply ACLs to interfaces with `ip access-group` and to VTY lines with `access-class`.

## Summary

- ACLs are checked top to bottom; the first match wins, and an implicit deny ends every list.
- Wildcard masks use 0 for bits that must match and 1 for bits to ignore.
- Standard ACLs match only the source; extended ACLs match protocol, addresses and ports.
- Named ACLs with sequence numbers are easier to edit and document.
- Hit counters in `show access-lists` prove which lines match.
