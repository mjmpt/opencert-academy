---
id: cism-l-4.b5
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4b5]
title: Eradicate the cause and restore trusted operations
summary: "Remove the incident cause, validate recovery sources, and return service under controlled conditions."
scenario: "A threat actor’s remote tool was removed from servers. The exploited access path remains open, and the team has not verified whether recent backups contain compromised configuration."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident eradication and recovery"]
  - url: https://csrc.nist.gov/pubs/sp/800/61/r3/final
    title: "Incident Response Recommendations and Considerations for Cybersecurity Risk Management"
    checked: 2026-12-31
    expect: ["Incident Response Recommendations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Eradication must address the cause

Eradication removes the threat and the conditions that allowed it to operate. Recovery restores services and information to an acceptable state. Removing a suspicious process is not enough if the attacker can reuse the same credentials or vulnerability. Restoring from an unverified backup can return the threat to production.

The remote tool is gone, but the access path remains open. The response team should determine how the tool was installed, which identity or vulnerability enabled it, and whether persistence remains. Service owners and security responders need to coordinate remediation. The incident lead should ensure the scope includes related systems and credentials.

Do not begin normal recovery until the organization has adequate confidence in the environment. That does not require perfect certainty. It requires a documented basis, trusted recovery sources, tested safeguards, and monitoring for residual indicators. The risk owner should understand any remaining uncertainty.

## Validate recovery sources

Identify which backups, images, configurations, and software versions are suitable for restoration. Check their integrity, provenance, age, and protection. Determine whether the attacker could have changed them or gained access to backup systems. Use separate verification when possible.

A backup job that completed successfully does not prove that the restore point is clean or usable. Test restoration in a controlled environment. Compare configuration with approved baselines. Scan and inspect relevant artifacts. Review timestamps and changes around the incident period. Document what was checked and what remains uncertain.

| Recovery source | Validation question | Evidence |
| --- | --- | --- |
| Backup data | Is it complete and from an acceptable point? | Restore test and integrity result |
| System image | Does it contain known unsafe configuration? | Baseline comparison and inspection |
| Credentials | Could keys or tokens be compromised? | Rotation record and access review |
| Application package | Is the build trusted and current? | Source and release verification |
| Configuration | Does it preserve approved controls? | Change record and security review |

## Remove access and persistence

Containment limits spread. Eradication addresses persistence and cause. Revoke compromised credentials and tokens, close the exploited path, patch or reconfigure affected systems, and review related access. Apply changes in a way that avoids creating a new outage or leaving an alternate route open.

The team should search for related activity across identity, endpoint, network, and application sources. If logs are incomplete, make the limitation visible and expand monitoring after restoration. Do not rely on one malware scan to prove the threat is gone.

Coordinate with suppliers when they control part of the environment. Confirm who performs remediation, which evidence the customer receives, and how the service owner validates the result. A provider saying “fixed” should be supported by scoped facts and a follow-up check.

## Restore in a controlled sequence

Use the dependency-aware recovery plan. Restore foundational services, validate access and configuration, then bring applications and business workflows online. Keep temporary restrictions until the incident lead and service owner approve removal. Avoid reconnecting a restored system to a potentially compromised network path before validation.

Define acceptance criteria. These can include successful service transactions, valid data, expected access restrictions, functioning monitoring, and no known threat indicators. The criteria should match the risk and service. Business owners determine whether operations meet their needs. Security confirms safeguards and unresolved issues are understood.

If the service cannot fully return, define reduced operation. Explain what functionality is unavailable, who accepts the impact, and when the organization will reassess. Continuity staff may manage manual work until the service is restored. Reconcile records produced during alternate operations.

## Monitor after return

Post-recovery monitoring should be stronger where residual uncertainty remains. Watch for renewed access, unusual behavior, configuration changes, and failed controls. Assign an owner to review alerts and define escalation conditions. Monitoring should have a duration or review trigger tied to the incident, not an arbitrary “enhanced” label.

Track remediation tasks, evidence, and residual risks. A restored service may still have open findings. The risk owner should decide whether those findings are acceptable or require additional treatment. Do not equate service availability with incident resolution.

Remove temporary credentials, routes, accounts, and exceptions after the need ends. Reconcile changes made during emergency operations with the normal configuration process. Update asset records and runbooks to reflect the recovered state.

## Apply the exam lens

When asked about recovery, determine whether the cause and persistence were addressed, whether recovery sources are trusted, and whether the business service has been validated. Restore in dependency order and preserve monitoring for unresolved exposure.

A strong answer does not restore from an unchecked image or close the incident when a process disappears. It confirms data and service integrity, assigns residual risk, and removes temporary safeguards only after authorized review.

:::brief Controlled return
The team rotates exposed credentials, closes the access path, and validates a backup in an isolated environment. It restores the service in sequence, tests representative transactions, and maintains heightened monitoring until the incident lead confirms the agreed exit conditions.
:::

## Decide when heightened monitoring can end

Set exit criteria for heightened monitoring before normal controls resume. Criteria may include closure of known persistence paths, validation of credentials, stable service operation, and no new related indicators during a defined observation period. The incident lead and service owner should agree on evidence and authority.

A quiet period does not prove that the threat is gone. Consider whether telemetry is complete and whether attackers could have used an unmonitored path. If visibility is limited, maintain targeted review or explain why the organization accepts that uncertainty. Avoid a fixed duration that ignores incident scope.

After the heightened period, return to routine monitoring gradually if needed. Keep owners informed of residual findings and ensure that temporary restrictions are removed deliberately. Capture the reason for the transition so the post-incident review can evaluate whether the exit decision was sound.


## Worked example: validate a trusted restore

A ransomware incident encrypts the order service and reaches a shared administrator account. The response team isolates affected hosts and preserves logs. Recovery staff identify a backup from before the first suspicious sign-in, but the backup system shares credentials with production. The team treats the restore point as untrusted until it validates provenance and access.

In an isolated recovery environment, staff scan the image, compare its configuration with the approved baseline, and rotate credentials that may have been exposed. They restore identity services before the order application, then test representative orders, access roles, and transaction totals. The service owner checks business records against the last clean reconciliation point.

A monitoring alert appears from a recovery subnet during the test. The incident lead pauses the release, preserves the alert, and finds that a test agent retained an old token. The team removes that token and repeats the validation. The service is not declared recovered merely because the database starts or the image passes a checksum.

Production access resumes after the service owner accepts the test results and security confirms the recovery path is monitored. The incident record keeps the remaining uncertainty and the criteria for ending heightened monitoring.
