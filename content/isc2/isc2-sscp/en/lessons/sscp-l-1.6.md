---
id: sscp-l-1.6
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-1.6]
lang: en
title: "Change management lifecycle for systems and controls"
summary: "Change control ensures modifications are requested, assessed, approved, tested and recorded. Standard changes are preapproved low risk repeats, while emergency changes use a fast documented path. Assessment weighs impact, rollback, timing and security effect before approval. Testing and backout plans turn risky changes into recoverable steps. Every change closes with verification and an updated record of the new state."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://csrc.nist.gov/pubs/sp/800/70/r5/final
    title: "NIST SP 800-70 Rev. 5, National Checklist Program for IT Products (NIST)"
    checked: 2026-12-10
    expect: ["National Checklist Program for IT Products"]
  - url: https://csrc.nist.gov/projects/cybersecurity-framework
    title: "NIST Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["Cybersecurity Framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
On a Friday afternoon a developer asks the on call administrator to open a database port to the internet so a partner can test a new feed over the weekend. The request is probably harmless, the partner is waiting, and the administrator could finish it in five minutes without paperwork. Two previous informal firewall changes later caused an outage and a failed audit, and the change policy now requires assessment and approval for network openings. This lesson walks through the lifecycle that turns a five minute favour into a controlled change with a rollback path.
:::

## What you need to know

### Why change control exists

Most outages and many security failures trace back to a change: a rule opened, a setting altered, a patch applied to the wrong group. Change control makes modifications deliberate. Each change is requested with a reason, assessed for impact, approved by an authority, tested where possible, implemented in a planned window, verified after the step, and recorded so the new state is known. The point is not bureaucracy for its own sake. It is blast radius control. An approved change names the affected systems, the users notified, the rollback step and the evidence that will prove success. Unrecorded changes break that chain, so the next engineer inherits mystery settings and the next incident starts with archaeology. Exam stems signal missing change control with phrases such as quick fix, weekend favour or direct request from a senior person. Seniority does not remove the need for assessment. It usually raises the stakes, because influential requesters can normalize bypassing the process.

### Change types and approval paths

Three change types cover most environments. Standard changes are low risk, repeatable and preapproved within defined boundaries, such as password resets under policy or routine patch deployment to a test ring. Normal changes need individual assessment and approval because impact varies, such as opening a partner facing port or replacing a core switch. Emergency changes fix urgent harm, such as closing a port during active exploitation, and they follow a shortened path with approval as fast as practical plus full documentation after the event. The label depends on risk and urgency together, not on who asked. A weekend partner test is scheduled work with moderate network risk, so it belongs on the normal path even though the clock feels urgent. Misclassification is a favourite exam trap: calling everything an emergency to skip assessment, or forcing a genuine emergency through the slow path while damage spreads. Match the path to risk, document urgency honestly, and never let emergency speed erase the record.

### Assessment, testing and rollback

Assessment asks what could break and what must not break. Impact analysis lists affected systems, services, users and data, then checks security effect: does the change widen network exposure, weaken a control or grant new privilege. Testing proves the change works in a smaller arena first, whether a lab replica, a pilot group or a single server. Rollback planning defines the exact step that restores the prior state and the trigger for using it, such as error rate above an agreed threshold or failed verification checks. Timing matters because the same change is safer with support staff present and users warned. A five minute firewall opening with no rollback note is actually an unbounded change, since nobody has agreed how to undo the partner access or when the opening expires. Good change records therefore carry an expiry for temporary openings, a named implementer and verifier, and a communication plan. Exam answers that include testing and rollback almost always beat answers that rely on implementer confidence alone.

### Implementation, verification and closure

Implementation follows the approved steps in order, with the verifier watching for the agreed success signals rather than the implementer watching alone. Verification compares observed behaviour with the change intent: the partner feed connects, unrelated services still respond, logs show expected entries and no extra ports opened. Closure updates the control records, asset notes and diagrams that describe the new state, then files the evidence against the change ticket. Temporary changes get their removal date enforced at closure, not remembered by the implementer. Lessons from failed changes feed back into standards and training. Practitioners should treat an unverified change as an unfinished change, however quiet the systems seem afterwards. In exam stems, look for the verification and record update steps. Options that stop at implementation, or that verify by asking users whether things feel normal, leave the lifecycle open exactly where drift begins.

## How it works in practice

The administrator converts the Friday favour into a normal change. The record below shows assessment, approval conditions and the rollback step that made the opening safe to grant.

```text
Change record CHG-2615, partner database feed
Request: open database port to partner address for weekend testing
Assessment: partner address fixed single host, read accounts only, logs reviewed
Conditions approved by network lead:
  Rule allows partner source address only, expires Monday 09:00
  Test account created for the weekend, removed at expiry
  Implementer is on call admin, verifier is duty lead by phone
Testing: rule tested in lab first, partner connection succeeded in 4 minutes
Rollback: remove rule and test account, trigger is any failed check or partner delay
Verification after step: feed query returned expected rows, other ports still closed
Closure: diagrams updated, expiry task created, evidence filed on ticket
```

Nothing in the record slows the partner down materially, yet every control that matters is present. Scoping to a single source address, expiring the rule, testing in a lab and naming the rollback trigger convert an open ended favour into a bounded experiment. The verifier role matters as well, because the person who made the change is the worst judge of whether it quietly broke something else. When you meet a change stem, walk the lifecycle in order and find the missing step before judging the options. The winning answer usually repairs that step: assessment, approval fit for the risk, test, planned window, verification, updated records and enforced expiry for temporary openings.

### Comparison

| Change type | Risk and urgency | Approval path |
| --- | --- | --- |
| Standard | Low risk, repeatable, well understood | Preapproved within defined boundaries |
| Normal | Varies in impact, needs individual judgement | Assessment and approval per change record |
| Emergency | Urgent harm in progress, action cannot wait | Fastest practical approval, full record after |
| Temporary opening | Normal risk with a short useful life | Normal approval plus enforced expiry and removal check |
| Failed verification | Change may have caused harm | Rollback trigger fires, incident process takes over |

Classify by risk and urgency, not by who asked or how busy the requester feels. Temporary openings still need expiry enforcement at closure.

:::predict An approved maintenance ticket allows a configuration update on two pilot hosts. A third host shows the same symptom. Does its matching symptom extend the approved scope?
Keep the third host out of the pilot. Record its symptoms and request the appropriate scope change. The pilot decision covers named systems, and the third host may carry different dependencies or recovery constraints.
:::

:::warning Common pitfalls
- Treating a senior requester or a weekend deadline as a substitute for assessment and approval.
- Labelling routine work an emergency to skip testing, or forcing real emergencies through slow paths.
- Opening access without an expiry, a scoped source or a named rollback trigger.
- Verifying a change by feel instead of agreed checks watched by a second person.
- Closing the ticket at implementation while records and diagrams still describe the old state.
:::

:::exam-lens Exam focus
- Walk the lifecycle in order: request, assess, approve, test, implement, verify, record.
- Classify standard, normal and emergency changes by risk and urgency together.
- Require scoping, expiry and rollback triggers for temporary network openings.
- Separate implementer and verifier roles for consequential changes.
- Close changes by updating control records and enforcing removal dates.
:::

## Summary

- Change control ensures modifications are requested, assessed, approved, tested and recorded.
- Standard changes are preapproved low risk repeats, while emergency changes use a fast documented path.
- Assessment weighs impact, rollback, timing and security effect before approval.
- Testing and backout plans turn risky changes into recoverable steps.
- Every change closes with verification and an updated record of the new state.
