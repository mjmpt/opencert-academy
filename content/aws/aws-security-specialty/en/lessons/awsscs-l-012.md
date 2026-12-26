---
id: awsscs-l-012
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.1
lang: en
title: Exercise and validate the response plan
summary: Use exercises and measurable checks to expose gaps in communication, access,
  and response procedures.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/security-specialty-03/security-specialty-03-domain2.html
  title: 'Content Domain 2: Incident Response'
  checked: '2026-12-13'
  expect:
  - Recommend procedures to test and validate the effectiveness of an incident response
    plan
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: AWS Well-Architected Security Pillar
  checked: '2026-12-13'
  expect:
  - The phases should serve as guidance when you respond
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/aspects-of-aws-incident-response.html
  title: AWS official technical documentation
  checked: '2026-12-13'
  expect:
  - Post-incident activity
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A retail platform has a written response plan and a quarantine runbook, but neither has been exercised since a new payment service moved to a separate account. During an audit, responders discover that the runbook uses an outdated resource tag and the application team has no recovery contact. The security manager needs an exercise program that reveals these failures without disrupting customer traffic.
:::

## What you need to know

### Exercises test the whole response system

An incident response plan is effective only if people can follow it with the available process and technology. Tabletop discussions test decisions, ownership, and communication. Technical simulations test alert paths, access, tooling, and system behavior. A controlled exercise can expose hidden dependencies that a document review misses. AWS's exam objective explicitly includes recommending procedures to test and validate plan effectiveness.

Choose an exercise scope that matches the question being tested. A tabletop might ask how teams respond to a compromised credential in a development account. A technical game day might create a benign test finding and confirm that it reaches the on-call queue. A contained fault injection experiment can test resilience behavior, but it does not automatically constitute a security incident exercise. Define the learning goal and map the activity to the response procedures before selecting a tool.

### Use safety boundaries

A useful exercise is controlled, authorized, and observable. Define the accounts, Regions, resources, participants, start and stop conditions, and abort authority. Use a non-production environment when the objective can be tested there. If a production exercise is necessary, select a low-risk action and agree on a rollback path with the service owner. Do not generate real malware or expose production credentials to simulate a threat.

AWS Fault Injection Service can run controlled experiments that inject faults into AWS workloads to help reveal weaknesses. It is designed for experiments with defined targets and conditions. It is not a substitute for human incident response practice, and an experiment should not be used to cause uncontrolled harm. Resilience Hub can help assess application resilience against targets and provide recommendations. These services address resilience testing and assessment; the response plan still needs a team exercise that checks decisions, access, escalation, and evidence handling.

### Define measurable outcomes

Before the exercise, write expected observations. Examples include: the event appears in the central queue, the correct account is identified, the on-call responder acknowledges it within the internal target, the investigator can retrieve required logs, and the incident commander reaches the workload owner. Use internal targets instead of inventing universal AWS response times. Record actual times and missing dependencies.

An exercise should test both successful and failure paths. A simulated alert may fail to reach the central account. A responder may have read access but not the permission needed to run the approved containment step. An application owner may be unavailable. These are valuable findings. The facilitator should keep the activity within scope and stop if a real service issue appears.

### Turn findings into changes

Close the exercise with a short debrief. Separate observations from assumptions, and identify root causes such as an unmaintained contact list, missing role trust, a broken event rule, or unclear approval authority. Assign each action to an owner and due date. Retest material fixes. A plan that has been exercised once is not permanently validated; organizational and technical changes can invalidate its assumptions.

## How it works in practice

The retail platform chooses a tabletop plus a limited technical check. The tabletop covers a credential exposed in a test deployment pipeline. Participants include the incident commander, cloud security, the payment service owner, operations, and communications. The facilitator injects facts gradually: an unusual API call, a second affected account, and a dependency on a shared deployment role. Participants must state what they know, what they need to preserve, and who can authorize containment.

The technical check uses a synthetic event in a non-production account. The team verifies that the event reaches the central queue, includes the account and resource identifiers, and pages the correct rotation. The responder assumes the approved read-only role, locates the relevant logs, and opens the preapproved runbook. No destructive operation runs. The exercise lead records elapsed time and any access denial, while the service owner confirms the test resource can be restored.

A test charter can use a compact checklist:

