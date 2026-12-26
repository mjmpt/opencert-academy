---
id: cnpa-l-015
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-3.2
lang: en
title: Incident response as a platform capability
summary: Coordinate incident command, technical investigation, communication, and follow-up across platform and
  application teams.
origin: ai-draft
sources:
- url: https://sre.google/workbook/incident-response/
  title: Incident Response (Google SRE Workbook)
  checked: '2026-12-13'
  expect:
  - incident commander
  - incident response
- url: https://sre.google/sre-book/managing-incidents/
  title: Managing Incidents (Google SRE Book)
  checked: '2026-12-13'
  expect:
  - incident commander
  - incident response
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
A regional online retailer sees checkout errors shortly after a platform team changes a shared ingress configuration. Application owners report timeouts, while the cluster dashboard shows healthy nodes. The incident lead must restore service without letting several teams make conflicting changes. The platform team needs a response structure that contains the impact, preserves useful evidence, and produces a controlled recovery.
:::

## What you need to know

### Response is an operational system

Incident response is the coordinated work of recognizing an adverse service condition, limiting harm, restoring service, and learning from the event. It is not simply a debugging session. A platform incident often crosses ownership boundaries: cluster operators manage shared infrastructure, service teams know application behavior, and communications staff need a reliable status. Without named roles, every participant may investigate the same clue while nobody tracks customer impact or records decisions.

A useful response begins with an explicit incident declaration when the impact warrants one. The declaration gives the event a shared identity, establishes a place for updates, and signals that normal change procedures may need an incident-specific path. Use the organization's severity rules and customer impact criteria. Do not infer severity only from a green or red dashboard. A small number of failed requests on a critical payment path can matter more than a larger count on a rarely used internal endpoint.

### Separate command, operations, and communication

The incident commander coordinates the response. This person sets priorities, assigns work, watches for duplicated or conflicting actions, and ensures that decisions are communicated. The commander should not become the sole investigator. A technical lead coordinates diagnosis and remediation, while an operations or scribe role tracks tasks, timestamps, and decisions. A communications lead prepares audience-appropriate updates. One person can cover more than one role in a small incident, but responsibilities should remain explicit.

The commander asks for concise reports: what is known, what changed, what action is proposed, and what outcome will confirm success. This keeps the response focused on evidence. The technical lead may split investigation into independent threads, such as comparing ingress configuration, checking application traces, and confirming whether the problem affects one region. Parallel work is useful only when findings return to a shared decision point.

### Stabilize before optimizing

The first technical objective is to reduce customer harm. That may mean reverting a recent configuration, shifting traffic, disabling a failing feature, or scaling a constrained component. The right action depends on evidence and reversibility. A rollback is not automatically safe: a new schema may make an old application version incompatible, and a traffic shift may overload the receiving region. State the expected benefit, risk, and rollback condition before making a consequential change.

Keep the incident channel distinct from routine discussion. Record the event timeline, affected services, relevant deployments, observations, and commands or console actions. Avoid placing credentials, customer records, or secrets in a broad incident channel. Preserve logs and traces according to the organization's retention and privacy rules. Incident notes should be factual and blame-free. The purpose is to reconstruct system behavior and improve controls, not to identify a person to punish.

### Recovery needs a verification signal

A deployment completing successfully does not prove that customers can use the service. Pick signals tied to the failure: checkout success rate, request latency, error ratio, queue age, or synthetic transactions. Compare them with a pre-incident baseline and observe long enough to catch delayed effects. The commander should announce recovery only after the agreed signals remain healthy and service owners confirm that critical functions work.

A mitigation can restore service while leaving the underlying cause unresolved. Keep the incident open or explicitly move it to monitoring and follow-up. For example, reverting a shared ingress change may fix timeouts, but the team still needs to determine why validation missed an incompatible annotation. Capture that as a follow-up action with an owner and due date. A post-incident review should describe impact, timeline, contributing conditions, what helped, and actions that reduce recurrence or improve detection.

### Compare response patterns

