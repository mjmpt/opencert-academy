---
id: cgoa-l-022
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-patterns-3
lang: en
title: Pull reconciliation and event-driven triggers
summary: Compare periodic or continuous source polling with webhook-triggered reconciliation and design resilient
  delivery.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Software agents automatically pull the desired state declarations from the source
  - continuously observe actual system state
- url: https://fluxcd.io/flux/guides/webhook-receivers/
  title: Webhook receivers (Flux)
  checked: '2026-12-13'
  expect:
  - webhook receiver
  - reconcile
- url: https://argo-cd.readthedocs.io/en/stable/operator-manual/webhook/
  title: Webhook configuration (Argo CD)
  checked: '2026-12-13'
  expect:
  - webhook
  - polling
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
A public-sector platform team notices that a merged configuration change takes several minutes to appear in a test cluster. The security team rejects a design that lets the CI runner hold broad cluster credentials, but asks whether a webhook can make updates immediate. The team must compare source polling with event-triggered reconciliation without weakening the pull-based trust boundary or making event delivery a single point of failure.
:::

## What you need to know

### Pull reconciliation describes who initiates access

In a pull-oriented GitOps architecture, an agent inside or near the managed environment obtains desired state from a source and applies it to that environment. The agent observes actual state and repeatedly attempts to bring it toward the declared state. This direction matters for security: CI can publish or approve a source revision without receiving credentials that directly mutate every target cluster. The reconciler needs read access to its source and scoped authority to change the managed resources.

Polling is one way for the agent to learn about source changes. The agent checks at an interval and reconciles when it detects a new revision. A longer interval can increase the delay before a change is noticed. A shorter interval can increase source requests and processing activity. The interval is an operational tuning choice. It does not change the desired state model, and it should not be confused with the frequency of every controller's reconciliation loop.

Continuous reconciliation also addresses drift. If someone changes a managed object directly, an agent can observe that actual state differs from the declared state and take action according to its policy. The exact action depends on the tool and configuration. It may restore the desired value, report divergence, or wait for an operator. A webhook notification is not the reconciliation itself: it is a signal that can cause the agent to check sooner.

### Events can accelerate detection without replacing pull

A source control webhook or a receiver endpoint can notify a controller that a revision or artifact changed. The controller then fetches the source and reconciles through its normal path. In this pattern the event travels toward the in-cluster agent, while the agent still initiates the source fetch. It remains pull-based with an event-driven wake-up. This can reduce avoidable wait without giving the sender permission to apply manifests to the cluster.

Events are not guaranteed to be timely or unique. Networks fail, senders retry, and receivers may be temporarily unavailable. A robust design keeps periodic reconciliation or another recovery mechanism so that a missed event does not leave the cluster permanently behind. Event handlers should be safe when the same notification arrives more than once. The agent should read the authoritative desired state rather than treating event payload data as trusted deployment instructions.

Webhook endpoints are externally reachable components when hosted on a public network. Protect them with the mechanism supported by the controller, such as a secret token or signature validation, use TLS at the terminating endpoint, and restrict network reachability where feasible. Rotate credentials, avoid logging secrets, and monitor rejected requests. A valid webhook proves that a sender knew the configured secret or signing key; it does not prove that the referenced change passed review or is safe. Policy checks belong in the repository and admission path.

### Event-driven does not always mean webhook

A controller can react to events from an artifact repository, message broker, or internal API. The event source changes how a reconcile is triggered, not necessarily the trust model or the source of truth. If CI directly invokes a cluster deployment command, CI is acting as a push deployer. That may be a valid delivery design, but it does not have the same initiating-agent model as GitOps pull reconciliation.

Some systems combine triggers. A webhook prompts an immediate check, while periodic polling provides a backstop. Others use a webhook as the primary trigger but depend on an explicit refresh interval or a health check after processing. Design documents should say which component receives the event, what it fetches next, and what happens when event delivery fails. Avoid saying “the webhook deploys the change” if the reconciler actually fetches and applies it.

| Approach | How change is noticed | Main benefit | Main operational risk |
|---|---|---|---|
| Periodic source polling | Agent checks source on a schedule | Simple recovery from missed external events | Detection delay and repeated source requests |
| Webhook-triggered pull | Event wakes agent, which fetches authoritative state | Faster reaction with agent-controlled fetch | Endpoint exposure and missed or duplicate events |
| CI push deployment | CI sends changes to the target using deployment credentials | Direct orchestration in one pipeline | CI credential scope and coupling to target availability |
| Event plus polling backstop | Event accelerates, scheduled checks recover | Low latency with eventual catch-up | More components and configuration to operate |

## How it works in practice

For the public-sector test cluster, the team keeps repository review as the gate. A merge creates a webhook event. The receiver validates it, identifies the configured source, and signals the reconciler. The reconciler fetches the repository revision using its own read credential, checks the desired configuration, and applies the managed resources using a namespace-scoped service account. It reports the revision and result through controller status and the team's notification path.

A useful operational sketch separates the event from the authority to change state:

```text
reviewed merge
     |
     v
webhook sender --> authenticated receiver --> reconcile request
                                              |
                                              v
                                      source fetch by agent
                                              |
                                              v
                                      policy and apply loop
                                              |
                                              v
                                     status and notification
```

The receiver should not accept arbitrary repository URLs or manifest bodies from an unauthenticated caller. The event should identify a known configured source, and the reconciler should retrieve the content from that source. This avoids turning the receiver into a generic remote command endpoint. The team documents its secret rotation procedure and tests it in a non-production environment.

