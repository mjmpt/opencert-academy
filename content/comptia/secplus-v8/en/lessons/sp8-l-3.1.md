---
id: sp8-l-3.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.1]
lang: en
title: "Architecture models and their security implications: cloud, on-premises, OT, air gaps, microservices and segmentation"
summary: "How the choice of architecture changes responsibility, attack surface and recovery, and the technical and business factors to weigh."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
  - url: https://www.cisa.gov/topics/industrial-control-systems
    title: "Industrial Control Systems (CISA)"
    checked: 2026-11-24
    expect: ["industrial control systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Three modernization tracks at a food manufacturer
A regional food manufacturer is mapping out its five-year infrastructure plan. Today it operates an aging on-premises ERP server, a local VMware cluster, and a factory packaging line controlled by a legacy SCADA system that has not been patched since commissioning. The CIO wants to migrate the ERP to a cloud SaaS platform; application developers want to rebuild the customer ordering site using containers and serverless functions; and the plant manager insists nobody ever "connect the line to the internet." The security architect must produce a crisp trade-off brief showing how ownership, attack surface, patching, and recovery change under each model.
:::

## Architecture shifts risk rather than erasing it

Every deployment choice trades one category of operational burden for another. Moving an ERP to SaaS eliminates physical datacenter maintenance and OS patching, yet it introduces identity federation risks, API key sprawl, and vendor outage dependency. Breaking a monolithic web app into microservices reduces the blast radius of a single code flaw, yet it multiplies east-west API endpoints that must authenticate and authorize every call. Isolating factory controllers protects them from direct internet scans, yet it makes updates slower and forces careful control of removable media.

## Cloud models and the shared responsibility matrix

In every cloud deployment model (**IaaS**, **PaaS**, **SaaS**), security duties divide between the cloud service provider (CSP) and the customer:

| Security layer | On-premises | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Physical datacenter and power | Customer | Provider | Provider | Provider |
| Host OS and hypervisor | Customer | Provider | Provider | Provider |
| Guest OS, patching, middleware | Customer | Customer | Provider | Provider |
| Application code and logic | Customer | Customer | Shared / Customer | Provider |
| Data, identities, and access | Customer | Customer | Customer | Customer |

Notice the bottom row never shifts away from the customer. Even in SaaS, the customer decides who holds admin roles, configures MFA, classifies sensitive records, and audits external sharing links. **Hybrid** architectures blend on-premises systems with cloud services, introducing the VPN or dedicated interconnect link itself as a critical security boundary.

### IaC, serverless, microservices, containers, and VMs

- **Infrastructure as code (IaC)**: defines servers, networks, and IAM policies as declarative files in Git. Builds become repeatable and peer-reviewable, though a single insecure template replicates across every deployed environment.
- **Serverless functions**: execute code on demand without a customer-managed OS. Patching shifts to the provider, while overly broad function IAM roles and malicious event payloads become the primary exposure.
- **Microservices**: split large applications into independent services communicating via APIs. Compromise of one service exposes less code, provided mutual authentication and API gateway authorization exist.
- **Containers**: package applications and dependencies while sharing the host operating system kernel. Minimal base images and pipeline scanning are vital because kernel exploits can impact sibling containers.
- **Virtualization (VMs)**: run full isolated guest operating systems above a hypervisor, offering stronger isolation than containers with **VM escape** as the main specialized threat.

## Segmentation, air gaps, SDN, and special-purpose OT

Network layout determines how far an attacker can move after initial entry:

- **Physical isolation (air gap)**: removes direct cabling to external networks. Strong against remote exploitation, though engineers must watch closely for removable USB media, rogue cellular modems, and dual-homed maintenance laptops.
- **Logical segmentation**: uses VLANs, subnets, and stateful firewall rules to separate workloads sharing underlying switches.
- **Software-defined networking (SDN)**: decouples the control plane so a central controller programs switches dynamically. Policy updates become fast and uniform, making the SDN controller itself a Tier-0 target requiring strict hardening and MFA.
- **Centralized vs. decentralized designs**: centralized stacks simplify logging and policy enforcement yet risk single points of failure; decentralized layouts increase resilience while complicating configuration consistency.

Operational environments carry unique constraints:

- **ICS and SCADA**: govern physical manufacturing, energy, and water processes where **safety and availability** override aggressive reboot cycles. **CISA's ICS guidance** emphasizes segmented zones and monitored conduits because controllers often run legacy firmware that cannot tolerate standard office patch windows.
- **IoT devices**: cameras, badge readers, and environmental sensors frequently ship with weak default credentials and short vendor support lifecycles.
- **RTOS and embedded systems**: run deterministic, timing-critical firmware where updates require vendor approval and scheduled plant stops.

Business and operational considerations drive the final mix: **availability**, **resilience**, **cost**, **responsiveness**, **scalability**, **ease of deployment**, **risk transference**, **ease of recovery**, **patch availability**, **inability to patch**, and **power/compute capacity**.

## Practical trade-offs across enterprise architecture decisions

Architects rarely evaluate cloud, containers, or segmentation in isolation; every choice carries downstream consequences for incident response, monitoring, and compliance:

- **Visibility and telemetry**: on-premises networks let you place physical optical taps and mirror traffic anywhere. In **SaaS** and **serverless** platforms, packet capture disappears; visibility shifts entirely to provider API audit logs, identity sign-in streams, and application-level telemetry forwarded into your SIEM.
- **Patch velocity versus change safety**: public SaaS vendors patch underlying platforms rapidly on their own schedule, reducing exposure yet limiting your control over breaking changes. Legacy **ICS/SCADA** and **RTOS** plants cannot tolerate unscheduled reboots because a halted conveyor or boiler triggers safety hazards and costly waste, making compensating network conduits mandatory.
- **Blast radius and east-west traffic**: monolithic VMs concentrate risk in one large host, whereas **microservices** distribute code across dozens of small APIs. Without **mutual TLS (mTLS)**, API gateways, and zero-trust service identities, attackers who compromise one minor microservice simply pivot across internal cluster networks to reach payment or order databases.
- **Infrastructure as code (IaC) drift and review**: storing Terraform or CloudFormation manifests in version control turns architecture reviews into pull requests. Static policy scanners (such as checking for public storage ACLs or `0.0.0.0/0` SSH ingress) block unsafe templates before deployment rather than discovering mistakes months later during an audit.
- **Single points of failure and resilience**: centralized management consoles (SDN controllers, hypervisor managers, identity providers) streamline configuration but become prime Tier-0 targets. Place them on dedicated management VLANs requiring phishing-resistant MFA, separate admin credentials, and tested offline backups.

:::predict The plant manager declares the packaging line "completely air-gapped." On a floor walk you discover a 4G router wired into the SCADA switch for vendor support. What should you recommend?
Acknowledge that the network is **not** truly air-gapped. Remove the unauthorized cellular modem, place the packaging controllers inside a dedicated **OT security zone**, insert a firewall-controlled **industrial DMZ** hosting read-only historian replicas, scan all USB transfers at a dedicated kiosk, and require escorted, logged vendor remote access.
:::

## Applying the three-track architecture plan

The architect recommends a pragmatic mix tailored to each workload's real constraints:

```text
Track A: ERP -> SaaS
  Provider owns: datacenter, platform availability, OS/app patching
  Customer owns: SSO/MFA, RBAC roles, API tokens, weekly data exports
  Key risks:     credential theft, misconfigured sharing, vendor outage

Track B: Ordering site -> Containers + serverless + IaC
  Benefits:      rapid scaling, smaller blast radius, zero OS patching on functions
  Controls:      CI/CD container image scanning, IaC policy checks,
                 least-privilege execution roles per function

Track C: Packaging line -> Segmented OT zone + monitored DMZ
  Controls:      remove unauthorized 4G router; OT VLAN -> firewall ->
                 DMZ historian -> corporate LAN; kiosk-scanned USB only
```

By matching architecture to operational reality rather than forcing one pattern everywhere, the manufacturer gains SaaS recoverability for ERP, elastic scalability for e-commerce, and safety-preserving isolation for factory lines.

:::warning Never assume containers equal VM isolation or SaaS removes IAM duty
Containers share a single host kernel, so pair them with minimal images and runtime controls. In SaaS, your organization always retains full ownership of **identities, permissions, MFA, and data governance**.
:::

:::exam-lens What SY0-801 tests on sp8-3.1
Use the **shared responsibility model** to assign duties across on-premises, IaaS, PaaS, and SaaS. Compare **air gaps**, **logical segmentation**, and **SDN**, explain **IaC** template propagation risks, and recognize why **ICS/SCADA**, **RTOS**, and **embedded** devices prioritize safety, uptime, and compensating network isolation over frequent patching.
:::