```text
Objective: verify detection-to-responder handoff and evidence access
Scope: non-production account, one tagged test workload, one Region
Start: facilitator issues the synthetic event
Pass criteria: event routed, owner identified, log access confirmed
Stop: real customer impact, scope violation, or unexpected resource change
Evidence: timestamps, event ID, access result, decision record
Follow-up: named owner and due date for each gap
```

After the run, the team finds the alert reached the right queue but the page went to a former employee. The role assumption worked, while the test log query failed because the new account was not included in the archive access policy. The facilitator records these as separate findings. The platform owner updates the rotation; the central logging team updates and reviews the policy. A second check confirms both changes. The test did not require a live breach or broad permission grant to find meaningful weaknesses.

If the team uses Fault Injection Service, it separately defines the experiment’s targets, actions, stop conditions, and monitoring. The experiment may test whether an application meets resilience expectations under a controlled fault. It should not be described as proof that security investigators can classify a finding, preserve evidence, or coordinate an incident. The organization can schedule both activities because they answer different questions.

### Compare exercise types

| Exercise | Strongest evidence | Typical limit |
|---|---|---|
| Document review | Plan completeness and current references | Does not prove a person can execute it |
| Tabletop | Decisions, roles, escalation, communication | Does not prove permissions or integrations work |
| Synthetic alert drill | Routing, acknowledgement, log access, tooling | Does not recreate all pressure of a real incident |
| Controlled fault experiment | Workload behavior under a defined fault | Does not by itself validate security investigation procedures |

:::predict The payment service moved accounts, the runbook still selects the old resource tag, and no recovery contact is listed. What should the exercise expose first?
The exercise should verify the account boundary, target selection, and human escalation path before any containment action. Use a tabletop or controlled simulation with a harmless test resource. Ask the operator to identify the intended account and resource, then observe whether validation rejects the stale tag and routes the failure to an available owner. Record the time to detect the mismatch, who can approve a correction, and whether recovery ownership is clear. Update the runbook and contact map, then repeat the same scenario to confirm the correction. A successful document review alone would not demonstrate that responders can reach the right account or recover the service.
:::

```oca-lab
{
  "id": "awsscs-012-exercise-branch",
  "type": "branch",
  "title": "Exercise account migration",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The payment service is in a new account. The quarantine runbook still selects an old tag and the recovery contact is missing. What should the exercise lead test first?",
      "choices": [
        {
          "label": "Confirm account, target and contact using a harmless test resource.",
          "verdict": "best",
          "outcome": "The stale target and escalation gap become visible without customer impact.",
          "explain": "A controlled exercise checks whether the documented path works in the new account.",
          "next": "second"
        },
        {
          "label": "Run the old runbook against a production resource to see what happens.",
          "verdict": "avoid",
          "outcome": "A wrong resource may be changed and recovery ownership is still unknown.",
          "explain": "Production execution does not safely test an unvalidated target."
        }
      ]
    },
    "second": {
      "prompt": "The team has corrected the tag and added a recovery owner. What is the best follow up?",
      "choices": [
        {
          "label": "Close the audit item because the document was edited.",
          "verdict": "avoid",
          "outcome": "The actual access and recovery path remains untested.",
          "explain": "A text update does not establish operational readiness."
        },
        {
          "label": "Repeat the scenario and verify target rejection, escalation and recovery handoff.",
          "verdict": "best",
          "outcome": "The team has evidence that the revised process works end to end.",
          "explain": "A repeat exercise validates the corrections and records measurable outcomes."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Testing only the document.** Confirm that people can use the tools and access paths named in it.
- **Running an unbounded production scenario.** Define scope, abort authority, and recovery before starting any exercise with real resources.
- **Confusing resilience with incident response.** Fault testing may validate application behavior while leaving escalation and evidence workflows untested.
- **Declaring success because an alert fired.** Follow the signal through assignment, investigation, decision, action, and verification.
- **Closing findings without retesting.** Confirm the corrected role, contact, or integration works under the same test condition.
:::

:::exam-lens Exam focus
- Match tabletop, technical drill, and fault experiment to the outcome being tested.
- Recommend safe scope, authorization, stop conditions, and evidence collection.
- Measure handoffs and access against organization-defined criteria.
- Treat post-exercise gaps as owned improvements that require verification.
:::

## Summary

- Exercises validate people, process, and technology together.
- Pick an exercise type based on the specific plan capability under test.
- Define scope, safety boundaries, expected outcomes, and abort conditions in advance.
- A fired alert is only the start of the response path, not proof of readiness.
- Assign exercise findings and retest important corrections.
