---
id: crisc-l-3C4
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3C4]
title: "Monitoring controls so evidence arrives before the audit does"
summary: "Shows how to choose risk and control monitoring techniques, set cadence from risk tolerance, and combine continuous indicators with periodic control assessments."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk and control monitoring techniques"]
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "NIST SP 800-137, Information Security Continuous Monitoring"
    checked: 2027-01-01
    expect:
      - "development of a continuous monitoring strategy and the implementation of a continuous monitoring program"
      - "visibility into organizational assets, awareness of threats and vulnerabilities, and visibility into the effectiveness of deployed security controls"
      - "ongoing assurance that planned and implemented security controls are aligned with organizational risk tolerance"
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "NIST SP 800-53A Rev. 5, Assessing Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "methodology and set of procedures for conducting assessments of security and privacy controls"
      - "assessment procedures, executed at various phases of the system development life cycle"
      - "analyzing assessment results"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "control objective a statement of the desired result or purpose to be achieved by implementing control procedures in a particular process"
      - "key control indicator (kci) a measure of the effectiveness of controls to indicate a failure or weakness which may result in the increased likelihood or impact of risk events"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Health's access review that stopped running

Meridian Health operates a claims portal for 40 clinics. During last year's audit, the access review control passed: the tester sampled 25 accounts and found each one approved. Eight months later, a new audit finds 14 former employees with active portal accounts. The review was scheduled quarterly, but the HR feed that supplies leavers to the review tool stopped updating in March. Nobody noticed because the report still produced a clean-looking file each quarter. The CISO asks the risk team to design monitoring that would have flagged the broken feed within a week.

:::

## Why a passing test says little about next month

A control test is a photograph. It shows the control working on the day the tester looked, with the sample the tester chose. That evidence is useful, and it expires quickly. The Meridian access review passed in January and was hollow by April.

The ISACA glossary defines a control objective as the result or purpose a process aims to reach by putting control procedures in place. The objective for Meridian is not "run a quarterly review". It is "portal access matches current employment". Once you write the objective that way, the review becomes one evidence source and the broken HR feed becomes the real problem.

Monitoring is the set of techniques that keeps asking whether the objective still holds. It does not replace testing. It tells you when to test, what to test, and when a control has stopped doing what its design says.

## What continuous monitoring has to see

NIST SP 800-137 describes how an organization builds a continuous monitoring strategy and then carries out a continuous monitoring program. Its purpose covers three kinds of visibility: organizational assets, threats and vulnerabilities, and the effectiveness of deployed security controls. It also provides ongoing assurance that planned and implemented controls stay aligned with the organization's risk tolerance.

Turn those three targets into questions a control owner can answer:

1. What do we have, and has it changed? That covers assets, accounts, services and data flows.
2. What is changing around us? That covers new vulnerabilities, threat activity, vendor notices and regulations.
3. Are the controls still doing what the design says? That covers operation, coverage and exceptions.

Most weak monitoring programs answer only the second question. They subscribe to vulnerability feeds and threat bulletins, then present the output as risk monitoring. Meridian's broken feed sat in the first and third questions: an asset data source changed, and the control's coverage quietly fell.

## The monitoring menu and its blind spots

No single technique covers a control objective. A workable program combines several and records what each one cannot see.

| Technique | What it observes | Typical cadence | Common blind spot |
|---|---|---|---|
| Automated configuration check | Technical state against a baseline | Daily or on change | Settings outside the check's scope |
| Log and event correlation | Activity patterns and failures | Continuous | Events that never reach the collector |
| Key control indicator | Control performance against a threshold | Weekly or monthly | A threshold set too loose to notice decline |
| Sample-based control test | Evidence that the procedure ran | Quarterly or annual | The sample misses the broken segment |
| Owner attestation | Confirmation from the accountable manager | Quarterly | An owner who signs without checking |
| Tabletop exercise | Whether people and plans respond as designed | Annual or on major change | Daily operating drift between exercises |

The table also shows why attestation is the weakest single technique. A manager who signs a quarterly statement that access was reviewed may be confirming that a report was produced, not that the data behind it was current.

## A worked example: catching the broken HR feed

Meridian's risk team rebuilds monitoring for the access review objective in six steps.

