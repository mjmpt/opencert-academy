---
id: aplus-l-1-2.6
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.6]
lang: en
title: "Network configuration concepts: IPv4, IPv6, DNS records, DHCP and VLANs"
summary: "How IP addressing works for both IPv4 and IPv6, what APIPA and link-local addresses tell you, which DNS records matter for mail and websites, how DHCP options and reservations work, and what VLANs and VPNs do."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291 IP Version 6 Addressing Architecture"
    checked: 2026-11-24
    expect: ["ipv6"]
  - url: https://www.rfc-editor.org/rfc/rfc1034
    title: "RFC 1034 Domain Names: Concepts and Facilities"
    checked: 2026-11-24
    expect: ["domain"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131 Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A marketing agency reports three problems after its IT contractor left. One PC shows an address of 169.254.12.44 and has no internet. Customer emails sent from the new domain land in spam folders. And the web team wants the new website reachable at both "agency.example" and "www.agency.example". Each problem comes from a different configuration concept: IP addressing, DNS records or DHCP.
:::

## What you need to know

### IPv4 addressing

An IPv4 address is 32 bits, written as four decimal numbers (192.168.20.15). The **subnet mask** (255.255.255.0, or /24 in CIDR notation) splits it into a network part and a host part. Hosts on the same subnet talk directly; to reach other networks they send traffic to the **default gateway**, the router's address on their subnet.

Address types:

- **Private** (RFC 1918): 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16. Not routed on the internet.
- **Public**: globally unique, assigned by the ISP.
- **Loopback**: 127.0.0.1, the host itself.
- **APIPA** (automatic private IP addressing): 169.254.0.0/16. Windows assigns one when it cannot reach a DHCP server. An APIPA address almost always means "DHCP failed".

### IPv6 addressing

IPv6 addresses are 128 bits, written in hexadecimal groups: 2001:db8:acad:1::15. Leading zeros in a group may be dropped, and one run of zero groups may be replaced by `::`. Types:

- **Global unicast** (2000::/3): public, routable.
- **Link-local** (fe80::/10): created automatically on every interface; only valid on the local link.
- **Unique local** (fc00::/7): private, similar in purpose to RFC 1918.
- **Loopback**: ::1.

Clients can configure IPv6 with **SLAAC** (stateless address autoconfiguration, from router advertisements) or **DHCPv6**. A host can run IPv4 and IPv6 at the same time (**dual stack**).

### Static versus dynamic addressing

Servers, printers and network devices usually need **static** addresses or **DHCP reservations** so that others can find them. Client PCs and phones use **dynamic** addresses from DHCP. A static address must be outside the DHCP scope or excluded from it.

### DHCP details

DHCP clients and servers exchange **Discover, Offer, Request, Acknowledge (DORA)**. The server gives a **lease** with a duration; clients renew at about half the lease time. Configuration includes:

- **Scope**: the range of addresses offered.
- **Exclusions**: addresses inside the range never offered.
- **Reservations**: fixed address for a given MAC address.
- **Options**: default gateway (router), DNS servers, domain name, and others.

If clients are on a different subnet from the DHCP server, the router needs a **DHCP relay** (IP helper) to forward requests.

### DNS records

| Record | Purpose | Example |
|---|---|---|
| A | Name to IPv4 address | agency.example -> 203.0.113.10 |
| AAAA | Name to IPv6 address | agency.example -> 2001:db8::10 |
| CNAME | Alias to another name | www -> agency.example |
| MX | Mail server for the domain | agency.example -> mail.provider.example |
| TXT | Free text, used for verification and mail security | SPF, DKIM, DMARC |

Mail security uses TXT records:

- **SPF** lists the servers allowed to send mail for the domain.
- **DKIM** publishes a public key so receivers can verify signed mail.
- **DMARC** tells receivers what to do when SPF or DKIM checks fail, and where to send reports.

Missing SPF, DKIM or DMARC is a common reason legitimate mail lands in spam.

### VLANs and VPNs

A **VLAN** splits one physical switch into separate logical networks (broadcast domains), each with its own subnet. A **VPN** creates an encrypted tunnel over the internet, either from a remote user to the office (remote access) or between two sites (site-to-site).

### Subnetting in practice

A /24 network (255.255.255.0) has 256 addresses, of which 254 are usable for hosts, because the first is the network address and the last is the broadcast address. A /25 splits it into two subnets of 126 usable hosts each, and a /26 into four subnets of 62. Small offices rarely need more than a /24 per VLAN, but you should be able to read a mask and say whether two hosts are on the same subnet. For example, 192.168.20.15/24 and 192.168.20.200/24 are on the same subnet, while 192.168.20.15/25 and 192.168.20.200/25 are not, because the /25 boundary falls at .128. When two hosts that should talk directly cannot, a wrong subnet mask on one of them is a common cause. The mask decides whether a host sends traffic directly or to the gateway, so a wrong mask can make local servers unreachable while the internet still works.

### Gateways and routing in short

Every host has a routing table. On a typical PC, it says "my own subnet is local, everything else goes to the default gateway". You can view it with `route print` on Windows or `ip route` on Linux. A missing or wrong default gateway gives a classic symptom: local devices respond, but nothing outside the subnet does.

## How it works in practice

**The APIPA PC.** Check the cable or Wi-Fi, then the DHCP server, then renew:

```text
C:\> ipconfig /release
C:\> ipconfig /renew
C:\> ipconfig /all
   Autoconfiguration IPv4 Address. . : 169.254.12.44(Preferred)
```

If it stays APIPA, test another device on the same port. Here the DHCP scope was full: 50 addresses for 70 devices. Extend the scope or shorten lease times, then renew.

Keep the diagnosis tied to the observed address. An APIPA address shows the client did not obtain its normal DHCP configuration, but it does not by itself identify why. Check whether another client on the same access point or switch segment has a valid lease. If several clients fail together, check the scope, server reachability and relay path when the server is on another subnet. If one client fails while nearby clients receive valid settings, inspect its link, wireless association and local configuration. Record the address, mask, gateway and DNS fields from `ipconfig /all`; an address without its related settings gives an incomplete picture.

Suppose the affected PC shows 169.254.12.44 and no default gateway, while another PC on the same floor has 192.168.20.63, gateway 192.168.20.1 and the expected DNS server. Renewing the first PC does not change its APIPA address. The contrast narrows the check toward that device's connection or its path to DHCP rather than proving the whole office scope is exhausted. Move it to a known working jack or wireless network and compare. If it then receives a normal lease, investigate the original port or access path. If it remains APIPA, continue with the client and DHCP service checks. Avoid assigning a random static address: that can hide the DHCP fault and create a duplicate address.

For DNS, separate name resolution from application reachability. If `nslookup www.agency.example` returns the intended alias or address but the browser still cannot load the site, the name record is not the first fault to change. Check the destination service and the path to it. If the lookup times out, compare with a known working client and verify which DNS server the PC is using. If the lookup returns an old address, inspect the authoritative record and the intended target before editing anything. A successful lookup means only that a name was answered; it does not prove the web server is healthy.

The mail case also needs evidence rather than a blanket record change. List every service that sends mail for the domain, then compare the provider's instructions with the published SPF, DKIM and DMARC TXT records. The example values in this lesson are illustrative placeholders, not values to copy into a live domain. A strict SPF ending should not be published until all legitimate senders are accounted for. Confirm the selector and public key with the mail provider, and choose a DMARC policy that matches the organization's review stage. Record the exact record name and value supplied by that provider, then validate mail from the intended services.

### Diagnostic exercise: address, gateway and name lookup

An employee cannot open the agency site. The evidence collected from the employee PC is:

| Test | Result |
|---|---|
| IPv4 address and mask | 192.168.20.63/24 |
| Default gateway | 192.168.20.1 |
| Ping to gateway | Replies |
| Ping to 1.1.1.1 | Replies |
| `nslookup www.agency.example` | DNS request timed out |
| Another PC on the same floor | Resolves the name successfully |

The affected PC has a plausible local address and can reach the gateway and an external IP. Those tests do not prove every service works, but they make a basic link or default-route failure less likely. The timeout is specific to name resolution, while the nearby PC is a useful comparison. Inspect the affected PC's configured DNS server and compare it with the working PC. If the affected one points to a retired server, restore the approved DHCP-provided DNS setting and repeat the lookup. Do not change the website A record based on a client-side timeout.

:::predict Which configuration should be compared first, and what evidence would show that the website record itself is not the immediate fault?
Compare the DNS server configured on the affected PC with the working PC. The successful lookup from the peer shows the name can resolve on the network, so investigate the affected client's resolver setting before changing the site's record.
:::

**Mail in spam.** Add DNS TXT records as the mail provider documents:

```text
agency.example.       TXT  "v=spf1 include:spf.mailprovider.example -all"
selector1._domainkey  TXT  "v=DKIM1; k=rsa; p=MIIBIjANBg..."
_dmarc.agency.example TXT  "v=DMARC1; p=quarantine; rua=mailto:dmarc@agency.example"
```

**Website names.** Create an A record for agency.example pointing to the web host and a CNAME for www pointing to agency.example. Check with `nslookup www.agency.example`.

:::warning Common pitfalls
- **Treating APIPA as a valid address.** It means DHCP failed; fix DHCP, do not set static addresses everywhere.
- **Static addresses inside the DHCP scope.** Leads to duplicate address conflicts.
- **CNAME at the zone apex.** Standard DNS does not allow a CNAME at the bare domain; use an A or AAAA record there.
- **Forgetting DHCP relay.** Clients on other subnets never reach the server.
- **Publishing SPF with "-all" before listing every sender.** Legitimate mail from a forgotten service gets rejected.
:::

:::exam-lens Exam focus
- Identify private, public, loopback, APIPA and link-local addresses.
- Read IPv4 and IPv6 addresses and know static versus dynamic use.
- Configure DHCP scopes, exclusions, reservations, leases and options.
- Match DNS record types (A, AAAA, CNAME, MX, TXT) to tasks, including SPF, DKIM and DMARC.
- Explain VLANs and VPNs at a basic level.
:::

## Summary

- 169.254.x.x means the client could not reach DHCP.
- IPv6 uses 128-bit addresses; fe80:: is link-local.
- Reservations and statics keep servers and printers at fixed addresses.
- A, AAAA, CNAME, MX and TXT records cover most small-business DNS needs.
- SPF, DKIM and DMARC improve mail delivery and fight spoofing.
