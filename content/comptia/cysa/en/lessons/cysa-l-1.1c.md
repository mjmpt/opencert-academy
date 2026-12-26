---
id: cysa-l-1.1c
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-1.1]
lang: en
title: "Network and cloud architecture for analysts: segmentation, NAC, SASE and shared responsibility"
summary: "How network design, identity-based access and cloud models change where an analyst can see and stop an attack."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-23
    expect: ["zero trust"]
  - url: https://csrc.nist.gov/glossary/term/attack_surface
    title: "Attack surface (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["attack surface"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-23
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retail chain moves its point-of-sale servers to a cloud provider and adds a new SD-WAN link to every store. Two weeks later a store manager's laptop is infected. The SOC finds that the laptop could reach the card-processing subnet because the stores share one flat VLAN. The cloud team meanwhile says the provider is responsible for security. The incident teaches two lessons at once: network design decides how far an infection travels, and cloud models decide who is responsible for logging and control. You are asked to review the design and say what should change.
:::

## What you need to know

### Segmentation and zones

Segmentation divides a network into zones that share a security level, with controlled paths between them. It is the single most effective way to limit lateral movement.

- **VLANs and subnets** separate broadcast domains. A VLAN alone is not security; the filtering between VLANs is. If a Layer 3 switch routes freely between them, you have separation without control.
- **Firewall zones** (trust levels such as user, server, DMZ, management, guest, OT) with explicit rules between zones. Default deny, then allow only what the application needs.
- **Microsegmentation** applies rules at the workload level, usually through a host agent or hypervisor policy, so even two servers on the same subnet cannot talk unless allowed.
- **DMZ.** A semi-trusted zone for internet-facing services. Compromise of a DMZ host should not give a route to internal data.
- **Jump hosts and bastions.** A hardened, logged entry point for administration, so management protocols are not reachable from user networks.
- **Out-of-band management** on a separate network for hardware controllers (iDRAC, iLO, IPMI), which are powerful and often poorly patched.

Analysts care because every zone boundary is a log point. A denied connection from the guest zone to the server zone is a clean signal. In a flat network nothing is denied, so nothing is logged.

### Network access control and identity-aware access

- **NAC (802.1X).** A switch port or Wi-Fi network lets a device onto the network only after authentication, and puts it in a VLAN based on identity and posture. Unmanaged devices go to a quarantine VLAN.
- **Zero Trust Network Access (ZTNA).** Per-application access granted after verifying user, device and context, instead of a broad VPN that exposes the whole network. NIST SP 800-207 describes the logical parts: a policy engine and administrator that decide, and policy enforcement points that allow or deny the session.
- **Secure Access Service Edge (SASE).** A cloud-delivered bundle of networking (SD-WAN) and security services (secure web gateway, CASB, ZTNA, firewall as a service). The Security Service Edge (SSE) is the security half. These services sit between users and applications and produce rich logs, but they also become a dependency and a high-value target.
- **Software-defined networking and SD-WAN.** Central controllers push policy to edge devices. Great for consistency, dangerous if the controller is compromised or misconfigured.

### Cloud service models and shared responsibility

| Model | Provider manages | You manage |
| --- | --- | --- |
| IaaS | Hardware, hypervisor, physical network | Guest OS, patches, network rules, identities, data |
| PaaS | Plus the OS and runtime | Application code, identities, data, configuration |
| SaaS | Plus the application | Tenant configuration, users, data, access policy |

The SOC consequence: the provider's responsibility for the platform does not include your misconfigured storage bucket, an over-permissive role or a disabled audit log. The cloud control plane (AWS CloudTrail, Azure Activity Log, Google Cloud Audit Logs) records who changed what. Turn it on in every account and send it to a bucket that attackers who gain an admin role cannot delete from.

Other cloud concepts to place:

- **Infrastructure as code** (Terraform, CloudFormation, Bicep): configuration in files that can be scanned for risky settings before deployment.
- **Containers and Kubernetes:** short-lived workloads, so logs and forensic artifacts disappear when a pod is rescheduled unless collected externally.
- **Serverless functions:** no OS for you to patch or log from, so rely on platform and application logs.
- **Identity as the perimeter:** in the cloud, stolen credentials or access keys often matter more than any firewall.

