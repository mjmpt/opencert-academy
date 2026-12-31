---
id: cism-l-4.b3
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-4b3]
title: Contain incidents without expanding business harm
summary: "Choose timely, proportionate actions that limit spread and preserve critical services and evidence."
scenario: "Malware is detected on one workstation at a manufacturing plant. An operations manager requests that the entire plant network be disconnected immediately, but the security team has not checked whether the activity reached production systems."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["incident containment methods"]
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

## Limit spread while preserving essential operation

Containment aims to prevent an incident from spreading or causing more harm. It is an immediate management decision under uncertainty. Options may include isolating a host, disabling an account, restricting a network path, blocking a service, or increasing monitoring. The right method depends on the threat, evidence, business impact, safety, and authority.

The plant has one affected workstation, and the operations manager wants to disconnect the whole network. That may stop communication, but it can also interrupt production controls or safety systems. The security team should quickly determine the workstation’s role, observed behavior, connections, and indicators of spread. The incident commander coordinates with operations and safety owners before choosing scope.

Containment should be timely and proportionate. Delaying action can increase harm. Acting too broadly can create an outage or destroy evidence. Use preapproved actions when they fit the situation. Escalate when impact exceeds the responder’s authority or when safety and production risk require an executive decision.

## Select an appropriate containment level

Containment can be local or broad. A single endpoint may be isolated if it is not supporting a critical process. A compromised identity may be disabled or restricted. A malicious network path may be blocked. A whole site may need isolation if evidence shows wide spread and the risk justifies service interruption.

| Option | Potential benefit | Risk to consider |
| --- | --- | --- |
| Isolate one host | Limits local spread | May disrupt a production function or remove evidence |
| Restrict an account | Stops misuse of credentials | Could block a critical user or service identity |
| Block a network path | Prevents communication | May affect unrelated business traffic |
| Isolate a site | Can limit broad propagation | May disrupt safety, production, and recovery |
| Increase monitoring | Preserves service while gathering evidence | May allow continued activity if threat is active |

Before acting, identify expected effects, rollback, authorization, and verification. If the action is urgent, use a documented emergency path and record the reason. A command returning success is not proof that containment worked. Check observed behavior and service state.

## Preserve evidence during containment

Containment can alter systems. Isolation may change network state. Account disablement may affect sessions. A rebuild may remove artifacts. Coordinate with investigation staff to preserve relevant evidence where feasible. Do not delay a critical safeguard solely to collect every artifact, but document what was changed and when.

For the plant workstation, capture relevant alerts, process information, connections, and time before isolation if the incident lead determines it is safe and practical. Record the device identity, owner, location, and action. If production safety is at risk, contain first and preserve what remains after stabilization.

Use a case record for approvals and results. Include who requested action, who authorized it, what scope was affected, which evidence supported it, and what verification followed. This allows later review and helps teams reverse temporary restrictions safely.

## Coordinate business and technical owners

Containment needs technical knowledge and business context. Security responders understand indicators and threat behavior. Operations teams know process dependencies. Service owners can assess customer and production impact. Legal or privacy advisers may need to guide evidence and communication.

Do not treat consultation as a reason to create unnecessary delay. Establish contacts and preapproved actions in advance. If an immediate action falls within delegated authority, responders can act and notify affected owners according to plan. If the decision exceeds the threshold, escalate with clear options and time pressure.

The plant may have a safe segmented isolation path that blocks the workstation while preserving required controller communication. Operations can confirm the dependency. Security can test indicators. The incident commander can authorize a bounded action and set a review time.

## Verify and adapt

After containment, check whether activity stopped, whether related systems are affected, and whether the business service remains within safe operating conditions. Monitor for alternate paths or new indicators. Update scope as evidence changes.

If the first action is insufficient, expand or change containment. If the action causes unexpected harm, use the rollback path or choose another control. Record why the decision changed. A response plan should allow reassessment rather than treating the first containment choice as final.

Temporary restrictions need an owner and exit condition. Do not leave an isolated account or blocked route indefinitely without review. The incident lead should coordinate with recovery and service owners before removing containment. Ensure that the threat is addressed and access is safe to restore.

## Apply the exam lens

When asked how to contain an incident, assess spread, evidence, service impact, safety, and authority. Choose the narrowest effective action that limits harm while preserving essential operation, unless evidence justifies broader measures. Document the decision and verify the outcome.

A strong answer does not isolate an entire environment solely because one alert exists. It also does not wait for perfect certainty when credible harm is ongoing. The response is proportional, coordinated, and adjusted as evidence develops.

:::brief Plant isolation
The incident lead confirms that one workstation is isolated through a segmented control that preserves production monitoring. The team checks neighboring systems, logs the action, and sets a review condition. Broader network isolation remains available if evidence shows spread.
:::

## Prepare containment choices before the event

Incident teams can predefine containment choices for common services. A playbook may state which account can be disabled quickly, which network segment can be isolated, and which actions require service-owner approval. Define limits and rollback conditions. This gives responders speed without granting unlimited authority.

Review choices with operations and safety leaders. A host that appears ordinary may support production monitoring or emergency communications. Keep an accurate asset inventory and identify critical dependencies. If ownership is unclear, the response process should provide a rapid escalation path rather than defaulting to a broad shutdown.

After containment, reconcile temporary changes. Remove emergency accounts, restore approved routes, and close exceptions only after the threat and service state are understood. A containment record should point to the owner who approves return to normal and the evidence they reviewed.


## Worked example: contain a supplier account

A supplier account begins querying customer records from a support subnet. The account is used by a batch job, so disabling it immediately could stop order processing. The incident lead asks for the account’s recent authentication, query, and job records while the service owner confirms the business dependency.

The response team finds two sessions: one from the approved support gateway and one from a new address. They preserve both session records, block the new address at the gateway, and revoke only the suspicious session. The supplier contact is reached through the contract’s alternate route. The team does not assume that the approved gateway makes every action safe.

The service owner confirms that the batch job can continue with a restricted read-only identity while the supplier investigates. Security monitors the account and checks whether the suspicious session accessed records outside its assigned scope. Operations validates that order processing remains available after the change.

The containment decision is recorded with its authority, scope, expected service effect, and review time. If the suspicious session returns or the restricted path fails, the preapproved next step is to suspend the supplier identity and escalate the service impact.
