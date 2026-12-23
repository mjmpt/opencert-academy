---
id: netp-l-3.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.5]
lang: en
title: "Network access and management methods: VPNs, remote access and out-of-band management"
summary: "How users and administrators reach networks: site-to-site and client VPNs, full and split tunnels, remote desktop, SSH, APIs and consoles, jump boxes, and in-band versus out-of-band management."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["virtual private network"]
  - url: https://csrc.nist.gov/pubs/sp/800/77/r1/final
    title: "NIST SP 800-77 Rev. 1, Guide to IPsec VPNs"
    checked: 2026-12-23
    expect: ["ipsec"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, The Secure Shell (SSH) Transport Layer Protocol"
    checked: 2026-12-23
    expect: ["secure shell"]
  - url: https://csrc.nist.gov/glossary/term/ssh
    title: "SSH (NIST CSRC glossary)"
    checked: 2026-12-23
    expect: ["secure shell"]
  - url: https://sec.cloudapps.cisco.com/security/center/resources/IOS_XE_hardening
    title: "Cisco IOS XE Software Hardening Guide (Cisco)"
    checked: 2026-12-23
    expect: ["transport input ssh"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Broken firewall rule locks engineers out of the core router
A manufacturing company has a head office, two factories and 80 remote sales staff. Today, factory networks connect over the internet without encryption to a file server, sales staff use a remote desktop port exposed to the internet, and network engineers manage switches with Telnet over the production network. When a core switch failed last month, the engineers lost access to every other device because management traffic ran through that switch. The security review asks for secure connections and a management design that works even during an outage.
:::

## Compare SSH, HTTPS, consoles, jump boxes, and out-of-band access

### Site-to-site VPNs

A **site-to-site VPN** connects whole networks over the internet through an encrypted tunnel between two gateways (firewalls or routers). Users do not install anything. The common protocol suite is **IPsec**:

- **IKE (Internet Key Exchange)**, on UDP 500 (and UDP 4500 with NAT traversal), negotiates keys and security associations.
- **ESP (Encapsulating Security Payload)** encrypts and authenticates the traffic; **AH** authenticates only and is rarely used.
- **Tunnel mode** encrypts the whole original packet (used between gateways); **transport mode** encrypts the payload (used between hosts).

Alternatives include **GRE** tunnels (no encryption by themselves, often combined with IPsec), provider MPLS networks and SD-WAN overlays.

### Client (remote access) VPNs

A **client-to-site VPN** connects one device to the network. Options are IPsec clients, **SSL/TLS VPNs** (often on TCP 443, which passes most firewalls) and **clientless** VPNs that publish web apps through a browser portal.

- **Full tunnel**: all traffic from the device goes through the VPN, so the company can inspect and filter it. More bandwidth on the company link.
- **Split tunnel**: only company traffic goes through the VPN; internet traffic goes directly. Less load, but less visibility and control.

### Remote management protocols

| Method | Port | Use | Notes |
|---|---|---|---|
| SSH | TCP 22 | Encrypted CLI to network devices and servers | Replace Telnet (TCP 23, clear text) |
| RDP | TCP 3389 | Windows remote desktop | Never expose directly to the internet; use VPN or a gateway |
| VNC | TCP 5900 and up | Remote desktop on many platforms | Encrypt and restrict |
| HTTPS GUI | TCP 443 | Web management interfaces | Disable HTTP |
| APIs | Usually HTTPS | Automation, controllers, cloud | Use tokens and least privilege |
| Console | Serial or USB | Direct access to a device | Needed for first setup and recovery |

### Jump boxes and bastion hosts

A **jump box** (bastion host) is a hardened system that administrators connect to first, with MFA and logging, before reaching management interfaces. It reduces how many systems accept admin logins and records sessions.

### In-band versus out-of-band management

- **In-band management** uses the same network that carries user traffic. Simple, but if that network fails, you lose access to fix it.
- **Out-of-band (OOB) management** uses a separate path: a dedicated management network, **console servers** connected to device serial ports, or a cellular or separate internet link. It still works when the production network is down.
- A dedicated **management VLAN** with access lists is a middle ground: logically separate, physically shared.

### Choosing the right access method

The method depends on who needs access, to what, and from where:

| Need | Good choice |
|---|---|
| Branch office to head office, always on | Site-to-site IPsec VPN or SD-WAN |
| Staff laptops to internal apps | Client VPN with MFA, or zero trust network access per application |
| Partner to one web application | Clientless portal or a published app with federation, not full network access |
| Admin to network devices | SSH or HTTPS from a management network or jump box, with TACACS+ and MFA |
| Admin during a network outage | Out-of-band console server over a separate link |
| Automation and orchestration | APIs over HTTPS with tokens scoped to the task |

**Zero trust network access (ZTNA)** is a newer alternative to client VPNs: instead of placing the device on the network, a broker connects the user to one application at a time after checking identity and device health. Whatever the method, apply least privilege, log sessions and review access regularly, because remote access paths are among the first places attackers try.

## Secure administrative planes away from user traffic

The company's new design:

1. **Factories**: IPsec site-to-site tunnels from each factory firewall to the head office firewall, IKEv2 with certificates, AES-GCM encryption. Only the required subnets are in the tunnel policy.
2. **Sales staff**: an SSL VPN client with MFA, full tunnel so that web filtering applies on hotel Wi-Fi. The exposed RDP port is closed; staff use remote desktop only inside the VPN.
3. **Engineers**: Telnet disabled on every device, SSH only, from the management subnet:

```
ip domain-name corp.example
crypto key generate rsa modulus 3072
ip ssh version 2
line vty 0 15
 transport input ssh
 access-class MGMT-ONLY in
 login local
ip access-list standard MGMT-ONLY
 permit 10.99.0.0 0.0.0.255
```

4. **Jump box**: engineers connect to a hardened jump host with MFA; session logs go to the SIEM.
5. **Out-of-band**: a console server in each site's rack is cabled to the console ports of the core switch, firewall and router, reachable through a cellular router with its own VPN. When the core switch fails again, engineers still reach the console of every device.

Place switch, router, and PDU management interfaces on an isolated management VLAN reachable only through hardened jump hosts with MFA and session logging.

### Rehearse the recovery path before the next outage

The change request should distinguish the user VPN, site-to-site tunnel, device management path, and emergency console path. For a tunnel failure, check the IKE security association, IPsec counters, peer reachability, and route table from the approved admin host. On IOS XE, `show crypto ikev2 sa`, `show crypto ipsec sa`, and `show ip route` provide useful status evidence; they do not prove that the remote application is reachable, so follow with an approved test to a known service. Confirm the expected protected subnets and that the counters increase in both directions. If the tunnel is established but a route or policy does not include the application subnet, correct the approved configuration rather than broadening access to all networks. For device management, verify the jump host can reach SSH or HTTPS while a user VLAN cannot. Test the console server and its separate cellular VPN during a planned exercise, then record who can reach it and how access is logged. Keep the OOB credential and recovery instructions in the controlled on-call store, not in the ticket itself. After the exercise, revoke temporary access, confirm management interfaces remain off the public path, and attach the test result and any corrective action to the change record.

:::predict Why is a dedicated cellular or serial out-of-band management network vital during routing outages?
Out-of-band access stays reachable even when the production LAN or WAN is down or locked out by a bad ACL change.
:::

:::warning Avoid exposing SSH or management web interfaces directly to the internet
- **Telnet and HTTP management.** Credentials travel in clear text. Use SSH and HTTPS.
- **RDP open to the internet.** It is a frequent ransomware entry point. Put it behind a VPN or gateway with MFA.
- **Management only in-band.** An outage locks you out. Add out-of-band access for critical devices.
- **Split tunnel without other controls.** Devices browse the internet without company protection. Use endpoint protection or choose full tunnel.
- **Shared admin accounts.** No accountability. Use individual accounts with central authentication (RADIUS or TACACS+).
- **IPsec tunnels with mismatched settings.** Phase 1 or phase 2 proposals that do not match prevent the tunnel from coming up. Document and match parameters.
:::

:::exam-lens Choose secure in-band versus out-of-band management workflows
- Compare site-to-site and client VPNs, full and split tunnels, IPsec and SSL/TLS VPNs.
- Choose management methods: SSH, RDP, VNC, HTTPS GUI, APIs and console.
- Explain jump boxes and why they reduce risk.
- Distinguish in-band from out-of-band management and when each is needed.

Key takeaways:

- Site-to-site VPNs join networks; client VPNs connect devices; IPsec and TLS are the common protocols.
- Full tunnels give control, split tunnels save bandwidth.
- Use SSH, HTTPS and APIs with strong authentication; avoid Telnet and exposed RDP.
- Jump boxes centralize and log administrative access.
- Out-of-band management keeps access to devices during network outages.
:::
