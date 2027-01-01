---
id: crisc-l-4A3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A3]
title: "Operations management: where risk decisions meet the change window"
summary: "Shows how change records, configuration baselines, incidents, problems, patching, and DevOps practices provide risk evidence, and how to turn that evidence into owners and treatment decisions."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["operations management (e.g., change management, assets, devops, problems, incidents)"]
  - url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
    title: "NIST SP 800-128, Security-Focused Configuration Management"
    checked: 2027-01-01
    expect:
      - "security-focused configuration management of information systems"
      - "configuration management concepts and principles"
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "NIST SP 800-61 Rev. 3, Incident Response Recommendations"
    checked: 2027-01-01
    expect:
      - "incorporating cybersecurity incident response recommendations and considerations throughout their cybersecurity risk management activities"
      - "improve the efficiency and effectiveness of their incident detection, response, and recovery activities"
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "NIST SP 800-40 Rev. 4, Enterprise Patch Management"
    checked: 2027-01-01
    expect:
      - "patching as a critical component of preventive maintenance for computing technologies"
      - "enterprise patch management is the process of identifying, prioritizing, acquiring, installing, and verifying the installation of patches, updates, and upgrades throughout an organization"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Riverbend Payments repeats an outage

Riverbend Payments processes card settlements for small merchants. An engineer applies an emergency firewall change to restore a failing payment gateway, and the change is never recorded in the change calendar. Two weeks later the same rule blocks a batch settlement job, and the incident team spends six hours finding the cause. The problem record from the first outage is still open, and the monthly patch report shows 38 percent of internet-facing servers behind on critical updates. The risk committee asks why three operational failures share one theme, so the practitioner pulls the change tickets, baseline, and incident timeline onto one page.

:::

## Operations is where risk becomes observable

A risk register describes what could happen. Operations records show what is happening. The gap between the two is where most information system risk lives: a change that skipped testing, a server that missed four patch cycles, an incident that returns every month because nobody owns the cause, a configuration item that exists in production but not in the asset inventory.

This objective asks you to read operational records as risk evidence. You do not need to run the service desk. You need to know which signals deserve a risk entry and which show a control failing.

NIST SP 800-61 Revision 3 places incident response inside cybersecurity risk management. An incident is evidence about a threat, a vulnerable process, or a control that did not work. NIST SP 800-128 treats security-focused configuration management of information systems as part of wider configuration management, with the goal of adequate security and reduced risk while business functionality still works. A locked-down server that breaks the settlement job is not a success.

## Change management: approval is not the same as control

Every change record answers two questions: what will change, and who agreed to it. A mature process answers four more: what could go wrong, how the change was tested, how it will be reversed, and who verified the result.

The common failure is a policy that stops at approval. A board approves a firewall rule, the engineer applies a slightly different rule because the ticket was vague, and nobody updates the baseline. Two weeks later a batch job fails and the incident team spends six hours finding a problem the change record already describes.

Emergency changes bypass the normal path by design. The risk is that an emergency change never returns to the normal path: no retrospective review, no test evidence, no baseline update, and no time limit on the temporary fix. Every emergency change should create a follow-up task with an owner and a date. The task closes only when the permanent configuration is recorded and verified.

Change management governs the transition from one state to another. Configuration management identifies what exists, records its approved state, and detects differences. You need both. A change record without a baseline cannot prove what production actually runs.

## Configuration baselines expose the drift

A baseline is the approved configuration of an asset or service: operating system version, patch level, network rules, installed agents, account settings, certificates, and supporting cloud resources. Drift is the difference between that baseline and reality. NIST SP 800-128 describes configuration management concepts and principles that support the security controls in SP 800-53. Look for four things:

1. Scope: which assets and services are covered, and which are missing from the inventory.
2. Baseline: what the approved state is, who owns it, and when it was reviewed.
3. Detection: how drift is found, how quickly, and whether the alert reaches someone who can act.
4. Response: how exceptions are approved, how long they last, and how the baseline is restored.

An asset outside the inventory cannot be baselined, patched, or risk-assessed. The table below shows how operational signals translate into risk questions.

