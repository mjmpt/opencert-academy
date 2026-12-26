---
id: cissp-l-3.5
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.5]
lang: en
title: "Vulnerabilities of security architectures and solution elements"
summary: "Weak points of client, server, database, cryptographic, ICS, cloud, distributed, IoT, microservice, container, serverless, embedded, edge and virtualized systems."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/82/r3/final
    title: "SP 800-82 Rev. 3, Guide to Operational Technology (OT) Security (NIST)"
    checked: 2026-11-23
    expect: ["operational technology"]
  - url: https://csrc.nist.gov/pubs/sp/800/190/final
    title: "SP 800-190, Application Container Security Guide (NIST)"
    checked: 2026-11-23
    expect: ["container"]
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "SP 800-145, The NIST Definition of Cloud Computing (NIST)"
    checked: 2026-11-23
    expect: ["cloud computing"]
  - url: https://csrc.nist.gov/glossary/term/aggregation
    title: "Aggregation (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["aggregation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A water utility connects its control network to the corporate network so managers can see production dashboards. A cloud migration project moves the billing app to containers and a managed database. A product group embeds a camera with a web interface in a consumer product. During a design review, an assessor says that all three share a theme: each architecture introduces weaknesses that do not come from coding errors but from the shape of the design. The security architect has to find and reduce those weaknesses by architecture type and decide what to fix, what to compensate for and what to accept.
:::

## What you need to know

### Assessing architectures, not just code

Architecture assessment looks at components, trust boundaries, data flows, dependencies and failure modes to find weaknesses that exist whatever the quality of the code. Techniques include design review, threat modeling, architecture risk analysis, attack surface analysis, penetration testing against the design and comparison to reference architectures.

### Common vulnerability themes

| Theme | Weakness | Mitigation |
|---|---|---|
| Single point of failure | One component outage stops everything | Redundancy, failover, tested recovery |
| Excess trust between components | Compromise of one spreads | Segmentation, authentication between services, least privilege |
| Weak or missing isolation | Tenants or tiers leak into each other | Strong separation, dedicated resources for sensitive workloads |
| Hardcoded or shared secrets | One leak opens many doors | Vault, short-lived credentials, per-service identity |
| Insecure defaults and exposed management | Admin interface reachable from outside | Out-of-band management network, MFA |
| Unpatchable or unsupported parts | Permanent vulnerabilities | Replace, isolate, virtual patch |
| Missing logging and monitoring | Attacks go unseen | Central logging, detection rules |
| Dependence on obscurity | Hidden but unprotected interfaces | Authentication and authorization on every interface |

### Information leakage by design

- **Aggregation**: combining low-sensitivity items to reveal something sensitive, for example many public records that together reveal a person's habits.
- **Inference**: deducing restricted facts from allowed query results, for example statistics on a small group.
- **Covert channels**: unintended paths for information flow, by storage or timing.
- Mitigations include query restrictions, minimum group sizes, noise, access controls on aggregates and monitoring.

### Industrial control systems and operational technology

Supervisory control and data acquisition (SCADA), distributed control systems and programmable logic controllers run physical processes. Their features differ from IT: long lifetimes, real-time needs, safety priority, proprietary protocols and limited patching. NIST SP 800-82 addresses OT security. Typical weaknesses are flat networks, remote access without strong authentication, and protocols that lack authentication. Mitigations are network segmentation with a demilitarized zone between IT and OT, one-way data flows where possible, application allow-listing, strict remote access with multi-factor authentication and monitoring tuned for OT protocols. Safety systems stay independent of the business network.

### Cloud architectures

Cloud adds a shared responsibility model and new weaknesses: misconfigured storage or identities, excessive permissions, exposed management consoles, insecure APIs, tenant isolation concerns, weak key management and lack of visibility. NIST SP 800-145 defines essential characteristics (on-demand self-service, broad network access, resource pooling, rapid elasticity, measured service), service models (IaaS, PaaS, SaaS) and deployment models (public, private, community, hybrid). Mitigate with identity-centric access, guardrails, configuration scanning, encryption with customer-managed keys where needed, and logging across accounts.

### Containers and microservices

NIST SP 800-190 covers container risks: vulnerable images, misconfigured runtimes, excess privileges, weak isolation of the shared kernel, insecure orchestrator settings and embedded secrets. Mitigations include scanning and signing images, minimal base images, running as non-root, read-only file systems, network policies between pods, secrets management and restricted orchestrator access. Serverless adds event injection and function permission issues.