| Pattern | Useful when | Main risk |
|---|---|---|
| One operator investigates and changes production | A narrow, low-impact fault has one clear owner | Hidden coordination work can be missed as impact grows |
| Incident commander coordinates separate workstreams | Multiple teams or systems are involved | Roles add overhead if the incident is tiny and short |
| Teams act independently in parallel | Actions are isolated and reversible | Conflicting changes can worsen the outage |
| Roll back the latest change immediately | Evidence links the regression to a reversible release | Rollback can conflict with data or dependency changes |

## How it works in practice

Assume checkout errors rise after an ingress change. The platform on-call declares an incident under the service's severity policy and opens the designated channel. They name a commander, a technical lead, and a scribe. The commander states the immediate objective: restore successful checkout requests in the affected region, then investigate the change. The scribe records the start time, the customer-facing symptom, the deployment revision, and current error-rate evidence.

The technical lead asks one operator to compare the live ingress object and its prior revision, another to inspect request traces for the failing path, and the application owner to confirm whether the failure is region-specific. Each task has a named owner and a short reporting deadline. The commander keeps these tasks separate from the decision to change production. The team finds that a shared timeout value changed, and traces show upstream requests are being terminated before the application completes.

Before reverting, the technical lead checks whether another deployment depends on the new value. The change is isolated and can be reverted safely. The commander approves the action under the incident process. The operator applies the prior reviewed configuration through the normal delivery mechanism where practical, rather than making an undocumented console edit. If the emergency requires a direct action, the operator records the exact change and creates a follow-up to reconcile it with source control.

The team watches the checkout success rate and latency, not merely the deployment status. The application owner runs a synthetic purchase flow with test data. After the agreed observation period, the metrics return to baseline and the test succeeds. The commander announces recovery and assigns follow-up work: reproduce the timeout behavior in a test environment, add a rollout check, and update the change review checklist. The team preserves relevant traces and deployment identifiers, then schedules a blameless review.

A compact incident log might look like this:

```text
14:02 UTC  Checkout error ratio exceeded alert threshold in region east
14:06 UTC  Incident declared; commander and technical lead assigned
14:11 UTC  Trace review links failures to upstream timeout
14:16 UTC  Prior ingress configuration restored through delivery workflow
14:24 UTC  Synthetic checkout passes; error ratio trends to baseline
14:35 UTC  Recovery confirmed; validation and alerting actions assigned
```

This timeline avoids speculation. The later review can connect the change request, configuration revision, observed symptoms, mitigation, and verification. If the facts change, add a correction with its timestamp rather than silently editing history.

### Worked case: contain the ingress regression

At 14:02, the checkout alert reports a 19 percent server error ratio in the east region. The previous hour held below 1 percent. The cluster dashboard shows all worker nodes Ready, and the payment service reports no database saturation. A shared ingress configuration revision was applied at 13:56. These facts make the revision a strong lead, but timing alone does not establish cause. The commander asks for three separate evidence checks and assigns owners, keeping mitigation decisions in the incident channel.

The first operator compares the active ingress configuration with the last known good revision. The timeout changed from 60 seconds to 8 seconds. The application owner checks traces for failed checkout requests and finds upstream work lasting 11 to 14 seconds before the ingress returns a timeout. A second operator checks another route through the same ingress and finds that catalog requests, which finish in under 2 seconds, remain healthy. The evidence supports a timeout mismatch affecting slower checkout work. It does not support a cluster-wide node failure. A database explanation is also less likely because database saturation is absent and traces show requests are terminated at the ingress boundary.

The commander asks whether reverting is safe. The change record shows no dependent release, and the prior configuration is still available in the delivery repository. The technical lead proposes restoring that revision, predicts checkout errors will fall, and names the error ratio and a synthetic purchase as verification. The commander authorizes a single operator to apply the reviewed revision. Other responders pause edits to the shared ingress until the result is known. This avoids changing the timeout and scaling the application at the same time, which would make the outcome harder to interpret.

After reconciliation, the error ratio drops to 2 percent, then below 1 percent. A synthetic purchase with test data succeeds. The team watches latency and errors through the agreed observation period. Recovery is recorded only after the application owner confirms the customer path. The investigation remains open for follow-up because the configuration review failed to compare timeout values with the checkout request duration. The team assigns an owner to add a representative slow-path check and another to update the shared ingress review checklist. The timeline records the configuration revision, trace durations, revert, and signals. It does not claim that an individual caused the incident.