To validate resilience, the operator temporarily blocks event delivery in a test environment, merges a harmless change, and measures when scheduled polling detects it. The team then restores event delivery and submits the same notification twice. It checks that repeated events trigger safe reconciliation and do not create duplicate application-level side effects. These checks test the trigger path and reconciliation behavior separately.

Useful service indicators include event acceptance and rejection counts, time from merge to observed revision, reconcile duration, failures by source, and drift status. Alert on prolonged source staleness rather than every transient network error. A burst of webhook retries can create load, so receiver and controller capacity should be considered. If the event path fails, the documented fallback is to inspect controller status and allow the polling interval to catch up, or request a controlled manual reconcile using the supported tool command.

A direct CI push changes the architecture. The runner now needs target credentials and must handle cluster connectivity, retries, and access boundaries. A team may choose that approach for a constrained workflow, but it should label the trade-off accurately and limit credentials to the required scope. The CGOA comparison asks you to identify whether the target-side agent initiates retrieval or an external pipeline initiates changes.

:::predict The platform team records three facts: the reconciler fetched revision `7f31a2` at 10:04, the configuration commit `9c82d1` merged at 10:06, and the next successful fetch occurred at 10:10. CI has no cluster credentials, and the Git source is reachable. Is this evidence of a broken webhook, or normal polling delay?
The evidence supports normal polling delay. The reconciler fetched before the commit existed and fetched again afterward. The timeline does not show a webhook failure because no webhook delivery evidence is provided. Keep the pull model and verify its configured interval and last fetched revision. If faster detection is required, add a narrowly scoped event trigger as an acceleration path while retaining polling and continuous observation as recovery paths. Do not grant CI cluster write access to hide a timing gap.
:::

```oca-lab
{
  "id": "gitops-cgoa-022-pull-trigger-branch",
  "type": "branch",
  "title": "Diagnose delayed reconciliation",
  "prompt": "Use the recorded revisions and event evidence to choose a safe diagnosis and recovery path.",
  "start": "timeline",
  "nodes": {
    "timeline": {
      "prompt": "At 10:04 the controller fetched revision 7f31a2. Commit 9c82d1 merged at 10:06. The controller fetched 9c82d1 at 10:10 and applied it successfully. No webhook delivery record exists. What best explains the four minute gap after merge?",
      "choices": [
        {
          "label": "The fetch schedule explains the delay. Confirm the configured interval and observed fetch time before changing event delivery.",
          "next": "resilience",
          "verdict": "best",
          "outcome": "The observed sequence matches polling",
          "explain": "The pre-merge fetch could not contain the new commit. The later fetch found and applied it. Missing webhook evidence does not establish a failed webhook when polling already explains the timeline."
        },
        {
          "label": "Give the CI runner cluster write credentials so it can apply every merge immediately.",
          "verdict": "avoid",
          "outcome": "A timing question expands deployment authority",
          "explain": "The controller successfully pulled and applied the commit. Direct CI access is unnecessary and weakens the separation between publishing desired state and applying it."
        }
      ]
    },
    "resilience": {
      "prompt": "The team wants faster detection, but a test webhook endpoint was unavailable for 12 minutes while the Git source remained reachable. Which design preserves recovery?",
      "choices": [
        {
          "label": "Keep periodic source observation enabled, configure a restricted webhook trigger, and verify a later fetch can recover when event delivery is unavailable.",
          "verdict": "best",
          "outcome": "Events accelerate a resilient pull loop",
          "explain": "A webhook can prompt earlier reconciliation, while the regular source check provides a recovery path when the event endpoint or delivery path is unavailable. Scope the receiver and its secret to the intended resources."
        },
        {
          "label": "Disable periodic checks and treat successful webhook delivery as proof that the cluster reached the requested state.",
          "verdict": "avoid",
          "outcome": "A trigger is confused with reconciliation evidence",
          "explain": "Delivery indicates that an event reached a receiver, not that source retrieval, rendering, application, or workload health succeeded. Removing periodic checks also removes a useful fallback."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a webhook as the source of truth.** Use it as a wake-up signal and fetch reviewed desired state from the configured source.
- **Removing polling after enabling events.** Keep a tested recovery path for missed notifications.
- **Exposing an unauthenticated receiver.** Validate requests, use TLS, and restrict reachability.
- **Giving CI broad cluster credentials for a pull design.** Keep deployment authority with a scoped reconciler when the architecture calls for pull.
- **Assuming every event is delivered once.** Make repeated reconcile requests safe and monitor delivery gaps.
- **Equating notification acceptance with rollout success.** Confirm the fetched revision and resulting resource health.
:::

:::exam-lens Exam focus
- Explain that pull reconciliation has an agent obtain desired state and apply it toward actual state.
- Recognize webhooks as optional triggers that can prompt a pull reconciler to check sooner.
- Compare event-triggered latency with polling's simple catch-up behavior.
- Distinguish a pull agent from CI that directly pushes changes using target credentials.
- Include authentication, source validation, observability, and missed-event recovery in the design.
:::

## Summary

- Pull architecture keeps source retrieval and target mutation with the reconciler.
- Polling trades detection delay against repeated checks.
- A webhook can wake an agent without becoming the authority for desired state.
- Scheduled reconciliation provides a backstop for lost or delayed events.
- CI push delivery has a different credential and trust boundary from pull reconciliation.