| Operational signal | What it may indicate | Risk question to ask |
|---|---|---|
| Emergency changes rising | Normal process is too slow or bypassed | Which changes skipped testing, and who accepted the risk? |
| Repeated incidents on one service | Problem record is not driving a cause fix | Is the underlying cause funded and owned? |
| Patch coverage below target | Prioritization or maintenance window failure | Which missing patches are exploitable, and what is the exposure? |
| Drift above threshold | Baseline not enforced or detection is late | What changed, when, and was it authorized? |

## Incidents, problems, and the funding decision

An incident is an event that interrupts or reduces the quality of a service. The immediate job is to restore service. A problem is the investigation of why the incident happened. The immediate job is to remove the cause.

An incident can close in two hours when service returns. The problem may stay open for months because the fix needs money, a vendor change, or a redesign. That open problem is a risk record waiting to be written. When the same service fails five times in a quarter, the organization is paying for an unfunded cause. Ask three questions of every recurring incident: what is the common cause, what control would prevent it, and what decision is needed to fund that control. If the answer is "the team is aware", the risk is being accepted by default. Default acceptance is still acceptance, but nobody signed it.

:::predict A payment service has 11 incidents in six months. Each is closed within two hours, and the monthly availability report shows 99.5 percent. The problem record has no owner. Is the operational risk under control?

No. Fast restoration measures one capability, not the risk. The repeated incidents show a cause that is still present, and no owner is funded to remove it. The next incident may arrive during a peak period when two hours is too long. Record the cause, assign an owner, and ask for a treatment decision.

:::

## Patching and DevOps: preventive maintenance at delivery speed

NIST SP 800-40 Revision 4 describes enterprise patch management as identifying, prioritizing, acquiring, installing, and verifying updates across the organization. It treats patching as a central piece of routine preventive care for computing technology, not as a standalone security project.

The risk question is not whether every patch was installed by a date. It is which vulnerabilities remain on which assets, what an attacker could do with them, and what compensating control exists in the meantime. A critical patch on an isolated test server is less urgent than a medium patch on an internet-facing payment gateway. A patch that failed because the server has not rebooted is still missing, even if the patch tool reports success. An exception without an expiry becomes a permanent gap with a polite explanation.

In a DevOps pipeline, the change record is the pipeline log. Automated tests, dependency scanning, code review, and production approval become part of the delivery path. The control objective stays the same: authorized, tested, reversible, and recorded change. The risk is a bypass path with no log and no review, or one engineer who can write, approve, and deploy without an independent check.

## A worked example: Riverbend's three failures on one page

The practitioner builds a timeline. Fourteen incidents in five months, eleven within 48 hours of a firewall change. Nine changes were emergency changes, and none had a recorded rollback test. The gateway baseline had not been updated since the previous quarter. The patch report showed 38 percent of internet-facing servers missing a critical update, and two problem records were more than 120 days old.

| Finding | Risk statement | Owner | Treatment | Review date |
|---|---|---|---|---|
| Emergency firewall changes bypass review | An untested rule can block settlement traffic | Network manager | Add peer review and a baseline update within one business day | 30 days |
| Baseline not updated after changes | Production differs from the approved state | Platform lead | Automate baseline capture and drift alert | 90 days |
| Critical patches missing on internet-facing hosts | A known vulnerability can be exploited before the next patch window | Infrastructure manager | Tier the hosts, shorten the window, and record exceptions with expiry | 30 days |

Each treatment has an owner and a review date.

:::exam-lens Connecting daily operations to risk and control decisions

Daily operations generate signals that need to be connected to risk and control decisions. Check that you can separate an incident from a problem, a change approval from a change control, a configuration baseline from an asset inventory, and a patch deployment from a verified patch installation. The decision is to trace the signal to a cause, an owner, and a treatment. Common confusions include treating fast incident closure as proof of low risk, treating the change ticket as proof that the change was tested, and treating a patch tool report as proof that the update is active.

:::

## Back to Riverbend's risk committee

The one-page view changes the conversation: the committee asks which change path allows an untested rule into production, and problem records get owners. The patch report gets asset tiers, and the baseline update becomes part of change closure.

Operations management makes risk visible while there is still time to act. That is the practitioner's contribution: turning incident tickets, change records, patch gaps, and open problems into decisions.