Competing explanations were useful because each produced a testable prediction. If node health were responsible, failures might span unrelated workloads or correlate with unavailable nodes. If the database were saturated, traces and database metrics would show pressure downstream. Instead, the short ingress timeout aligned with the trace duration and the affected route. The team chose a reversible correction with a customer-facing success criterion, then preserved the remaining uncertainty as follow-up work.

:::predict Before the team changes production, which evidence most directly supports reverting the ingress revision, and what signal should confirm the action worked?
The changed timeout is shorter than observed checkout work, and traces show requests timing out at that boundary. Restore the reviewed prior revision alone, then verify the checkout error ratio and a synthetic purchase. Node health does not explain the route-specific trace timing, and changing several components together would weaken the diagnosis.
:::


```oca-lab
{
  "id": "cnpa-l-015-incident-branch-v1",
  "type": "branch",
  "title": "Coordinate the checkout incident",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Evidence is visible before this decision: checkout errors rose to 19 percent after an ingress revision; nodes are Ready; database saturation is absent; traces show 11 to 14 second checkout work while the ingress timeout is 8 seconds. What should the incident lead do?",
      "choices": [
        {
          "label": "Assign owners to verify the changed timeout against traces, then propose one reviewed revert with an error ratio and synthetic purchase as success signals.",
          "next": "recover",
          "verdict": "best",
          "outcome": "A reversible, evidence-linked mitigation is prepared",
          "explain": "The trace duration exceeds the changed timeout, and the other signals weaken node and database explanations. Separate investigation and command, then change one factor and name verification signals."
        },
        {
          "label": "Scale every checkout component and edit the ingress timeout at the same time.",
          "verdict": "avoid",
          "outcome": "The incident gains several unmeasured changes",
          "explain": "Concurrent edits obscure which action affected errors and may add risk. The evidence points to a specific boundary that can be checked and reverted."
        }
      ]
    },
    "recover": {
      "prompt": "The reviewed prior ingress revision is restored. Evidence is now visible: checkout errors fall from 19 percent to 2 percent, the synthetic purchase succeeds, and traces no longer end at the 8 second boundary. What closes the incident response?",
      "choices": [
        {
          "label": "Close immediately because the configuration apply succeeded and delete the incident timeline.",
          "verdict": "avoid",
          "outcome": "Customer recovery and useful evidence remain unverified",
          "explain": "An apply result is not a user outcome. Preserve factual timestamps and verify service signals before announcing recovery."
        },
        {
          "label": "Keep the incident in monitoring through the agreed observation period, confirm customer signals with the service owner, and assign owned follow-up actions.",
          "verdict": "best",
          "outcome": "Recovery is verified and the remaining cause is tracked",
          "explain": "The change has a positive signal, but sustained health and owner confirmation establish recovery. Follow-up work addresses the review gap without confusing mitigation with prevention."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Letting the most senior engineer command and debug at once.** Assign coordination separately so the technical investigation has a clear owner.
- **Making several uncoordinated production changes.** Route proposals through the commander and record the expected signal for each action.
- **Declaring recovery from a green deployment.** Verify the customer-facing function and the signals tied to the incident.
- **Treating a mitigation as a root-cause fix.** Track follow-up work with owners and completion criteria.
- **Writing blame into the timeline.** Record observable actions and system conditions, then improve processes and safeguards.
:::

:::exam-lens Exam focus
- Identify incident command as coordination of people, priorities, and communication.
- Distinguish the incident commander from technical investigation ownership.
- Choose stabilizing actions based on impact, evidence, and reversibility.
- Verify recovery with service-level signals that reflect user outcomes.
- Explain why a post-incident review should produce tracked learning actions.
:::

## Summary

- A platform incident needs shared status, explicit roles, and a recorded timeline.
- Command coordinates the response while technical owners investigate and remediate.
- Stabilize service with a considered action and a defined rollback condition.
- Verify user-facing recovery, since successful deployment alone is insufficient.
- Convert unresolved causes and response gaps into owned follow-up actions.
