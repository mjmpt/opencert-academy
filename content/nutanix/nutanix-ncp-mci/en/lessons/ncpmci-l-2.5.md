---
id: ncpmci-l-2.5
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-2.5]
lang: en
title: "Secure workloads"
summary: "Protect VMs and applications against lateral movement and unauthorized access using Flow Network Security microsegmentation, categories, security policies, and monitoring modes."
scenario: "A security team asks you to isolate a three-tier payment application on AHV so compromised web servers cannot scan database ports directly or communicate with unrelated development VMs."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/flow
    title: "Nutanix Flow"
    checked: 2026-12-18
    expect: ["flow network security", "microsegmentation", "distributed firewall", "prism central"]
  - url: https://www.nutanix.com/products/ahv
    title: "Nutanix AHV"
    checked: 2026-12-18
    expect: ["software-defined firewalls, microsegmentation", "managed entirely through nutanix prism"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Following a penetration test, leadership discovers that any compromised web VM inside the datacenter can reach every database server and internal management subnet over the flat VLAN. Re-architecting every application onto separate VLANs with hairpinning firewalls would take months. Instead, your team will deploy Nutanix Flow Network Security in Prism Central, label workloads with categories, observe real traffic in Monitor mode, and enforce least-privilege distributed firewall policies directly at each AHV host.
:::

## What you need to know

### Microsegmentation and distributed stateful firewalling

Traditional perimeter firewalls inspect traffic entering and leaving the datacenter (north-south) but often leave internal VM-to-VM traffic (east-west) unrestricted. Nutanix Flow Network Security provides application-centric microsegmentation using a distributed stateful firewall embedded directly into every AHV host.

Because enforcement happens at the virtual NIC (vNIC) layer inside the hypervisor, VMs do not need guest firewall agents, IP-address-heavy access lists, or network hairpinning through central physical appliances. When a VM live-migrates to another AHV host, its security policies follow automatically with zero gap in protection.

### Category-driven security policy design

Flow Network Security works hand in hand with Prism Central categories. Instead of writing fragile rules tied to dozens of static IP addresses, administrators tag VMs with logical categories such as:

- `AppType:Payments`
- `AppTier:Web`, `AppTier:App`, `AppTier:DB`
- `Environment:Production`, `Environment:Development`

A single Application Security Policy secures the `AppType:Payments` group, explicitly allowing HTTPS (TCP 443) inbound to `AppTier:Web`, permitting only application API ports from `Web` to `App`, and allowing SQL traffic only from `App` to `DB`. When a new web server deploys with the same categories, Flow applies the exact same rules immediately.

### Policy types in Flow Network Security

Flow supports multiple policy types to address distinct operational needs:

- **Application Security Policy:** Governs inbound, intra-app tier-to-tier, and outbound traffic around a specific application group.
- **Isolation Policy:** Blocks all communication between two specified categories (for example, preventing `Environment:Development` VMs from communicating with `Environment:Production` VMs).
- **Quarantine Policy:** Instantly isolates a suspected compromised VM from the network while keeping optional forensic access open for incident response teams.

### Monitor mode versus Enforce mode

Never switch a newly authored security policy straight to Enforce mode on a live production application. Flow provides two operational modes:

- **Monitor Mode:** Logs and visualizes detected traffic flows matching (and violating) the draft policy without dropping any packets. Operators review discovered flows, confirm undocumented dependencies such as backup agents or NTP servers, and refine allowed rules safely.
- **Enforce Mode:** Actively allows only explicitly permitted traffic and drops unauthorized connections.

Always run new production policies in Monitor mode long enough to capture periodic jobs (daily backups, batch reports, monitoring polls) before switching to Enforce mode.

### Policy precedence and emergency quarantine

Know how Flow evaluates conflicting policies. Quarantine policies take immediate priority to contain active threats, isolating a VM before broad allow rules apply. Isolation policies also override general intra-app allowances where explicitly configured. Document who holds RBAC permission to apply Quarantine policies or flip Enforce modes so incident responders can act swiftly during an active ransomware outbreak without weakening daily change control.

When auditing Flow policies for compliance reviews, export the active policy summary and confirm every regulated application tier has an explicit Enforce-mode rule with no orphaned or overly broad `allow any` exceptions left behind from troubleshooting. Review denied flow logs regularly with application owners to catch misconfigured clients or unauthorized lateral scan attempts early. Combine microsegmentation with regular patching, least-privilege IAM, and immutable backups to achieve resilient defense in depth across every managed AHV cluster.

| Flow policy type | Primary goal | Operational impact |
|---|---|---|
| Application Security Policy | Tier-to-tier least-privilege rules | Allows only approved inbound, intra-tier, and outbound flows |
| Isolation Policy | Hard boundary between environments | Blocks traffic between two category groups (such as Prod vs Dev) |
| Quarantine Policy | Incident containment | Immediately isolates suspected compromised VMs |
| Monitor Mode | Safe rule discovery and testing | Observes and logs flows without dropping traffic |
| Enforce Mode | Active zero-trust protection | Blocks all unapproved flows at the host vNIC |

## How it works in practice

Implement microsegmentation for the three-tier payments application safely using these steps:

1. Verify Flow Network Security is enabled and licensed in Prism Central, and confirm all target VMs run on managed AHV clusters.
2. Assign consistent categories to every VM in the application: `AppType:Payments` plus the matching `AppTier` (`Web`, `App`, or `DB`).
3. Create an Application Security Policy targeting `AppType:Payments` with tiered allow rules for expected ports (web 443, app API, database port) plus required infrastructure services (DNS, NTP, backup, SIEM).
4. Save and apply the policy in **Monitor mode** first.
5. Observe the Flow traffic visualization map over several days, including scheduled backup windows and reporting jobs. Identify and approve any legitimate missed flows.
6. During a scheduled change window, transition the policy from Monitor mode to **Enforce mode**.
7. Test application functionality and verify that prohibited lateral traffic (such as Web directly reaching DB) is actively blocked. Document the policy baseline and confirm incident responders know how to apply the Quarantine policy if an alert triggers.

### Review flows before tightening policy

Use the policy review as an evidence exercise. A flow that appears in Monitor mode is not automatically a required business dependency. Confirm the source and destination categories, protocol, port, time, and owning service with the application or platform owner. A weekly backup connection may be legitimate even when it is absent from a short daytime observation. A repeated connection from a web tier directly to a database tier may instead be an application defect or an overly broad client configuration. The distinction comes from workload purpose and change records, not from volume alone.

Suppose a proposed policy records a web VM reaching a database service on TCP 5432 during a scheduled reporting window. One explanation is that the application uses a documented reporting path. Another is that the web VM has an old job or unintended credentials. Before allowing it, ask the owner to identify the process, compare the time with the batch schedule, and check whether an application tier is expected to broker the request. If the owner confirms the web node is an obsolete client, remediate that client rather than expanding the rule. If the path is approved, scope the rule to the appropriate source category, destination category, and service, then observe the updated policy again.

Category accuracy deserves the same care as rule syntax. A correct policy cannot protect a VM that is missing its production category, and a VM assigned an overly broad category can inherit permissions intended for another service. Compare the inventory with Prism Central membership before enforcement. Include newly built instances, recovery copies, and VMs moved between environments. Establish an owner for category changes so the label remains part of the workload lifecycle instead of a one-time migration task.

Change enforcement in a window with an agreed validation plan. Check user-facing transactions, health probes, DNS, NTP, backup, monitoring, and management access. Keep the prior policy state and the rollback authority clear. If a necessary flow is denied, use the event details to identify the exact source, destination, and service. Restore service through a narrowly scoped, reviewed rule or return to the last approved mode while investigating. Do not solve an isolated denial with a broad allow rule that hides the cause and opens unrelated paths.

:::predict During Monitor review, a web category member reaches a database on TCP 5432 only during a weekly report. The service owner cannot identify the process, and the documented design says database access comes from the application tier. Should the operator add a permanent web-to-database allow rule?
No. Keep the flow under investigation and have the owner identify or remove the unexpected client. The observed schedule alone does not establish a valid dependency, while the documented tier design assigns database access to the application category. Add a scoped rule only if the owner confirms a required exception and its source is corrected in the policy record.
:::

:::warning Common pitfalls
- **Switching directly to Enforce mode in production.** Skipping Monitor mode almost always breaks undocumented dependencies like backup agents, log shippers, or directory lookups.
- **Using static IP addresses instead of categories.** IP-based rules break whenever VMs rebuild, scale out, or change subnets; categories follow the workload.
- **Forgetting shared infrastructure services.** Allow DNS, NTP, Active Directory, backup, and monitoring paths explicitly before tightening application tiers.
- **Putting unrelated workloads under an overly broad category.** Over-generic tags accidentally expose sensitive services or block valid traffic across apps.
- **Ignoring Flow policy RBAC.** Restrict edit and disable rights to authorized security engineers to prevent accidental policy removal.
:::

:::exam-lens Exam focus
- Explain how Flow Network Security delivers distributed stateful firewalling directly on AHV hosts without hairpinning or guest agents.
- Distinguish Application Security, Isolation, and Quarantine policies and know their operational intent.
- Always recommend Monitor mode before Enforce mode to discover real dependencies safely.
- Understand how Prism Central categories allow security rules to follow VMs across live migrations and scaling events.
:::

## Summary

- Flow Network Security embeds a distributed stateful firewall into AHV hosts to stop unauthorized east-west lateral movement.
- Categories tie security policies directly to workload identity rather than fragile IP addresses.
- Use Application Security policies for tier-to-tier rules, Isolation policies to separate environments, and Quarantine policies for threat containment.
- Validate every production policy in Monitor mode before enabling Enforce mode.
- Remember to account for DNS, NTP, backup, and monitoring flows when designing strict allowlists.
