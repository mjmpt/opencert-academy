---
id: sp8-l-1.2
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-1.2]
lang: en
title: "\"Change management and security: CAB, impact analysis, backout plans and version control\""
summary: "Why uncontrolled change causes outages and breaches, the steps of a sound change process and the technical side effects to plan for."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "SP 800-128, Guide for Security-Focused Configuration Management (NIST)"
    checked: 2026-11-24
    expect: ["configuration management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

On a Friday evening an engineer at an online retailer updates the TLS settings on the main load balancer to remove old cipher suites. He tests from his laptop and goes home. By Saturday morning the payment provider's callback service cannot connect, orders stick in "pending", and the help desk gets 300 complaints. Nobody approved the change, nobody knew which systems depended on the old ciphers, and there was no written backout plan. On Monday the IT director opens a ticket: "Put a change management process in place that security and operations both follow."

## What you need to know

### Why change management is a security control

Most outages and many breaches start with a change. A firewall rule opened "for a test" and never closed. A patch that disabled a logging agent. A configuration pushed to the wrong environment. Change management makes changes visible, reviewed, tested and reversible. NIST SP 800-128 ties this to security-focused configuration management: you define a secure baseline, control changes to it, and monitor for drift.

### The business processes

- **Approval process**: a request describes what changes, why, when and who does it. Someone with authority approves it before work starts.
- **Ownership**: every system has an owner who accepts the change and its risk. The engineer does the work. The owner is accountable.
- **Stakeholders**: everyone affected. For the TLS change that includes the payments team, the partner who calls the API, and customer support.
- **Impact analysis**: what could break, how many users are affected, and what security effect the change has. It should list dependencies.
- **Test results**: evidence that the change works in a test or staging environment that matches production closely enough.
- **Backout plan**: the exact steps to undo the change, and the trigger for using them.
- **Maintenance window**: an agreed time when changes are allowed, usually low traffic, with staff available.
- **Standard operating procedure (SOP)**: the written steps for repeatable changes, so they are done the same way every time.

Many organizations use a **change advisory board (CAB)** to review normal changes. Pre-approved **standard changes** (low risk, well understood) skip the board. **Emergency changes** follow a fast path but are documented and reviewed afterwards.

### Technical implications

Changes have side effects that a good request lists in advance:

- **Allow lists and deny lists**: a new server IP may need adding to firewall or application allow lists. A removed IP may still sit on them.
- **Restricted activities**: some changes are only allowed in the window or only by certain roles.
- **Downtime**: does the service stop? For how long?
- **Service and application restarts**: a restart can reset settings, drop sessions or fail to come back.
- **Legacy applications**: old systems may depend on old protocols or ciphers, as the retailer found.
- **Dependencies**: services that call the changed system, or that it calls.

### Documentation and version control

- **Update diagrams** after the change, so the next responder sees the real network.
- **Update policies and procedures** if the change alters how work is done.
- **Version control** keeps configuration files, scripts and infrastructure code in a repository. Every change has an author, a time, a reason and a diff. You can roll back to a known good version.

### Baselines and drift

A change process only works if you know what "normal" looks like. A **secure baseline** is the approved configuration of a system type: which services run, which ports are open, which settings are hardened. NIST SP 800-128 treats the baseline as the reference point for every later change. Each approved change updates the baseline. Anything that differs from the baseline without a matching change record is **drift**, and drift is a security finding. It may be a quick fix someone forgot to log, or it may be an attacker who changed a setting. Configuration monitoring tools compare live systems with the baseline on a schedule and raise an alert on any difference. The alert is then matched against open change tickets. No ticket means an investigation.

### Who signs off on what

Security has a defined role in the process. The security team reviews normal changes that touch authentication, encryption, network exposure, logging or data handling. It can ask for extra tests or reject the change. Operations reviews the effect on availability. The owner weighs both and decides. Separating these roles stops one person from both making and approving a risky change, which is a form of separation of duties.

### Change types compared

| Type | Approval | Example | Review |
|---|---|---|---|
| Standard | Pre-approved template | Add a user to a security group | Periodic sample |
| Normal | CAB or owner before work | Change TLS settings on a load balancer | Before and after |
| Emergency | Fast approval by a named authority | Block an actively exploited port | Documented and reviewed after |

## How it works in practice

The IT director's team writes a change request template and replays the failed TLS change through it.

```text
Change ID:        CHG-2041
Title:            Remove TLS 1.0/1.1 and CBC ciphers on lb-web-01
Owner:            E-commerce platform owner
Requested by:     Network engineer
Type:             Normal (CAB review Tuesday)
Window:           Sunday 02:00-04:00 UTC
Impact analysis:  Clients that only support old ciphers will fail.
                  Dependencies: payment callback service, mobile app v3.x,
                  partner stock API. Payment provider confirmed TLS 1.2 support
                  on 2026-11-20 (ticket attached).
Test results:     Staging lb tested with provider sandbox: callbacks OK.
Security effect:  Removes protocols with known weaknesses. Reduces risk.
Backout plan:     Re-apply config version a41f2c from Git; reload lb (90 s).
Backout trigger:  Payment callback errors > 2% for 10 minutes.
Docs to update:   TLS standard, network diagram, runbook RB-17.
```

### Using version control for the backout

The load balancer configuration lives in a Git repository. The engineer commits the change on a branch, a second engineer reviews the diff, and the pipeline deploys it. If the trigger fires, rolling back is one command:

```text
git revert 7c19e0b
git push origin main     -> pipeline redeploys the previous config
```

### Checking dependencies before approval

The CAB asks one question the engineer missed on Friday: "Who connects to this load balancer?" The flow logs and the API gateway logs list the partner and the payment provider. Each gets a notice a week ahead. The change then goes ahead on Sunday with no customer impact.

## Common pitfalls

- **Testing only from your own machine.** Test from the clients that matter, including partners and old apps.
- **No backout trigger.** A backout plan without a clear trigger leads to long debates during an outage. Write the metric and the threshold.
- **Skipping the after-review of emergency changes.** Emergency changes are where unreviewed risk hides.
- **Forgetting allow lists and firewall rules** when IP addresses or hostnames change.
- **Not updating diagrams and runbooks.** The next incident team works from wrong information.
- **Treating version control as optional for network devices.** Configurations are code. Keep them in a repository.

## Exam focus

- Given a scenario, identify the missing part of a change process: approval, impact analysis, test results, backout plan or maintenance window.
- Explain why ownership and stakeholder notice matter for security.
- Recognize technical effects of a change: restarts, downtime, legacy dependencies and allow list updates.
- Explain how documentation updates and version control support security and recovery.

## Summary

- Change management makes changes visible, reviewed, tested and reversible.
- A request needs an owner, stakeholders, impact analysis, test results, a backout plan and a window.
- Standard changes are pre-approved, normal changes go to review, emergency changes are reviewed afterwards.
- Plan for restarts, downtime, dependencies, legacy systems and allow list updates.
- Keep diagrams, procedures and configuration under version control.