### Attack surface thinking

NIST defines an attack surface as the set of points on the boundary of a system where an unauthorized user can try to enter or extract data. Analysts use it to answer "what could they have reached from here?" Each exposed service, user account, API key and third-party integration is part of it.

## How it works in practice

You review the retail design in three passes.

**1. Map flows.** Draw who must talk to whom for the business to work. Store laptops need the web proxy and the inventory application. POS terminals need only the payment gateway. Nothing in a store needs to reach the card-processing subnet directly.

**2. Write the rules.** A default-deny rule set between zones might look like this (generic syntax):

```text
# zone: store-user -> zone: store-pos
deny   any  -> store-pos         log
# zone: store-pos -> zone: payment-gw
allow  tcp/443 store-pos -> payment-gw  log
# zone: store-user -> zone: internet-proxy
allow  tcp/8080 store-user -> proxy     log
deny   any any log
```

**3. Add detection at the boundaries.** The `log` keyword matters. With the new rules, the infected laptop's attempt to scan the POS subnet creates denied-flow records that a SIEM rule can count.

```text
index=fw action=deny src_zone=store-user dest_zone=store-pos
| stats dc(dest_ip) as targets, dc(dest_port) as ports, count by src_ip
| where targets > 20 OR ports > 50
```

**4. Check the cloud side.** In the provider's console you confirm that audit logging is enabled in every subscription, logs are exported to a protected account, and an alert fires on changes to security groups and on creation of access keys for the root user.

**5. Sort responsibilities.** Write a one-page matrix: the provider patches the hypervisor, you patch guest operating systems, you review security group changes, the provider's SOC does not watch your tenant.

## Comparing remote access approaches

| Approach | Strength | Weakness |
| --- | --- | --- |
| Full-tunnel VPN | Familiar, central inspection | User lands on the network, broad lateral movement |
| Split-tunnel VPN | Less load | Internet traffic bypasses inspection |
| ZTNA | Per-application access, device checks | Needs identity and inventory maturity |
| Jump host with MFA | Clear audit point | Extra hop, must be hardened |
| Direct RDP or SSH from internet | None worth having | Constant brute-force traffic and exploits |

:::predict Evidence: store-user devices need the proxy and inventory service, POS terminals need the payment gateway, and cloud control plane logging is enabled in each subscription. Which boundary should the analyst validate first when a store laptop is suspected?
Verify that the store-user to POS path is denied and logged, then inspect the relevant flow records. The inventory map defines required communication; a VLAN label alone does not establish isolation. Confirm the rule and its telemetry in the actual policy and logs.
:::

:::warning Common pitfalls
- **Calling a VLAN a security boundary.** Without filtering and logging between VLANs, nothing is separated.
- **Assuming the cloud provider monitors your tenant.** Provider responsibility ends at the platform. Your configuration, identities and data are yours.
- **Leaving audit logging for later.** Cloud audit logs that were never enabled cannot be retrieved after the incident.
- **Exempting management networks from monitoring.** Attackers love the network that is "only for admins".
- **Over-trusting SASE or ZTNA as a magic fix.** They concentrate logs and policy, which helps, but they depend on correct identity and device data.
- **Forgetting ephemeral workloads.** Container and serverless evidence vanishes unless it is shipped off the node.
:::

:::exam-lens Exam focus
- Choose between segmentation, microsegmentation, NAC and ZTNA for a described risk.
- Explain who is responsible for what in IaaS, PaaS and SaaS and what that means for logging.
- Recognize attack surface reduction as a design goal that makes detection easier.
- Identify where in a design an analyst gets the best visibility, and where a blind spot remains.
- Describe why identity and device posture are central to Zero Trust decisions.
:::

## Summary

- Segmentation limits lateral movement and gives you logged choke points; filtering matters more than VLAN labels.
- NAC, ZTNA and SASE tie access to identity and device state, at the cost of new dependencies.
- Cloud security is shared: you own configuration, identities, data and the audit logs.
- Enable and protect control plane logs from day one.
- Ephemeral containers and functions need externally shipped logs.
- Reduce attack surface first, then monitor what remains.
