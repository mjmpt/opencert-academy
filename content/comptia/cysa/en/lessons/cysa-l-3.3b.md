---
id: cysa-l-3.3b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-3.3]
lang: en
title: "Incident response techniques: containment, eradication and recovery"
summary: "How to choose and apply containment methods (isolation, segmentation, account and credential actions), remove attacker footholds, rebuild and restore safely, validate recovery, and monitor for the attacker's return."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "SP 800-61 Rev. 3, Incident Response Recommendations and Considerations for Cybersecurity Risk Management (NIST)"
    checked: 2026-11-24
    expect: ["incident response"]
  - url: https://csrc.nist.gov/pubs/sp/800/86/final
    title: "SP 800-86, Guide to Integrating Forensic Techniques into Incident Response (NIST)"
    checked: 2026-11-24
    expect: ["forensic"]
  - url: https://attack.mitre.org/
    title: "MITRE ATT&CK"
    checked: 2026-11-24
    expect: ["tactics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The engineering firm's investigation confirms that an attacker used a leaked service account password over VPN, dumped credentials on a file server, and moved to three other servers, including a domain controller. The incident commander now needs a containment and eradication plan that actually removes the attacker, not just the malware that was found, and a recovery plan that brings services back without letting the attacker in again.
:::

## What you need to know

### Containment methods

| Method | Example | Trade-off |
|---|---|---|
| Host isolation | EDR network containment, unplug, quarantine VLAN | Stops spread; host unavailable |
| Segmentation | Firewall rules between zones, block lateral protocols (SMB, RDP, WinRM) | May affect operations |
| Account actions | Disable accounts, reset passwords, revoke sessions and tokens | Users locked out temporarily |
| Network blocks | Block C2 domains and IPs at proxy, DNS and firewall | Attacker may switch infrastructure |
| Service shutdown | Take a compromised application offline | Business impact |
| Removal from load balancer | Drain a compromised web server | Reduced capacity |

**Short-term containment** stops immediate damage; **long-term containment** keeps systems usable with temporary controls while eradication is prepared. Coordinate containment so the attacker does not notice partial actions and change tactics; for advanced intrusions, teams sometimes plan a single coordinated "eviction" at a chosen time.

### Eradication

Eradication removes every foothold:

- Malware, web shells, scheduled tasks, services, registry run keys and other **persistence**.
- **Attacker-created accounts**, added group memberships, API keys, OAuth app consents and mailbox rules.
- **Compromised credentials**: reset passwords for affected users and service accounts; in Active Directory compromises, reset privileged accounts and rotate the KRBTGT account password twice, following vendor guidance.
- The **initial access vector**: patch the vulnerability, close the exposed service, enforce MFA on the VPN.

Use the timeline and ATT&CK mapping to check each tactic the attacker used, so nothing is missed.

### Recovery

- **Rebuild** compromised systems from known-good images rather than cleaning them when trust is low.
- **Restore data** from backups taken before the compromise, after scanning them.
- **Harden** systems before returning them: patches, configuration baselines, removal of unnecessary access.
- **Validate**: test functionality, check for indicators of compromise, compare file integrity.
- **Monitor** closely for weeks: watch for the attacker's known indicators and techniques.
- **Return to normal** in stages, starting with the least risky services.

### Compensating controls during recovery

When a permanent fix takes time (for example, a vendor patch not yet available), use **compensating controls**: virtual patching on a WAF or IPS, extra monitoring, restricted access, or temporary service limits.

### Communication

Keep stakeholders informed about the status, expected restoration times and any user actions such as password resets. Coordinate with legal on what can be said externally.

### Verifying the attacker is gone

Recovery is not finished when systems come back online. For several weeks, run targeted hunts for the attacker's techniques and indicators, review privileged group changes daily, watch for new persistence on rebuilt hosts, and alert on sign-ins from the attacker's known infrastructure. Compare post-recovery baselines with the clean images to spot unexpected changes. If indicators reappear, treat it as a new incident linked to the old one and review what eradication missed.

### Lessons for containment speed

Measure how long each containment step took and what slowed it down: missing EDR on some servers, no pre-approved authority to disable service accounts, unclear network ownership. Each delay becomes an improvement item, such as pre-approved containment actions for common scenarios, which shortens the next response.

### Cloud and SaaS specifics

In cloud environments, containment uses security groups, network ACLs and identity policies rather than cables. Revoke access keys, rotate secrets, remove malicious IAM roles or OAuth app grants, and check for resources the attacker created in other Regions, such as cryptomining instances.

## How it works in practice

```text
Containment (Day 1)
  - Isolate FS-01, FS-02, APP-01 via EDR; restrict DC-02 to admin VLAN only
  - Disable svc-backup; block attacker VPN source IPs; require MFA on VPN for all users
  - Block SMB/RDP between server VLANs except from admin jump hosts
Eradication (Day 2-3)
  - Hunt for persistence across all servers: scheduled tasks, services, WMI subscriptions
  - Remove 2 attacker accounts found in AD; remove "Domain Admins" from svc-backup
  - Reset all privileged and service account passwords; rotate KRBTGT twice, 10 hours apart
  - Patch the VPN appliance; review VPN logs for other suspicious logins
Recovery (Day 3-7)
  - Rebuild FS-01, FS-02, APP-01 from gold images; restore file data from pre-13:30 backup
  - DC-02: rebuild and re-promote after cleanup verification
  - Monitoring: alerts on svc-backup, attacker IPs, LSASS access, new admin group members
Validation
  - Purple team re-runs credential dumping and lateral movement techniques -> detected and blocked
```

Check for new local administrators and scheduled tasks during eradication:

```text
PS> Get-LocalGroupMember -Group "Administrators"
PS> Get-ScheduledTask | Where-Object {$_.Date -gt (Get-Date).AddDays(-14)}
```

### When to escalate eradication

If the attacker reached domain controllers or identity providers, the whole identity system may be untrustworthy. Such cases often need specialist help, a full identity recovery plan and, sometimes, rebuilding the directory. Decide early whether internal resources are enough.

### Final checks before closing

Before the incident is closed, confirm that every affected credential was reset, every rebuilt system is in the monitoring tools, backups of the restored systems are working again, and the initial access vector is fixed and tested. Record each check with its date and owner in the case.

Only then does the incident commander sign off the case, with a short closure note that links to the final report and the list of open improvement actions.

### Worked example: contain, verify, then widen scope

A monitoring alert on an internal application server is corroborated by an unusual account sign-in. The service owner confirms that a customer workflow is slow, and identity records show the account also accessed a second managed host. The incident lead records the facts separately from the hypothesis that both hosts share a cause. The account owner confirms the account is not part of a scheduled maintenance task.

The response team checks the incident plan for authority to suspend the account and isolate a server. It preserves the relevant identity, endpoint, and application records first, then asks the designated approver to authorize the least disruptive effective action. The account is suspended and active sessions are revoked through approved administration tools. Operations isolates the first host from normal service under the documented change authority. The team monitors the customer workflow and gives the service owner a clear status update.

Containment is not complete when the alert stops. Analysts review the second host, related account activity, and service logs for evidence of continuing access. If the second host shows matching activity, the incident scope is updated and the same approval process is applied. If it does not, the team records which sources were checked and the time range. This avoids both premature closure and an unsupported claim that every system is affected.

Eradication follows the confirmed cause and scope. Responders remove unauthorized access, correct the underlying weakness, and verify the result before recovery. Recovery restores service from trusted sources with heightened monitoring. The case records each action, approval, effect, and evidence reference so another responder can understand the decision later.

:::predict A server alert is confirmed, the service owner reports customer impact, and responders see the same account on a second managed host; what containment decision should be prepared?
Treat both hosts and the account as a developing scope, preserve relevant records, and present the incident commander with bounded options that reduce risk while accounting for service impact. Confirm which actions are authorized, who can approve them, and what evidence should be captured first. Disabling an account or isolating a host may be appropriate under the plan, but the choice depends on current access, business need, and evidence requirements. Recheck the second host after each action and document the reason and result. Do not equate removing one visible artifact with removing the underlying cause.
:::

:::warning Common pitfalls
- **Removing only the malware** while attacker accounts and credentials remain.
- **Partial containment** that alerts the attacker and triggers destructive actions.
- **Restoring from backups taken after the compromise.**
- **Returning systems to service without hardening and monitoring.**
- **Forgetting the initial access vector**, so the attacker walks back in.
:::

:::exam-lens Exam focus
- Choose containment methods such as isolation, segmentation, account actions and network blocks.
- Plan eradication of persistence, accounts, credentials and the initial access vector.
- Recover by rebuilding, restoring clean backups, hardening, validating and monitoring.
- Use compensating controls when permanent fixes are delayed.
:::

## Summary

- Contain quickly, but coordinate to avoid tipping off the attacker.
- Eradicate every foothold, not just the malware found first.
- Reset compromised credentials, including service and privileged accounts.
- Rebuild from known-good images and restore clean backups.
- Monitor closely after recovery and validate with testing.
