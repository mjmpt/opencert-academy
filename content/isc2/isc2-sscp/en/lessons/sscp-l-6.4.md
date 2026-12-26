---
id: sscp-l-6.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-6.4]
lang: en
title: "Network security architecture: zones, remote access and secure paths"
summary: "Network security architecture places controls along paths between trust zones. Remote access should authenticate users and devices before reaching internal services. Management paths need separate protection because they control every other path. Egress filtering limits data theft and malware command paths from inside. Architecture records flows, owners and failure behaviour for each crossing."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/41/r1/final
    title: "NIST SP 800-41 Rev. 1, Guidelines on Firewalls and Firewall Policy (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Firewalls and Firewall Policy"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "NIST SP 800-77 Rev. 1, Guide to IPsec VPNs (NIST)"
    checked: 2026-12-10
    expect: ["Guide to IPsec VPNs"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://www.rfc-editor.org/rfc/rfc4301.txt
    title: "RFC 4301, Security Architecture for IP (IETF)"
    checked: 2026-12-10
    expect: ["Security Architecture for the Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A charity lets staff work from home, keeps donor records on a server reachable from the office network, and discovers that a compromised laptop at home can reach the donor database through the same remote access used for email. The board asks for a design where home working stays convenient for email and documents but cannot wander into sensitive systems. This lesson covers secure path architecture: zone crossings, authenticated remote access, protected management planes and controlled outbound routes.
:::

## What you need to know

### Zones and path design

Network security begins with a map of trust zones and the flows allowed between them. Public services sit in a screened subnet separated from internal systems, user devices occupy their own zones, sensitive servers sit behind stricter crossings, and management paths form a plane of their own. Each crossing gets a stated purpose, initiating side, ports, authentication expectations and failure behaviour. Default deny closes unspecified paths. Protocols that inherently initiate everywhere, such as some peer tools, need explicit control or replacement. Architecture records matter because incident responders must know intended paths to spot forbidden ones quickly. Exam stems describe flat reachability or mysterious shortcuts between zones. The answer draws zones from data sensitivity, forces crossings through inspected enforcement points, and documents each flow with an owner. Monitoring a flat network is not a substitute for designing crossings that should not exist.

### Remote access design

Remote access extends the office network to untrusted locations, so authentication and device trust decide reachability. VPN gateways authenticate users with strong factors and posture checks, then authorise only the applications and zones in scope. Split tunnelling sends internet traffic directly out while corporate traffic enters the tunnel, reducing gateway load at the cost of trusting the home connection for split paths. Full tunnelling routes everything through the organisation, gaining inspection and consistency while adding latency. Zero trust style per application access brokers identity checks per service instead of network presence, suiting cloud applications and contractor access. Compromised home laptops remain a threat, so sensitive applications still need their own authentication, device certificates and session controls. Exam stems about remote users reaching everything point to overbroad tunnel authorisation. Choose scoped access per application or zone, verified device posture, and short sessions, rather than network presence as permission.

### Management plane protection

Administrative paths control firewalls, switches, cloud consoles and servers, so they deserve the strongest isolation. Management interfaces should not face user zones or the internet. Administrators reach them through jump hosts with recorded sessions, separate credentials, phishing resistant factors and time boxed elevation. Network device management protocols need encrypted and authenticated variants, with vendor defaults and unauthenticated services disabled. Configuration backups support recovery and audit, stored protected from the devices they describe. Out of band management for hardware adds a parallel path that must be authenticated like any other, because it bypasses normal network controls by design. Exam stems exposing switch consoles to user networks or cloud root accounts to office laptops plant management plane failures. The remedy routes administration through a monitored choke point with its own zone rules. Whoever reaches management owns the architecture, whatever the firewalls say.

### Egress and service exposure

Security architecture watches outbound paths as carefully as inbound ones. Egress filtering limits which internal systems may initiate internet connections, on which ports, through inspected proxies where appropriate. Compromised hosts then struggle to reach command servers, steal data over covert ports or resolve malicious domains freely. DNS becomes a controlled resolver path rather than any host calling any server. Public services deserve reverse proxies or load balancers that hide origin addresses, enforce request limits and terminate TLS consistently. Cloud metadata services and link local endpoints need blocking rules from workloads that should never query them. Publishing maps should list every public listener with an owner and purpose. Exam stems about infected laptops beaconing freely or payroll servers browsing the web point to missing egress control. Close outbound paths by default, allow through inspected channels, and review public listeners like assets with owners.

## How it works in practice

The charity redraws crossings for home working. The extract below shows the path map adopted for the donor system and remote access.

```text
Path architecture extract, charity systems
Zones: internet, public web, staff devices, donor database, management jump host
Flows allowed:
  Home staff -> identity provider with MFA -> approved document applications
  Home staff -> donor database: no direct flow, application broker with device certificate only
  Office staff -> donor application server on required database ports through firewall
  Administrators -> jump host with recorded session -> donor and network devices
Flows denied and logged:
  Staff VLAN -> donor database directly on database ports
  Payroll and donor servers -> general internet browsing paths
  Any home tunnel session -> management interfaces
Public listeners reviewed: website and named application only, owners recorded
```

Home working convenience survived by scoping remote access to applications instead of granting the office network wholesale. The donor database lost its direct path from staff devices, management gained a recorded choke point, and server egress shrank to approved channels. That is architecture doing work monitoring cannot, by removing paths before packets exist. For the exam, map zones and flows first, authenticate remote users and devices per application, isolate management planes, and filter egress. Network presence is never permission by itself.

### Comparison

| Crossing | Weak design | Secure design |
| --- | --- | --- |
| Home to office systems | One tunnel grants the whole network | Per application access with user and device checks |
| Staff to sensitive data | Direct database reachability from user devices | Application tier crossing with firewall rules |
| Administration | Consoles reachable from user networks | Jump host zone with recorded sessions |
| Server egress | Any server may call the internet freely | Proxy paths and port limits by server role |
| Public services | Origin servers exposed directly | Proxy or load balancer with request limits |

Design crossings from data flows with default deny. Remote presence, management reachability and server egress each need scoped, authenticated paths.

:::predict Remote employees need a single ticketing service. A proposed design would give each employee network access to the whole administrative zone. What should the architecture review request?
Map the required application flow, identity checks and necessary dependencies. Define a boundary that permits the approved service and preserves separation from unrelated administrative systems. Document how the support team will verify access, review logs and revoke a connection. A protected remote connection can secure traffic in transit while still granting a wider destination range than the work requires.
:::

:::warning Common pitfalls
- Granting remote tunnels full network reach when staff need two applications.
- Exposing management consoles to user zones or the public internet.
- Allowing sensitive servers unrestricted outbound internet paths for malware use.
- Publishing origin servers directly while proxies and limits sit unused.
- Treating network presence from a VPN as authorisation for every internal service.
:::

:::exam-lens Exam focus
- Draw trust zones and allowed flows with default deny at every crossing.
- Scope remote access by user, device and application instead of network presence.
- Isolate management planes behind jump hosts with recorded privileged sessions.
- Filter egress through inspected paths and control DNS resolution routes.
- Inventory public listeners with owners and hide origins behind controlled entry points.
:::

## Summary

- Network security architecture places controls along paths between trust zones.
- Remote access should authenticate users and devices before reaching internal services.
- Management paths need separate protection because they control every other path.
- Egress filtering limits data theft and malware command paths from inside.
- Architecture records flows, owners and failure behaviour for each crossing.
