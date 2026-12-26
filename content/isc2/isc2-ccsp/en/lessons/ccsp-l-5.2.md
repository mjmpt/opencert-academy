---
id: ccsp-l-5.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.2]
lang: en
title: "Operating and maintaining cloud infrastructure"
summary: "How to operate cloud infrastructure securely day to day: access controls for local and remote access, secure network configuration, OS hardening and baselines, patch management, availability of clustered and standalone hosts, guest OS availability, performance and capacity monitoring, and infrastructure as code."
origin: ai-draft
sources:
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "NIST SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning"
    checked: 2026-11-24
    expect: ["patch management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Six months after go-live, a retailer's cloud platform shows signs of decay: 30 percent of VMs are behind on patches, a firewall rule opened "temporarily" for a vendor is still there, two database clusters run with a single node because a failed node was never replaced, and administrators connect to production from personal laptops. Operations are stable on the surface, but the security posture is sliding. The cloud security manager must define how infrastructure is operated and maintained securely.
:::

## What you need to know

### Access controls for operations

- **Local access** (console access to hosts in private clouds) restricted to authorized staff with physical controls and logged.
- **Remote access** through secure channels: VPN or zero trust access, jump hosts or bastions, SSH with keys managed centrally or provider-native session tools, RDP behind gateways. No direct internet exposure of management ports.
- **Privileged sessions** with MFA, JIT elevation and session recording.
- **Managed devices** for administrators.

### Secure network configuration

Maintain the network baseline: segmentation, default-deny rules, documented exceptions with expiry dates, regular reviews of firewall and security group rules, DNS security, and monitoring of changes. Common protocols to secure: TLS for management interfaces, SSH instead of Telnet, SNMPv3 instead of older versions, DNSSEC and secure resolvers where relevant.

### Hardening and baselines

Apply baselines (CIS Benchmarks, vendor guides) to hosts, hypervisors, containers and cloud accounts, and keep them enforced through configuration management and drift detection. When a baseline changes, rebuild images and roll them out rather than editing running systems by hand.

### Patch management

NIST SP 800-40 Rev. 4 treats patching as preventive maintenance that the organization plans for. A patch process includes:

- **Inventory** of assets and software versions.
- **Monitoring** vendor advisories and vulnerability feeds.
- **Prioritization** by severity, exploitation in the wild and exposure.
- **Testing** in staging, then staged rollout.
- **Deployment** within defined timelines (for example critical internet-facing within days).
- **Verification** and reporting; exceptions with compensating controls and expiry.

In the cloud, **immutable infrastructure** often replaces patching in place: build a new image, roll it out, retire old instances.

### Availability of hosts and guests

- **Clustered hosts**: maintain redundancy (N+1), replace failed nodes promptly, use rolling maintenance so clusters stay available, and test failover.
- **Standalone hosts**: plan maintenance windows and have recovery procedures.
- **Guest OS availability**: health checks, auto-healing groups, backups and snapshots, and monitoring of services inside guests.

### Performance and capacity monitoring

Monitor CPU, memory, storage, network and application metrics; set alerts on thresholds and trends; plan capacity for growth and peaks. Unexpected resource use can also signal attacks (crypto-mining, data exfiltration).

### Infrastructure as code

**IaC** (templates and tools such as Terraform) keeps configuration consistent, reviewable and repeatable. Changes go through version control and pipelines with policy checks; drift detection compares the running environment with the code.

### Operating in IaaS, PaaS and SaaS

Operational duties shift with the service category. In IaaS, the customer patches operating systems, maintains host firewalls and agents, manages clusters and keeps images current. In PaaS, the provider patches the platform, but the customer still manages configuration, network exposure, identities, backups and the versions of runtimes it chooses (for example upgrading before a runtime reaches end of support). In SaaS, operations focus on tenant configuration, user and admin access, integrations, audit logs and data exports. Write a short operations checklist per service so nothing is assumed to be "the provider's job" when it is not, and review the provider's maintenance and deprecation notices so planned changes do not surprise the team.

### Maintenance windows and communication

Even with rolling updates, some maintenance needs windows. Agree windows with business owners, announce them in advance, monitor closely during and after, and keep rollback ready. Record what was done in the change system for audit and troubleshooting.

## How it works in practice

The manager's operations standard:

1. **Remote access**: administrators use managed laptops, connect through a zero trust access service to a bastion, with MFA and JIT roles; personal devices are blocked by conditional access.
2. **Patching SLAs**: critical and exploited vulnerabilities on internet-facing systems within 3 days, critical internal within 14 days, high within 30 days; weekly rebuild of golden images; VM fleets replaced through rolling deployments.
3. **Exceptions register**: every temporary firewall rule or patch exception has an owner and an expiry date; expired exceptions are removed automatically or escalated.
4. **Clusters**: monitoring alerts when a cluster drops below its redundancy level; replacement within 24 hours.
5. **Drift**: nightly IaC plan in "detect" mode reports any difference between code and the running environment.
6. **Reporting**: monthly dashboard of patch compliance, open exceptions, drift findings and capacity trends.

Patch compliance report extract:

```
Patch compliance 2026-11 (target in brackets)
Internet-facing, critical within 3 days: 97 % (100 %) - 2 hosts pending vendor fix, compensating WAF rule
Internal, critical within 14 days:        94 % (95 %)
Images older than 14 days in production:  3 % (0 %)
Open exceptions past expiry:              0
```

After three months, patch compliance rises from 70 to 96 percent and the vendor rule is gone.

### Change management for operations

Routine operations still need change control: standard changes (pre-approved, low risk, such as scaling a group) proceed quickly; normal changes go through review; emergency changes are reviewed afterward. Link changes to tickets and to IaC commits so investigations can see what changed and when.

:::predict Evidence check: A maintenance ticket proposes a host image update during a low-traffic window. The affected service has a capacity alert, but its rollback image has not been tested. What should the operations lead require before approval?

Hold approval until the team confirms service capacity, tests the rollback path, and records the change owner and maintenance window. The capacity alert matters because a routine image update can still reduce available headroom. The ticket should identify affected guests, monitoring signals, validation steps, and the person authorized to stop or reverse the change. A successful deployment is measured by service health after the change, not by the command completing.
:::

:::warning Common pitfalls
- **Temporary rules that never expire.** They accumulate risk. Give every exception an owner and expiry.
- **Patching by hand.** It falls behind. Automate and prefer image rebuilds.
- **Degraded clusters left running.** Redundancy is lost silently. Alert and replace promptly.
- **Admin access from unmanaged devices.** Compromised laptops reach production. Require managed devices.
- **Drift between code and reality.** Manual changes bypass review. Detect and correct drift.
- **No capacity monitoring.** Outages and hidden abuse go unnoticed. Monitor trends.

- **Ignoring runtime and service deprecations in PaaS.** Platforms stop supporting old versions on fixed dates. Track deprecation notices and plan upgrades.
:::

:::exam-lens Exam focus
- Control local and remote administrative access securely.
- Maintain secure network configuration and hardened baselines.
- Run patch management with prioritization, testing, SLAs and exceptions.
- Keep clustered and standalone hosts and guests available.
- Monitor performance and capacity, and use IaC with drift detection.
:::

## Summary

- Operational security decays without routines; define and measure them.
- Administrators connect through secure, monitored paths from managed devices.
- Patch on clear timelines, or rebuild images in immutable designs.
- Keep redundancy intact and test failover.
- IaC and drift detection keep infrastructure consistent.
- Write an operations checklist per service category so provider and customer duties are explicit.
