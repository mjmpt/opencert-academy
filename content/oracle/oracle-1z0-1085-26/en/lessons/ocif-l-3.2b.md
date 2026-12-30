---
id: ocif-l-3.2b
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.2]
lang: en
title: "WAF, Bastion, DDoS protection, and network security posture"
summary: "Understand OCI Web Application Firewall (WAF), OCI Bastion for private host access, Layer 3/4 DDoS protection, Network Firewall, and Vulnerability Scanning."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/WAF/Concepts/overview.htm
    title: "Overview of Web Application Firewall (Oracle)"
    checked: 2026-12-30
    expect: ["Overview of Web Application Firewall"]
  - url: https://docs.oracle.com/iaas/Content/Bastion/Concepts/bastionoverview.htm
    title: "Bastion Overview (Oracle)"
    checked: 2026-12-30
    expect: ["Bastion Overview"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Edge and remote-access hardening ticket
A public retail checkout site hosted behind an OCI Load Balancer recently saw automated credential-stuffing bots hitting `/login`, while operations engineers still connect to private backend database VMs using a long-lived public jump server with static SSH keys. Security leadership wants to block Layer 7 web attacks at the Load Balancer and eliminate permanent public SSH jump hosts entirely.
:::

## OCI Web Application Firewall (WAF)

Network firewalls such as Security Lists and Network Security Groups inspect **IP addresses, protocols, and TCP/UDP ports** (Layers 3 and 4). They cannot tell whether an HTTPS request arriving on port 443 contains a SQL injection payload, a cross-site scripting (XSS) attempt, or a bot flooding `/login`.

**OCI Web Application Firewall (WAF)** inspects **HTTP and HTTPS application traffic (Layer 7)** to protect public and internal web applications from malicious web traffic:

- **Deployment placement**: You can attach a WAF policy directly to an **OCI Load Balancer** (regional enforcement inside your VCN) or configure WAF at the **Edge** (integrated with OCI edge nodes for global public endpoints).
- **Protection rules**: Enforces **OWASP Top 10** threat signatures (SQL injection, XSS, remote code execution), **rate limiting** (throttling abusive clients or bots), **access control** (allow/block by country geo-location, IP address, or HTTP header/path), and **bot management**.
- **Enforcement modes**: Run rules in **Detect** mode (logs matches for tuning without blocking legitimate users) or **Block / Redirect** mode (actively drops or challenges malicious requests).

## OCI DDoS Protection and OCI Network Firewall

Beyond Layer 7 web inspection, OCI protects the network perimeter at Layers 3, 4, and 7:

- **Always-on Layer 3/4 DDoS Protection**: Every OCI public IP address, Load Balancer, and Edge DNS endpoint includes automatic, no-cost volumetric Distributed Denial of Service (DDoS) mitigation at Layer 3 and Layer 4 (blocking SYN floods, UDP reflection floods, and malformed packets before they saturate your VCN).
- **OCI Network Firewall**: A managed, next-generation Layer 7 stateful firewall service powered by Palo Alto Networks technology inside OCI. Deploy OCI Network Firewall inside a VCN when enterprise compliance requires deep packet inspection (DPI), TLS decryption/inspection, URL filtering, or intrusion detection/prevention (IDS/IPS) for east-west or north-south VCN traffic beyond basic Security List and NSG port filtering.

| Network security service | OSI layer inspected | Primary problem solved | Deployment point |
|---|---|---|---|
| **Security Lists & NSGs** | Layer 3/4 (IP, port, protocol) | Virtual firewall filtering inside VCN | Subnets (Security Lists) / VNICs (NSGs) |
| **OCI DDoS Protection** | Layer 3/4 (volumetric floods) | Absorbs SYN/UDP floods automatically | Always on across OCI public edges |
| **OCI Web Application Firewall (WAF)** | Layer 7 (HTTP/HTTPS) | Blocks SQLi, XSS, bots, rate abuse, geo-restrictions | OCI Load Balancer or Edge endpoints |
| **OCI Network Firewall** | Layer 3 to 7 (NGFW / IDS/IPS) | Deep packet inspection, FQDN/URL filtering, threat prevention | Dedicated subnet inside VCN (DRG/IGW/NAT routing) |

:::exam-lens Choosing between Security Lists/NSGs, WAF, and Network Firewall
Watch the specific attack or filter described on `ocif-3.2` questions:
- Block **port 22 from external IPs** or allow **port 8080 only from Load Balancer VNICs** -> **Security List or Network Security Group (NSG)**.
- Block **SQL injection, cross-site scripting (XSS), HTTP bot floods, or requests by URL path/country** -> **OCI Web Application Firewall (WAF)**.
- Inspect **encrypted east-west or egress VCN traffic with IDS/IPS and FQDN filtering** -> **OCI Network Firewall**.
:::

## OCI Bastion: zero-public-IP private host administration

Traditional cloud environments often deploy a "jump box" (a hardened Compute VM sitting in a public subnet with an open SSH port) so administrators can hop into private subnets. That jump box still requires OS patching, SSH key management, and public IP exposure.

**OCI Bastion** eliminates the need to maintain your own public jump host. It is a **managed, serverless service** that provides **restricted, time-limited (ephemeral) SSH and port-forwarding access** to target resources in private subnets (such as Compute VMs, Autonomous Databases, OKE control planes, or MySQL HeatWave instances) **that have no public IP addresses**:

- **Zero public IP on target hosts**: Target VMs stay completely inside private subnets with no Internet Gateway route required for incoming SSH.
- **IAM-authenticated and time-limited sessions**: Only authorized IAM users/groups can start a Bastion session, and every session carries a strict maximum time-to-live (TTL, up to 3 hours).
- **Two main session types**:
  1. **Managed SSH Session**: Connects via the **Oracle Cloud Agent** Bastion plugin on supported Linux instances (using an ephemeral SSH key pair you supply when creating the session).
  2. **SSH Port Forwarding (Tunneling) Session**: Forwards a local port on your laptop through the Bastion to a private IP and port inside the VCN (for example, forwarding RDP port 3389 to a Windows VM, database port 1521, or an internal web dashboard).
- **Full Audit trail**: Every session creation, source client CIDR allowlist, and connection window is logged in **OCI Audit**.

## Complementary security visibility: Scanning, OS Management, and Audit

Rounding out OCI's security services suite for operational posture:

- **OCI Vulnerability Scanning Service (VSS)**: Periodically scans Compute instance OS packages, open ports, and OCIR container images for known Common Vulnerabilities and Exposures (CVEs) and CIS benchmark deviations, reporting prioritized remediation guidance directly inside the OCI Console and Cloud Guard. VSS uses host scan recipes to run lightweight agent checks via the Oracle Cloud Agent without impacting production CPU budgets, and surfaces critical CVEs with clear severity ratings.
- **OS Management Hub**: Centralizes OS patch management, package updates, and compliance reporting across OCI Compute VMs (Oracle Linux, Ubuntu, Windows) as well as hybrid on-premises servers. Operations teams schedule maintenance windows across dev, staging, and production host groups so critical kernel fixes roll out systematically without manual SSH loops.
- **OCI Certificates**: Manages private Certificate Authorities (CAs) and TLS/SSL certificates, automating certificate issuance and renewal for OCI Load Balancers and API Gateways so expired HTTPS certificates never cause sudden checkout outages.
- **OCI Zero Trust Packet Routing (ZPR)** and **VCN Flow Logs**: VCN Flow Logs capture accepted and rejected network flows at VNIC interfaces for forensic troubleshooting, while ZPR lets security teams enforce intent-based network access policies using security attributes independent of changing IP addresses.

:::predict An operations engineer needs temporary RDP access (TCP port 3389) to troubleshoot a Windows Server VM residing in a private subnet with no public IP address, and the company does not have a VPN or FastConnect link yet. Which OCI service and session mode should the engineer use?
**OCI Bastion** using an **SSH Port Forwarding session**. Because Managed SSH sessions target Linux hosts with SSH, SSH Port Forwarding securely tunnels TCP 3389 from the engineer's workstation through the Bastion service to the private Windows VM's IP without exposing RDP to the internet or standing up a jump box.
:::

:::warning Common perimeter and Bastion pitfalls
- **Assuming WAF protects non-HTTP protocols**: OCI WAF inspects HTTP/HTTPS traffic only. Use Network Security Groups, Security Lists, or OCI Network Firewall for non-web TCP/UDP ports such as SSH, database protocols, or custom binary streams.
- **Leaving `0.0.0.0/0` in a Bastion client CIDR allowlist**: When creating a Bastion resource, restrict the allowed client CIDR block to your corporate office or VPN egress IPs rather than opening Bastion session endpoints to the entire internet.
- **Forgetting to enable the Bastion plugin on target Linux VMs**: For Managed SSH sessions, the Oracle Cloud Agent's **Bastion plugin** must be enabled and running on the target Compute instance, and the instance's NSG/Security List must permit inbound SSH from the Bastion's subnet.
:::

Returning to the retail checkout ticket: attaching **OCI Web Application Firewall** with OWASP and rate-limiting rules to the Load Balancer stops credential-stuffing and SQL injection at Layer 7, while replacing the static jump host with **OCI Bastion** removes permanent public SSH exposure across private tiers.
