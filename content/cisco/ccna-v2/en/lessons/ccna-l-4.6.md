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
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/c9000/security/acls/acls-configuration-guide/access-control-lists.html
    title: "Cisco IOS XE ACL configuration guide and named extended IPv4 examples"
    checked: 2026-12-23
    expect: ["implicit deny", "ip access-list extended", "ip access-group"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Campus Security Ticket: Isolating the Grades Server Without Breaking Student Web & DNS
After a student reaches the internal grades server (`10.1.1.10`), IT mandates strict filtering: students (`192.168.20.0/24`) may browse HTTP/HTTPS and resolve DNS, must **never** reach `10.1.1.10`, staff (`192.168.10.0/24`) keep unrestricted access, and only IT admins (`192.168.99.0/24`) may SSH into routers. Getting IPv4 ACLs right comes down to **wildcard math**, **top-down first-match ordering**, **the invisible implicit `deny any`**, and **exact placement**.
:::

## Standard vs Extended ACLs, wildcards, and placement rules

An **Access Control List (ACL)** evaluates Access Control Entries (**ACEs**) strictly **top to bottom**: the **first matching ACE decides** (all later lines are skipped), and every ACL ends with an invisible **implicit `deny any`** (so an ACL containing only `deny` lines blocks 100% of traffic). Each interface holds at most **one IPv4 ACL per direction** (`ip access-group <name> in` or `out`).

| Characteristic | Standard ACL | Extended ACL |
|---|---|---|
| **Matches on** | **Source IP only** | **Protocol, Source IP/port, Destination IP/port**, ICMP type |
| **Numbered ranges** | `1..99`, `1300..1999` | `100..199`, `2000..2699` |
| **Recommended placement** | **Close to destination** (avoids over-blocking source everywhere) | **Close to source** (drops unwanted traffic before traversing the core) |
| **Best use cases** | VTY SSH control (`access-class`), NAT matching, route filters | Granular L3/L4 interface traffic filtering (`ip access-group`) |

### Wildcard mask calculation (`255.255.255.255` minus subnet mask)

In a wildcard mask, **`0` = bit must match** and **`1` = ignore bit**:

| Prefix / Target | Subnet Mask | Wildcard Mask | IOS Shortcut |
|---|---|---|---|
| `192.168.20.0/24` | `255.255.255.0` | **`0.0.0.255`** | n/a (write mask) |
| `10.1.1.0/26` | `255.255.255.192` | **`0.0.0.63`** | n/a (write mask) |
| Single host `10.1.1.10/32` | `255.255.255.255` | `0.0.0.0` | **`host 10.1.1.10`** |
| All IPv4 addresses | `0.0.0.0` | `255.255.255.255` | **`any`** |

Prefer **Named ACLs** (`ip access-list extended STUDENTS-IN`): they self-document with `remark` statements and assign automatic **sequence numbers** (`10, 20, 30...`) so you can insert (`15 permit icmp ...`), delete (`no 30`), or `ip access-list resequence` individual lines without deleting and rebuilding the whole ACL.

## Interactive ACL policy lab: tune `STUDENTS-IN` so all four student traffic checks pass

Toggle the ACEs in `STUDENTS-IN` below to enforce top-down first-match evaluation: block `grades-srv` (`10.1.1.10`), allow Web (`tcp_443`) and DNS (`udp_53`), and let the invisible **implicit deny any** drop unauthorized SSH (`tcp_22`):

```oca-lab
{
  "id": "ccna-l-4-6-acl-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Debug Top-Down Extended ACL Rules on Vlan20 (STUDENTS-IN)",
  "prompt": "Enable and disable ACEs in STUDENTS-IN so students can reach Internet HTTPS and DNS, are blocked from grades-srv (10.1.1.10), and are denied SSH by implicit deny.",
  "trademark": "Illustrative Cisco IOS XE IPv4 ACL evaluation exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with Cisco Systems, Inc.",
  "rules": [
    { "id": "seq10-deny-grades", "effect": "DENY", "subject": "students-vlan20", "action": "*", "resource": "grades-srv", "enabled": false },
    { "id": "seq30-permit-https-any", "effect": "ALLOW", "subject": "students-vlan20", "action": "tcp_443", "resource": "*", "enabled": true },
    { "id": "seq35-late-deny-grades", "effect": "DENY", "subject": "students-vlan20", "action": "*", "resource": "grades-srv", "enabled": true },
    { "id": "seq40-permit-dns", "effect": "ALLOW", "subject": "students-vlan20", "action": "udp_53", "resource": "dns-srv", "enabled": false },
    { "id": "seq99-bad-permit-ssh", "effect": "ALLOW", "subject": "students-vlan20", "action": "tcp_22", "resource": "core-router", "enabled": true }
  ],
  "requests": [
    { "label": "Student -> Grades Server (10.1.1.10) TCP 443", "subject": "students-vlan20", "action": "tcp_443", "resource": "grades-srv", "expect": "DENY", "explain": "Enable seq10-deny-grades so the specific deny matches before seq30. With only seq35 active, seq30 permits this request first." },
    { "label": "Student -> Internet Web Server TCP 443", "subject": "students-vlan20", "action": "tcp_443", "resource": "internet-web", "expect": "ALLOW", "explain": "seq30-permit-https-any allows HTTPS when an earlier rule does not match." },
    { "label": "Student -> Campus DNS Server UDP 53", "subject": "students-vlan20", "action": "udp_53", "resource": "dns-srv", "expect": "ALLOW", "explain": "Enable seq40-permit-dns; forgetting UDP 53 breaks browsing even when TCP 80/443 are permitted." },
    { "label": "Student -> Core Router TCP 22 (SSH)", "subject": "students-vlan20", "action": "tcp_22", "resource": "core-router", "expect": "DENY", "explain": "Disable seq99-bad-permit-ssh so the invisible implicit deny any blocks student SSH attempts." }
  ]
}
```

## Adapt the IOS XE named ACL example

Cisco's [IOS XE ACL configuration guide](https://www.cisco.com/c/en/us/td/docs/switches/lan/c9000/security/acls/acls-configuration-guide/access-control-lists.html) shows how to enter an extended list by name and attach it with `ip access-group`. The lab uses the same first-match decision process on a small set of requests. The router configuration below adapts the syntax to the campus VLANs. It includes HTTP, a DNS resolver destination and a separate management policy for the VTY lines.

```text
! Extended Named ACL applied INBOUND on student SVI Vlan20 (close to source)
ip access-list extended STUDENTS-IN
 remark Block grades server BEFORE broad web permits
 10 deny   ip  192.168.20.0 0.0.0.255 host 10.1.1.10
 20 permit tcp 192.168.20.0 0.0.0.255 any eq 80
 30 permit tcp 192.168.20.0 0.0.0.255 any eq 443
 40 permit udp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq 53
 45 permit tcp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq 53
interface Vlan20
 ip access-group STUDENTS-IN in

! Standard ACL restricting router SSH management on VTY lines (uses access-class!)
access-list 10 remark IT Admin subnet only
access-list 10 permit 192.168.99.0 0.0.0.255
line vty 0 15
 access-class 10 in
 transport input ssh
```

Verify active placement with `show ip interface Vlan20 | include access list`. Run `show access-lists STUDENTS-IN` to check the IPv4 rules and their counters. This is illustrative output from the campus example:

```text
School-R1# show access-lists STUDENTS-IN
Extended IP access list STUDENTS-IN
    10 deny ip 192.168.20.0 0.0.0.255 host 10.1.1.10 (12 matches)
    20 permit tcp 192.168.20.0 0.0.0.255 any eq www (1830 matches)
    30 permit tcp 192.168.20.0 0.0.0.255 any eq 443 (25410 matches)
    40 permit udp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq domain (9102 matches)
    45 permit tcp 192.168.20.0 0.0.0.255 host 10.1.1.53 eq domain (45 matches)
```

Create the complete list before applying it. Cisco documents that assigning a nonexistent ACL and then adding its first entry can put that entry and the implicit deny into effect immediately. Build and review the list before attaching it to avoid cutting off traffic during a change.

## Collect evidence from the source VLAN

Choose a test workstation on Vlan20 and an approved endpoint for each expected outcome. Record the counters before any tests. Make an HTTPS request to the grades server from the student segment. The deny entry should increment. Make an HTTPS request to a permitted test endpoint and check that the web permit increments. A failed browser request alone is ambiguous. A service can be unavailable even when the network allows its traffic. A matching hit counter helps distinguish this ACL decision from application, DNS or routing failures.

Exercise the approved DNS resolver on UDP and TCP. A client can retry over TCP when the UDP response is truncated, so allowing UDP alone can leave a case intermittent. The lab tests a single UDP request to keep the rule-order exercise short. The device example includes both. Test the managed router's SSH policy from a student workstation and from a separate admin workstation on `192.168.99.0/24`. The VTY policy protects remote access to the router itself. The interface ACL applies to the packets that enter Vlan20 at the routed interface.

An IPv4 ACL does not establish an IPv6 policy. If the student network runs both families, check the equivalent IPv6 policy independently (`ipv6 access-list` and `ipv6 traffic-filter`). Keep a working management session or console during the change. Verify the list name and direction before committing the change to startup configuration. Save the verified config and the counter observations in the change ticket so a second operator can reproduce the tests.

## Safe sequence editing, return traffic (`established`), and exam differentiation

Standard IOS XE ACLs are **stateless**: they evaluate every packet independently rather than tracking a session table like a next-generation firewall. Notice how `STUDENTS-IN` sits **inbound** on `Vlan20`: it inspects outgoing student requests (`192.168.20.x -> Internet:443`). Because no outbound ACL is placed on `Vlan20`, return packets from Internet web servers (`source port 443 -> 192.168.20.x:ephemeral`) re-enter `Vlan20` toward student PCs unobstructed. If security policy ever forces an **inbound ACL on an external/WAN interface** to allow return TCP replies for internally initiated connections while blocking unsolicited inbound TCP SYNs, add the **`established`** keyword (e.g., `permit tcp any 192.168.20.0 0.0.0.255 established`), which matches TCP packets carrying the **`ACK` or `RST`** bit set.

When maintaining live named ACLs during a change window, never remove the whole list while `ip access-group` stays bound or type `no ip access-list extended STUDENTS-IN` while traffic relies on it. Instead, edit individual numbered ACEs inside `ip access-list extended STUDENTS-IN` (`15 deny ...`, `no 35`) and tidy spacing later with **`ip access-list resequence STUDENTS-IN 10 10`**.

- **Exam-option differentiation**: **Standard ACLs (`1..99`, `1300..1999`)** match **source IP only** and go **close to destination** (or on `line vty` with **`access-class`**); **Extended ACLs (`100..199`, `2000..2699`, named)** match protocol + source/destination IPs and L4 ports and go **close to source** with **`ip access-group`**. If an option applies `ip access-group` under `line vty 0 15`, reject it immediately.

:::predict Predict the outcome before checking:
An extended ACL contains:
`10 permit tcp 192.168.20.0 0.0.0.255 any eq 443`
`20 deny ip 192.168.20.0 0.0.0.255 host 10.1.1.10`
A student opens `https://10.1.1.10` (TCP 443). Is the packet permitted or denied?
**Permitted.** Because ACLs evaluate strictly **top to bottom and stop at the first match**, line `10` matches `any eq 443` immediately and line `20` is **never evaluated**. Always place more specific `deny` statements **above** broader `permit` statements.
:::

:::warning Common IPv4 ACL pitfalls on CCNA 200-301 v2.0
- **Forgetting the invisible implicit `deny any`**: adding only `10 deny host 10.1.1.10` without a trailing `permit` drops 100% of student traffic.
- **Placing a broad `permit` above a specific `deny`**: first-match logic bypasses the `deny` completely.
- **Typing `ip access-group 10 in` on `line vty 0 15`**: interfaces use **`ip access-group`**, whereas VTY lines strictly require **`access-class 10 in`**.
- **Placing a Standard ACL close to the source**: because standard ACLs match source IP only, placing one inbound on `Vlan20` blocks students from every destination, not just `10.1.1.10`.
- **Entering a subnet mask instead of a wildcard mask (`255.255.255.192` instead of `0.0.0.63`)**: flips match/ignore bits completely.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.6 IPv4 ACL checklist
- Compute wildcard masks rapidly (`0` = match, `1` = ignore; `host` = `0.0.0.0`, `any` = `255.255.255.255`) and write standard (`1..99`) and extended (`100..199`, named) ACEs.
- Trace packets using top-down first-match evaluation + implicit `deny any`, and select optimal placement (Extended near source, Standard near destination).
- Edit named ACLs cleanly via sequence numbers (`15`, `no 30`, `resequence`), apply via `ip access-group` (interfaces) and `access-class` (VTY), and verify via `show access-lists` and `show ip interface`.
:::
