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
  "title": "Debug Top-Down Extended ACL Rules on Vlan20 (STUDENTS-IN)",
  "prompt": "Enable and disable ACEs in STUDENTS-IN so students can reach Internet HTTPS and DNS, are blocked from grades-srv (10.1.1.10), and are denied SSH by implicit deny.",
  "trademark": "Illustrative Cisco IOS XE IPv4 ACL evaluation exercise. Cisco, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with Cisco Systems, Inc.",
  "rules": [
    { "id": "seq10-deny-grades", "effect": "DENY", "subject": "students-vlan20", "action": "tcp_443", "resource": "grades-srv", "enabled": false },
    { "id": "seq20-permit-https-any", "effect": "ALLOW", "subject": "students-vlan20", "action": "tcp_443", "resource": "internet-web", "enabled": true },
    { "id": "seq25-bad-permit-grades", "effect": "ALLOW", "subject": "students-vlan20", "action": "tcp_443", "resource": "grades-srv", "enabled": true },
    { "id": "seq40-permit-dns", "effect": "ALLOW", "subject": "students-vlan20", "action": "udp_53", "resource": "dns-srv", "enabled": false },
    { "id": "seq99-bad-permit-ssh", "effect": "ALLOW", "subject": "students-vlan20", "action": "tcp_22", "resource": "core-router", "enabled": true }
  ],
  "requests": [
    { "label": "Student -> Grades Server (10.1.1.10) TCP 443", "subject": "students-vlan20", "action": "tcp_443", "resource": "grades-srv", "expect": "DENY", "explain": "Enable seq10-deny-grades (and remove seq25-bad-permit-grades) so specific deny comes BEFORE broad HTTPS permits." },
    { "label": "Student -> Internet Web Server TCP 443", "subject": "students-vlan20", "action": "tcp_443", "resource": "internet-web", "expect": "ALLOW", "explain": "seq20-permit-https-any allows normal HTTPS web browsing." },
    { "label": "Student -> Campus DNS Server UDP 53", "subject": "students-vlan20", "action": "udp_53", "resource": "dns-srv", "expect": "ALLOW", "explain": "Enable seq40-permit-dns; forgetting UDP 53 breaks browsing even when TCP 80/443 are permitted." },
    { "label": "Student -> Core Router TCP 22 (SSH)", "subject": "students-vlan20", "action": "tcp_22", "resource": "core-router", "expect": "DENY", "explain": "Disable seq99-bad-permit-ssh so the invisible implicit deny any blocks student SSH attempts." }
  ]
}
```

## Production IOS XE ACL configurations and hit-counter proof

```text
! Extended Named ACL applied INBOUND on student SVI Vlan20 (close to source)
ip access-list extended STUDENTS-IN
 remark Block grades server BEFORE broad web permits
 10 deny   ip  192.168.20.0 0.0.0.255 host 10.1.1.10
 15 permit icmp 192.168.20.0 0.0.0.255 any echo
 20 permit tcp 192.168.20.0 0.0.0.255 any eq 80
 30 permit tcp 192.168.20.0 0.0.0.255 any eq 443
 40 permit udp 192.168.20.0 0.0.0.255 any eq 53
interface Vlan20
 ip access-group STUDENTS-IN in

! Standard ACL restricting router SSH management on VTY lines (uses access-class!)
access-list 10 remark IT Admin subnet only
access-list 10 permit 192.168.99.0 0.0.0.255
line vty 0 15
 access-class 10 in
 transport input ssh
```

Verify active placement (`show ip interface Vlan20 | include access list`) and live hit counters (`show access-lists STUDENTS-IN`):

```text
School-R1# show access-lists STUDENTS-IN
Extended IP access list STUDENTS-IN
    10 deny ip 192.168.20.0 0.0.0.255 host 10.1.1.10 (12 matches)
    20 permit tcp 192.168.20.0 0.0.0.255 any eq www (1830 matches)
    30 permit tcp 192.168.20.0 0.0.0.255 any eq 443 (25410 matches)
    40 permit udp 192.168.20.0 0.0.0.255 any eq domain (9102 matches)
```

Notice that referencing a **non-existent** ACL name on an interface (`ip access-group TYPO-IN in`) **permits all traffic silently** on IOS XE rather than denying it, making `show ip interface` verification essential.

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
