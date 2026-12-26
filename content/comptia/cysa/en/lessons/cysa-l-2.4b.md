---
id: cysa-l-2.4b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.4]
lang: en
title: "Building a vulnerability management program"
summary: "The life cycle, roles, policies, metrics and handling of special cases that turn scanning into a working program."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-23
    expect: ["patch management"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls (CIS)"
    checked: 2026-11-23
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
    title: "SP 800-30 Rev. 1, Guide for Conducting Risk Assessments (NIST)"
    checked: 2026-11-23
    expect: ["risk assessments"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Two years ago the company bought a scanner. Today the scanner produces a report each month that goes to a shared mailbox nobody reads. The auditor asks who owns remediation, what the targets are and how you know the number of critical findings is falling. There is a tool, but there is no program. This lesson explains what turns scanning into a vulnerability management program: roles, policy, cycle, metrics and handling for awkward cases.
:::

## What you need to know

### The cycle

A program repeats these stages, in a loop.

1. **Discover assets.** Maintain the inventory. No inventory, no program.
2. **Scan and assess.** Choose methods and schedules for each asset class.
3. **Analyze and prioritize.** Validate findings, apply risk context.
4. **Treat.** Patch, mitigate, isolate, accept or remove.
5. **Verify.** Rescan to confirm.
6. **Report and improve.** Share metrics, review exceptions, adjust the process.

### Roles and responsibilities

| Role | Responsibility |
| --- | --- |
| Security (vulnerability team) | Scanning, validation, prioritization, reporting, policy |
| System and application owners | Remediation, testing, exceptions requests |
| IT operations | Deployment, change windows, rollback |
| Development teams | Fix code, update libraries |
| Management | Set risk appetite, approve exceptions, fund work |
| Compliance and audit | Verify evidence and adherence |

A RACI chart (responsible, accountable, consulted, informed) avoids the classic problem where security finds issues and nobody is accountable for fixing them.

### Policy and service levels

The vulnerability management policy states scope, scan frequency, remediation time by priority, how exceptions work and who approves them. Service level agreements (SLAs) between security and owners set the deadlines. The CIS Critical Security Controls include continuous vulnerability management as a core safeguard, with automated scanning, patch management and prioritized remediation.

### Special cases the objective names

- **Zero-day vulnerabilities.** No patch exists. Use mitigations from the vendor, virtual patching, increased monitoring and network restrictions, and track until a fix ships.
- **Legacy and unsupported systems.** Isolate, restrict, monitor and plan replacement.
- **Third-party and SaaS.** You do not scan or patch their systems. You manage through contracts, security attestations, vendor notifications and your own configuration.
- **Cloud and containers.** Short-lived workloads change faster than a monthly scan. Scan images in the pipeline and at runtime. Fix the image, not the instance.
- **Operational technology.** Patching is rare and risky. Rely on segmentation, passive monitoring and vendor guidance.
- **Mergers and new networks.** Discover and scan acquired assets early. They are an unknown attack surface.
- **Bug bounty and disclosure.** A way for outsiders to report issues. A `security.txt` file or published policy tells researchers where to send reports and sets expectations.

### Metrics

Metrics should drive decisions.

| Metric | Use |
| --- | --- |
| Asset coverage | Share of known assets scanned with credentials in the last period |
| Mean time to remediate by priority | Whether SLAs are met |
| Open findings by age band | Backlog and aging risk |
| Recurrence rate | Fixes that do not stick |
| Exception count and expired exceptions | Governance health |
| Exposure of KEV-listed items | Highest urgency measure |

Choose a few and present trends rather than snapshots.

## How it works in practice

You launch the program in 90 days.

**Days 1 to 30: foundation.**

```text
- Inventory: reconcile network discovery, CMDB, cloud accounts and endpoint management.
  Result: 4,820 assets, 3,970 in CMDB, 850 added; 61 with no owner -> escalate.
- Policy v1: approved by CISO and CIO.
- Roles: system owner named for each of 40 business services.
- Scanner: credentialed profiles built per asset class; coverage baseline measured at 71 percent.
```

**Days 31 to 60: operate.**

```text
- Weekly scan cycle; P1 and P2 findings opened as tickets automatically, assigned by asset owner.
- SLA table published:
    P1 48 hours   P2 7 days   P3 14 days   P4 30 days   P5 90 days
- Weekly 30-minute review with IT operations on P1 and P2 items.
- Exception process live: form, approver, expiry, compensating controls required.
```

**Days 61 to 90: improve.**

```text
- Dashboard: coverage 93 percent, P1 SLA met 88 percent, 14 expired exceptions.
- Root cause: 60 percent of recurring findings come from two base images; fixed in the build pipeline.
- Executive report: backlog of criticals down from 410 to 126; KEV exposure down to 2 items with approved exceptions.
```

**A sample ticket automation** (generic):

```text
when finding.priority in ("P1","P2") and finding.status == "new":
    owner = cmdb.owner(finding.asset)
    ticket.create(assignee=owner, due=now + sla[finding.priority],
                  title=f"{finding.cve} on {finding.asset}",
                  body=finding.evidence + finding.solution)
    notify(owner.manager if finding.priority == "P1")
```

**Public disclosure.** You publish a `security.txt` at `/.well-known/security.txt` with a contact address and a policy URL, as RFC 9116 describes, and set an internal rule for triaging external reports within two working days.

### Handling a report from an outside researcher

A researcher emails the address in `security.txt` and says the customer portal leaks order data through an unauthenticated API endpoint. The program should already know what to do.

1. **Acknowledge** within the promised time, thank the reporter and ask for reproduction steps if missing. Do not threaten legal action against good-faith research that follows your policy.
2. **Validate** in a test environment, rate it with CVSS and context, and decide the priority.
3. **Assign** the fix to the development team with the same SLA clock as an internal P1 or P2 finding.
4. **Fix and verify**, then confirm with the reporter.
5. **Check for exploitation.** Search access logs for earlier use of the endpoint. If personal data was exposed, hand the case to the incident response and privacy teams, because legal notification clocks may start.
6. **Close with lessons.** Why did testing miss it? Add a regression test and a pipeline check.

### Quarterly program review

Once a quarter, the vulnerability lead and the IT director look at the same short list: coverage by asset class, the five oldest critical findings and their owners, exceptions expiring within 30 days, recurring findings by root cause, and scanner health (failed authentications, stale plugins, unreachable segments). Decisions are written down: extend or drop an exception, fund a base image rebuild, change a SLA. Reviews that produce no decisions are status meetings, and they stop being attended.

### Program maturity

| Level | Signs |
| --- | --- |
| Ad hoc | Occasional scans, no owners, results by email |
| Defined | Policy, schedule, owners, SLAs |
| Managed | Metrics, exceptions, automation, pipeline scanning |
| Optimized | Risk-based ranking with threat intelligence, continuous coverage, feedback to engineering |

### Worked example: diagnose a misleading improvement

At the quarterly review, the security manager sees that open findings fell by one third. The dashboard suggests progress, but the endpoint team recently changed its authentication method and two cloud accounts were excluded during a migration. The manager compares the scan results with the approved asset inventory and notices that coverage dropped at the same time as the finding count. The first task is to determine whether the missing assets are retired, moved, or simply no longer assessed.

The asset owners confirm that one old test segment was decommissioned. The cloud platform team says the two accounts still host production workloads, so their absence is a coverage gap. The manager assigns an owner to restore scanner access using the approved credential process and records the dates when the accounts became invisible. Findings from the covered systems remain valid, but the total cannot be compared directly with the prior quarter until the scope is understood. The report states the actual coverage change beside the finding trend.

The program then checks the other stages of its lifecycle. Asset discovery identifies what exists. A policy sets assessment frequency and ownership. Scanning produces observations, which analysts validate and prioritize. Remediation teams apply patches or approved controls. A comparable rescan checks the result, while governance reviews overdue items and exceptions. If any stage loses an owner, the process can stall even when scan tools continue to run.

For the restored accounts, the security team validates a small authorized sample before scheduling full assessment. The cloud owner reviews the findings and confirms service context. Each accepted item receives a ticket, risk-based due date, and remediation owner. After changes, the team rescans the same resources and records whether the original finding cleared. If it persists, the owner and analyst investigate the configuration and scanner evidence together rather than repeatedly closing and reopening the ticket.

The quarterly summary separates coverage, new findings, validated closures, age of overdue work, recurrence, and exceptions nearing expiry. The manager explains that the initial drop was partly caused by missing visibility, then reports the improvement after coverage returned. This provides a more reliable account to leadership and gives the next review a clear baseline. The team can now ask whether remediation is getting faster without hiding the systems that need attention.

:::predict A monthly scan shows fewer findings, but several business units stopped reporting assets to the scanner. Has the vulnerability program improved?
Not enough evidence supports that conclusion. Compare scan coverage with the asset inventory, identify missing segments and owners, then restore authorized coverage before interpreting the lower count. Report both the finding trend and the percentage of known assets assessed. A smaller total can reflect reduced visibility rather than reduced risk, so treat coverage as a program metric alongside remediation time and recurring findings.
:::

:::warning Common pitfalls
- **Scanning with no owners.** Findings without an assigned fixer become dashboard decoration.
- **SLAs nobody agreed to.** Targets imposed by security alone fail. Negotiate them with operations and management.
- **Counting findings instead of risk.** A falling total can hide a rising number of KEV items.
- **No exception hygiene.** Permanent exceptions undermine the program.
- **Ignoring cloud and third-party assets.** Attackers do not respect the scanner's scope.
- **Reporting only to security.** Executives and owners need their own views of the data.
:::

:::exam-lens Exam focus
- Describe the stages of the vulnerability management cycle and who does what.
- Explain policies, SLAs, exceptions and metrics as program components.
- Handle special cases: zero-days, legacy systems, third parties, cloud and OT.
- Select metrics that show real progress.
- Tie the program to risk and governance language.
:::

## Summary

- A program is the cycle, the roles, the policy, the SLAs and the metrics, not the scanner.
- Ownership and agreed deadlines decide whether findings get fixed.
- Special cases need special treatment, usually isolation, monitoring and vendor engagement.
- Measure coverage, time to remediate, backlog age, recurrence and exception health.
- Review and improve the process regularly with feedback from engineering and operations.
