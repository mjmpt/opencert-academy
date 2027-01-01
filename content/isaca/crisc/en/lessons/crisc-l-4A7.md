---
id: crisc-l-4A7
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A7]
title: "Recovery plans that match the business, not the server room"
summary: "Shows how to build technology resilience and disaster recovery around business impact analysis, tested recovery objectives, and plans that account for dependencies."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["technology resilience and disaster response/recovery"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2027-01-01
    expect:
      - "purpose, process, and format of information system contingency planning development"
      - "business impact analysis"
      - "contingency plan"
  - url: https://csrc.nist.gov/pubs/sp/800/160/v2/r1/final
    title: "NIST SP 800-160 Vol. 2 Rev. 1, Cyber Resiliency Engineering"
    checked: 2027-01-01
    expect:
      - "anticipate, withstand, recover from, and adapt to adverse conditions, stresses, attacks, or compromises"
      - "cyber resiliency engineering"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Health's three-day recovery

A ransomware incident takes the scheduling and records portals of Meridian Health offline on Friday night. The disaster recovery plan lists a four-hour recovery time objective for scheduling and an eight-hour objective for records. The team restores the records portal from backup in five hours and the scheduling portal in nine hours, but both portals depend on an identity provider that the plan never listed. Its recovery completes on Monday morning, so patients wait three days. The board asks a simple question: the plan promised hours, so why did patients wait three days? The risk practitioner is asked to explain the gap and to make sure the next incident has a credible answer.

:::

## Recovery promises start with a business impact analysis

Meridian's four-hour figure was written by the infrastructure team without a business owner in the room. That is the first failure. A recovery target is a business decision about how long a process can stop, not an estimate of how fast a server can be restored.

A business impact analysis (BIA) supplies that decision. The BIA looks at each business process, identifies the systems and data it depends on, and estimates the effect when that support is lost. NIST SP 800-34 treats the BIA as part of contingency planning and publishes a template for it. The output is not a score for a slide. It is a set of recovery objectives with an owner.

Two terms carry most of the weight. The recovery time objective (RTO) is the maximum acceptable time before a process must be working again. The recovery point objective (RPO) is the maximum acceptable amount of data loss, usually expressed as a time window. A clinic that can work on paper for two hours has a different RTO from a payment system that must not lose a single transaction. Write both values down, name the business owner who accepted them, and record the date.

## Contingency planning is a family of plans, not one document

NIST SP 800-34 explains why information system contingency planning exists, how it is carried out, and how the resulting document is organized, and explains how that planning relates to other security and emergency management plans. The word "family" matters here. A disaster recovery plan addresses the restoration of technology. A business continuity plan describes how critical processes keep running while technology is down. An incident response plan covers detection, containment, and the early hours of an event. A contingency plan for a system ties its recovery steps and dependencies together.

Meridian had one document labeled "DR plan" that mixed all three and owned none of them. The portal's identity provider, its network path, and its vendor support contract appeared nowhere. The team had a plan for the servers and no plan for the service.

Assign each plan an owner and a trigger. A useful trigger list includes a major change, a new critical vendor, an acquisition, a failed test, and an incident that exposed a gap. Each trigger should produce a review, not a reminder email that nobody schedules.

## Resilience adds the ability to keep operating

Recovery asks how quickly you return to normal. Resilience asks how much the service can absorb before it stops. NIST SP 800-160 Vol. 2 describes cyber resiliency engineering as work that helps a system look ahead, hold out, come back, and adjust when conditions become adverse, whether the cause is stress, an attack, or a compromise. The four verbs make a useful review checklist.

- Anticipate: what conditions would degrade this service, and what early signal shows them?
- Withstand: what keeps the service usable while the event is in progress?
- Recover: what sequence restores full service, and how is it tested?
- Adapt: what changes after the event so the same condition does less damage next time?

A hospital that runs a paper intake process during an outage is withstanding. A hospital that reroutes appointments through a second region is recovering. A hospital that changes how it tests the switchover is adapting. None of these replaces the recovery plan. They change what the plan has to cover.

## Worked example: tiering Meridian's services

Meridian's risk team rebuilds the recovery view service by service. The table records the RTO and RPO values under review, the capability the team actually has, and the decision that follows.

| Service | Business process | RTO | RPO | Current capability | Decision |
|---|---|---|---|---|---|
| Scheduling portal | Outpatient appointments | 4 hours | 15 minutes | Backup restore takes 9 hours; sign-in waits on the identity provider until Monday | Add warm standby, fix identity dependency, retest |
| Records portal | Clinical notes access | 8 hours | 1 hour | Restore 5 hours; sign-in waits on the identity provider until Monday | Fix identity dependency, add it to plan and test |
| Payroll | Staff pay | 24 hours | 24 hours | Vendor hosted, daily export | Confirm vendor recovery terms |
| Billing | Claims submission | 12 hours | 4 hours | Manual workaround exists | Document workaround and train |

The scheduling row explains the five-hour restore gap; the identity dependency explains the rest of the wait. The service had an RTO of four hours and a restore capability of nine hours. The gap is five hours, and no amount of practice on a laptop closes it. Even a perfect restore would have left the portal unusable until the identity provider returned, because the plan never listed it as a dependency. The team compares three options: build a warm standby, replicate data to a second site, or ask the business to accept a longer RTO. Each option has a cost and a residual risk. The business owner chooses the warm standby and signs the funding request.

The records row shows a different pattern. The restore itself took five hours, inside its eight-hour objective, but the identity dependency kept the portal unusable until Monday, so the service missed the objective end to end. The fix is to add the dependency to the plan and the test script and to set a recovery objective for the identity provider, not to change the records RTO.

## Test the recovery path, not the plan document

A plan that has only been read is a hope with page numbers. Test the path end to end: restore the backup, bring up the service, confirm that authentication works, check the vendor contact, and measure the elapsed time against the RTO.

Move from cheap tests to expensive ones as confidence grows. A walkthrough confirms that the steps are current. A tabletop exercise puts the team through a scenario and surfaces decisions that the plan does not assign. A component restore proves the backup. A full failover proves the whole path, including the people who are on holiday that week.

Keep evidence from each test: date, scenario, participants, elapsed time, gaps found, owner, and due date. An audit finding closes when the gap is fixed and retested, not when the team writes an explanation.

:::warning A plan that ignores its own dependencies

Most recovery failures are not caused by a missing backup. They are caused by a dependency that nobody wrote down: an identity provider, a DNS zone, a key management service, a network circuit, a vendor hotline, or a single administrator who holds the password. Add a dependency column to the plan and check it during every test. If a dependency cannot be recovered inside the RTO, the plan is incomplete, no matter how complete the server list looks.

:::

:::exam-lens Testing resilience claims against business recovery objectives

Technology resilience and disaster recovery only make sense against business impact, so four items have to be kept apart: the business impact analysis, the recovery objectives it sets, the plans that describe the response, and the resilience measures that keep a service usable during the event. A scenario may describe a plan that promises a recovery time the team has never tested, or an incident where a dependency outside the plan caused the delay. The decision is usually to measure the real capability, compare it with the business objective, and close the gap with a funded option or a documented acceptance. Common confusions include treating the RTO as an IT estimate, treating the backup as the plan, treating disaster recovery as the whole of business continuity, and treating a successful test as proof that the next recovery will succeed.

:::

## Back to Meridian's board question

The risk practitioner returns to the board with a one-page view. The outpatient director reviews and signs the four-hour scheduling RTO as the business objective; the restore evidence shows current capability is nine hours, and the identity dependency delays service until Monday. The warm standby has an owner, a budget, and a retest date to close that gap. The records owner confirms the eight-hour RTO, which the service missed end to end because of the identity dependency; the plan now includes that dependency and a recovery objective for it. Billing has a manual workaround that staff have practiced, and payroll is confirming vendor recovery terms against a tested daily export.

The board does not get a promise that the next incident will take four hours. It gets something more useful: a measured recovery capability, a clear owner for the remaining gap, and evidence that the gap is being closed. That is what resilience looks like on a page a board can read.
