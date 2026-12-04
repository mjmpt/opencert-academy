---
id: ccna-l-4.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.4]
lang: en
title: "Diagnosing DNS records: A, AAAA, CNAME, MX, NS and PTR"
summary: "What each DNS record type does, how resolution works, how lookups fail after a change, and how to test name resolution from Windows, macOS, Linux and IOS devices."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain Names: Implementation and Specification (IETF)"
    checked: 2026-11-25
    expect: ["MX", "PTR", "CNAME"]
  - url: https://www.rfc-editor.org/rfc/rfc3596
    title: "RFC 3596, DNS Extensions to Support IP Version 6 (IETF)"
    checked: 2026-11-25
    expect: ["AAAA"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A web shop moved to a new hosting provider on Saturday. On Monday the help desk has four tickets. Some customers still reach the old site. Customers on IPv6 networks cannot load the shop at all. Order confirmation emails sent to the shop's own mailbox stopped arriving. The firewall team says its logs show only IP addresses for the shop's servers, not names. The network engineer is asked to check each DNS record, find the faults, and write down what to change.

## What you need to know

### How resolution works

A client asks its configured **resolver** (often a local DNS server or the ISP's) for a name. If the resolver does not have the answer cached, it asks the root servers, then the servers for the top-level domain, then the **authoritative** servers for the zone, found through **NS** records. The answer comes back with a **TTL** (time to live) that says how long resolvers and clients may cache it. Caching makes DNS fast, and it is also why changes take time to be seen.

### Record types

| Record | Maps | Example |
|---|---|---|
| **A** | Name to IPv4 address | `shop.example. A 203.0.113.80` |
| **AAAA** | Name to IPv6 address | `shop.example. AAAA 2001:db8::80` |
| **CNAME** | Alias to another name (canonical name) | `www.shop.example. CNAME shop.example.` |
| **MX** | Mail servers for a domain, with a preference value | `shop.example. MX 10 mail.shop.example.` |
| **NS** | Authoritative name servers for a zone | `shop.example. NS ns1.provider.example.` |
| **PTR** | IP address to name (reverse lookup) | `80.113.0.203.in-addr.arpa. PTR shop.example.` |

### Rules that cause faults

- A **CNAME** cannot share a name with other records, so the zone apex (`shop.example`) cannot be a CNAME because it needs NS and SOA records.
- An **MX** record points to a **name**, never directly to an IP address, and that name needs its own A or AAAA record. A lower preference value is preferred.
- **PTR** records live in a reverse zone: `in-addr.arpa` for IPv4 (octets reversed) and `ip6.arpa` for IPv6 (nibbles reversed). The reverse zone is usually controlled by whoever owns the address block, such as the hosting provider.
- **NS** records must match at the parent zone (set at the registrar) and in the zone itself, or delegation breaks.

### Symptoms and likely causes

| Symptom | Likely cause |
|---|---|
| Some users reach the old server | Stale A record, or cached answers until the TTL expires |
| IPv6 users fail, IPv4 works | AAAA record still points to the old address |
| Email stops | MX points to a name with no address, or to the old host |
| Logs show only IPs | No PTR records for the new addresses |
| The whole domain fails | Wrong NS at the registrar, or a broken delegation |

### Tools

| Platform | Command |
|---|---|
| Windows | `nslookup`, `Resolve-DnsName`, `ipconfig /displaydns`, `ipconfig /flushdns` |
| macOS and Linux | `dig`, `host`, `nslookup` |
| Cisco IOS | `ip domain lookup`, `ip name-server`, then `ping name` or `traceroute name` |

### Recursive and authoritative answers

A resolver that answers from its cache gives a non-authoritative answer. The servers named in the zone's NS records give authoritative answers. `nslookup` prints "Non-authoritative answer" when the reply came from a cache, and `dig` shows the `aa` flag when the reply is authoritative. Comparing the two is the fastest way to tell whether a record is wrong at the source or only stale in a cache.

### Search domains

Clients often append a search domain to short names, so `fileserver` becomes `fileserver.corp.example`. A wrong or missing search suffix makes short names fail while full names work. On Windows, `ipconfig /all` shows the suffix list; on Linux it is in the resolver configuration.

## How it works in practice

### Checking each record

```text
$ dig shop.example A +short
198.51.100.40            <- old host

$ dig @ns1.newhost.example shop.example A +short
203.0.113.80             <- new host, authoritative answer

$ dig shop.example AAAA +short
2001:db8:old::40         <- old IPv6 address

$ dig shop.example MX +short
10 mail.oldhost.example.

$ dig -x 203.0.113.80 +short
                         <- empty: no PTR
```

The authoritative server has the new A record, but public resolvers still return the old one, and the TTL on the old record was 86,400 seconds (one day). The AAAA record was never updated. The MX still points to the old host's mail server, which was shut down. There is no PTR for the new address.

### The fixes

1. Update the AAAA record to the new IPv6 address.
2. Change the MX to `10 mail.shop.example.` and create an A record for `mail.shop.example`.
3. Ask the hosting provider to create PTR records for 203.0.113.80 and the IPv6 address.
4. Wait for the old A record's TTL to expire. For the next migration, lower the TTL to 300 seconds a day before the change.

### Testing from an IOS router

```text
Router(config)# ip domain lookup
Router(config)# ip name-server 10.0.0.53
Router# ping shop.example
Translating "shop.example"...domain server (10.0.0.53) [OK]
```

On routers that should not resolve names, `no ip domain lookup` stops the device from treating a mistyped command as a hostname and waiting for DNS. `ip host` creates a static name entry on the device itself.

### Clearing client caches

After the fix, help desk staff run `ipconfig /flushdns` on Windows clients that still reach the old site. Resolvers elsewhere update when their cached TTL runs out.

## Common pitfalls

- **Expecting changes to be visible at once.** Cached answers last until the TTL expires.
- **Updating A and forgetting AAAA.** IPv6 clients prefer AAAA when it exists.
- **Pointing MX at an IP address or a CNAME.** Point it at a name with an A or AAAA record.
- **Creating a CNAME at the zone apex.** It conflicts with NS and SOA.
- **Assuming you control reverse DNS.** PTR records belong to the address owner.

## Exam focus

- Match A, AAAA, CNAME, MX, NS and PTR to their purpose.
- Diagnose name resolution faults from symptoms such as stale answers or failing mail.
- Use nslookup, dig and IOS commands to test resolution.
- Explain TTL and caching and their effect during changes.
- Know that reverse lookups use in-addr.arpa and ip6.arpa.

## Summary

- A and AAAA map names to IPv4 and IPv6; CNAME creates an alias; MX names mail servers.
- NS records delegate a zone to its authoritative servers; PTR records map addresses back to names.
- TTL controls caching, so lower it before planned changes.
- MX targets must be names with address records; the apex cannot be a CNAME.
- Test from several resolvers and from the authoritative server to find where an answer is wrong.