### Internet of Things and embedded devices

Common weaknesses: default or hardcoded credentials, no update mechanism, unauthenticated protocols, exposed debug interfaces, weak cryptography and unclear ownership. Mitigations include unique credentials per device, signed updates, secure boot, network segmentation, minimized services and a support period commitment from the vendor.

### Distributed and mobile systems

Distributed systems face consistency, trust and communication issues. Mobile and edge computing add device loss, untrusted networks and app permissions. Use mobile device management, app vetting, strong authentication and encrypted storage.

### Emerging areas

Machine learning pipelines can suffer from poisoned training data, model theft and prompt or input manipulation. High-performance computing, quantum risks to current public key cryptography and blockchain smart contract flaws also appear in outlines. The exam expects awareness of risks and typical controls, not deep specialist detail.

## How it works in practice

### Reviewing the water utility link

Findings from a diagram review:

| Finding | Risk | Fix |
|---|---|---|
| Direct routed path from corporate network to controllers | A compromised office PC can reach controllers | Firewall with default deny, DMZ historian, no direct routing |
| Remote vendor access by shared account and no MFA | Credential theft gives control access | Per-person accounts, MFA, jump host, session recording, time-limited access |
| Engineering workstation also used for email | Malware reaches control logic | Dedicated hardened workstation, no internet |
| Legacy controller cannot be patched | Known flaws stay open | Isolation, allow-listing at the boundary, monitoring |
| Safety instrumented system shares network with process control | One fault affects safety | Independent network and logic for safety functions |

### A segmentation sketch

```
Internet -- firewall -- Corporate IT
                           |
                    firewall (default deny)
                           |
                    DMZ: historian replica, patch server, jump host
                           |
                    firewall (default deny, protocol aware)
                           |
                    Control network (SCADA servers, PLCs)
                           |
                    Safety network (separate, no routing)
```

Data flows from control to DMZ historian only. Business users see dashboards from the replica.

### Container design review

For the billing app: scan images in the pipeline, sign them, deploy with a non-root user and a read-only root file system, apply network policies so the web pods reach the app pods only, store secrets in the platform vault and restrict who can change cluster settings. Managed database access uses private endpoints and identity-based authentication, not shared passwords.

### Comparing architecture findings

A design review should record the affected asset, the boundary crossed, the condition that makes the weakness possible, and the business consequence. “Cloud storage is risky” is too broad to guide a change. “The billing export bucket is reachable by an identity used by unrelated services” identifies an access path and an owner can test it. Separate inherent constraints from configuration defects. A legacy controller may have no safe patch path, while an exposed management console may simply need a restricted route and stronger authentication. The treatment can differ, but both findings need an accountable owner, a due date, and evidence that the compensating control works. Reassess after material changes because new integrations can reopen a boundary that an earlier review closed.

:::predict Evidence: the utility dashboard crosses from corporate IT into a control environment, while the billing service adds containers and a managed database. What should the assessor verify first?
Map both architectures’ data flows and trust boundaries before accepting component settings as assurance. For the utility, verify the historian path, OT boundary, and independence of safety functions. For billing, check container identity, image provenance, runtime privilege, database access, and audit coverage. Rate each finding by operational impact and test the relevant control at the boundary.
:::

:::warning Common pitfalls
- **Assuming good code removes architectural risk.** Flaws in design persist.
- **Treating OT like IT.** Patching and scanning can break processes. Safety comes first.
- **Trusting the cloud provider for everything.** Customer configuration remains your duty.
- **Ignoring aggregation and inference.** Individual items look harmless.
- **Shipping IoT with shared default passwords.** Attackers build botnets from them.
- **Overlooking management planes.** Consoles and orchestrators carry great power.
:::

:::exam-lens Exam focus
- Identify architectural weaknesses in an IT, OT, cloud, container or IoT scenario.
- Choose mitigations such as segmentation, DMZ, strong remote access, signed updates and image scanning.
- Explain aggregation, inference and covert channels.
- Know the cloud service and deployment models and the shared responsibility model.
- Select compensating controls for systems that cannot be patched.
:::

## Summary

- Architecture weaknesses come from structure: trust, isolation, defaults, dependencies and visibility.
- Segmentation, least privilege and monitoring reduce the spread of compromise.
- OT needs safety-first designs with strict IT and OT separation.
- Cloud and container risks center on identity, configuration and shared kernels.
- IoT devices need unique credentials and signed updates.
- Aggregation and inference leak information even when single items look harmless.