1. State the control objective in measurable terms: access for leavers is removed within five working days of their last working day.
2. List the evidence that proves the objective: the HR leaver feed, the review tool's account list and the removal tickets.
3. Define a key control indicator: the percentage of leavers removed within the target window, reviewed each week. The ISACA glossary describes a key control indicator as a measure of the effectiveness of controls that can indicate a failure or weakness.
4. Set a threshold and an owner. The team sets the expected level at 95 percent or higher. One week from 80 percent up to 95 percent is a watch. Two consecutive weeks below 90 percent, or any single week below 80 percent, is an exception for the identity manager.
5. Add a data freshness check. If the HR feed has not delivered a file in 48 hours, the indicator is marked stale rather than reported as complete.
6. Route the exception to the control owner with a due date, and require a re-test after the fix.

In the scenario, the freshness check fires in the first week after the feed stops. The identity manager finds that the integration account password expired after a rotation. Fourteen accounts are removed before month end, and the indicator returns to normal.

The design matters more than the tool. Steps 3 and 5 are what the old review lacked: a signal tied to the objective and a check on whether the underlying data was current.

## Assessment procedures are the deep check, not the daily watch

NIST SP 800-53A supplies a method and a collection of procedures for assessing security and privacy controls. Its assessment procedures run at various points in the system development life cycle, and the publication gives guidance on analyzing assessment results.

Use assessment for depth and monitoring for timeliness. An assessment can trace a sample through the process, interview staff, inspect configurations and judge whether the control design fits the risk. That work is too slow to run daily and too narrow to cover every account. Monitoring can watch every transaction in a feed but cannot tell you whether the procedure makes sense.

A mature program links the two. Monitoring results decide where the next assessment spends its effort. Assessment findings adjust the indicators, because a test that reveals a gap in coverage should change what the program watches.

## Setting frequency from risk tolerance

Frequency is a risk decision, not a schedule preference. Ask two questions about the control: how bad is the outcome if it fails, and how fast can the failure happen? A change to firewall rules can expose a service in minutes, so the monitoring interval has to be short and tied to the change process. An annual vendor review can drift for months before anyone is harmed, so a quarterly indicator may be enough.

NIST SP 800-137 ties monitoring to organizational risk tolerance. If the risk tolerance for a process is low, the threshold for an exception should be tight and the response should be quick. If the tolerance is higher, a wider band avoids chasing noise. Write the tolerance next to the threshold so the reader can see why the number was chosen.

## Reading a monitoring result the right way

A red indicator is not a conclusion. It is a prompt to ask which of three things happened: the control failed, the measurement failed, or the risk changed. Meridian's indicator could have fallen because accounts were not removed, because the feed stopped, or because a new clinic onboarded 200 staff without a matching review.

:::predict A weekly KCI shows that 100 percent of user access reviews were completed on time for six months, then drops to 60 percent in one week. The control owner asks whether to open an incident. What should the risk practitioner check first?

Check whether the indicator measures completion of the review or removal of inappropriate access, and whether the underlying data changed. A sudden drop often means a population change, a broken feed, or a new business unit, not 40 percent of reviews failing in seven days. Verify the data source and the denominator before escalating. If the data is sound, then the drop is a real control failure and the exception process should start.

:::

:::warning An indicator with no owner and no action

A monitoring program that produces a weekly red, amber and green report but no assigned response is a reporting habit, not a control. For every indicator, name the person who receives an exception, the response time and the decision they are allowed to make. If a threshold has been red for three cycles with no action recorded, retire the indicator or escalate it. The report will be shorter and the organization will trust it more.

:::

:::exam-lens Separating continuous monitoring from point-in-time testing

Monitoring is not the same as control testing, a one-time assessment, or a metric that describes risk rather than control performance. A scenario may describe a control that passed an audit and later failed, a broken data feed, a red indicator with no owner, or a request to reduce monitoring frequency. The judgment is about choosing a technique that matches the control objective, setting a cadence from risk tolerance, and assigning a response. Common confusions include treating a vulnerability feed as control monitoring, treating a quarterly sample test as continuous monitoring, and treating a key risk indicator as proof that a control operates. A KRI points at risk; a KCI points at control effectiveness.

:::

## Back to Meridian's access review

Meridian keeps the quarterly review and adds the weekly indicator and the freshness check. The control objective is now written above the report, and the report is sent to the identity manager, not just filed for audit. In the next tabletop exercise, the team tests what happens when the feed stops for a week, and the runbook is updated with the escalation path.

The audit finding is closed with the 14 accounts removed and a new monitoring record attached. The deeper change is that Meridian can now say how it would know if the control stopped, which is the question the original audit was really asking.
