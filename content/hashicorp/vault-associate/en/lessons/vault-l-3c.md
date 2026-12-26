---
id: vault-l-3c
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-3c
lang: en
title: Use token accessors to manage token metadata
summary: Use token accessors to manage token metadata.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/commands/token/lookup
  title: token lookup command (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - vault token lookup
  - accessor
- url: https://developer.hashicorp.com/vault/docs/commands/token/revoke
  title: token revoke command (HashiCorp Vault)
  checked: '2026-12-12'
  expect:
  - vault token revoke
  - accessor
  - orphan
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
A monitoring workflow must inspect token metadata and revoke a credential after an alert, but its operator must avoid collecting raw token values. Accessors provide a management handle with deliberately limited powers.
:::

## What you need to know

### The decision boundary

A token accessor is a management identifier associated with a token. It can be used for selected token-management operations without presenting the token value itself. This is valuable when an administrator must inspect metadata or revoke a credential but should not gain the ability to authenticate as that client. An accessor is sensitive management data, but it is not a bearer credential for ordinary Vault requests.

### Lifecycle and configuration

A token lookup can retrieve metadata for the caller token, a token presented directly, or a token identified by accessor where the command and permissions allow it. Metadata can include policies, TTL information, entity context, and whether the token is renewable. The accessor form is useful when an inventory or monitoring system records identifiers rather than raw token strings.

### Operational handling

Revocation by accessor lets an operator target the associated token without placing its secret value in a command. This supports incident workflows where an alert identifies a credential record. The operator must still verify the accessor-to-owner mapping and assess child-token effects. Revoking a parent service token can revoke its children, so identify the affected workload tree before acting.

### Failure and recovery

Accessors do not grant the token’s policies and cannot be substituted into an application Authorization header. An accessor is not a second token or a way to recover the original secret. Protect accessor inventories from unauthorized changes because an attacker with management capability may use an accessor to inspect or revoke credentials, even without authenticating as them.

### Review the effective result

A common lifecycle design stores the accessor in a controlled inventory with an owner, purpose, issue time, and environment. The raw token should be delivered to the workload through a protected channel and should not be copied into that inventory. If a security alert identifies a workload, an operator can map the asset to its accessor, inspect metadata, and revoke the correct credential while preserving separation from the secret value.

The CLI supports token lookup and revocation operations. Use the accessor-specific flags documented for the command, and distinguish them from positional token arguments. A command that accidentally treats a value as a token may fail or expose sensitive data through process arguments. Test the procedure using a disposable non-production token and confirm the audit event records the intended management action.

Accessors have limits. They do not prove that the workload still possesses or uses the token, and a lookup result is a point-in-time record. The accessor may refer to a revoked token, or the inventory may be stale. Correlate with token metadata, application ownership, and recent audit events before taking a disruptive action.

After revocation, verify the token no longer authorizes requests and update the credential inventory. A successful revoke response is not a complete incident closure if a parent-child relationship or other credential remains active. Rotate or reissue the workload credential through its normal auth method, and avoid reusing the old raw token in a rollback.

## How it works in practice

The responder maps an alert record to an accessor in the controlled inventory. They inspect permitted metadata, confirm the owner and environment, then revoke only the identified credential. A follow-up check confirms the intended token is no longer usable. The responder records the impact on child credentials. They confirm that the accessor record belongs to the correct production environment, rather than a similarly named test service. The alert ticket remains free of bearer credentials. The follow-up owner is named. Before acting, compare the accessor metadata with the inventory owner and the alert's workload identifier. A mismatch can indicate stale inventory or an alert attached to the wrong service. Resolve that discrepancy with the credential owner, then repeat the lookup under the authorized management identity. This prevents a plausible-looking identifier from becoming the sole basis for a production revocation.

```shell
vault token lookup -accessor "$ACCESSOR"
vault token revoke -accessor "$ACCESSOR"
# Do not use an accessor as an Authorization token.
```

The lookup identifies the expected token metadata and the revoke targets the mapped workload. The inventory is updated without retaining or exposing the token value. Record the accessor, owner, environment, lookup time, and permitted metadata needed to explain the decision. After revocation, attach the audit event reference and note whether child tokens or service connections were affected. Assign a named owner to rotate or reissue the workload credential and confirm the replacement path works. Never place the bearer token in the incident record. If the accessor cannot be mapped confidently, keep it active only while the incident lead resolves ownership and impact.

A lookup is read-oriented evidence, while revocation is a disruptive state change. Keep those actions distinct in the incident plan. If the owner mapping is ambiguous, pause the revocation and resolve the environment and workload identity first. This prevents a response intended for a test system from interrupting production. Keep the approved replacement authentication path ready before revocation. Review its replacement test in advance. Then close the ticket.

The accessor inventory must have access controls of its own. A support engineer may need to map an alert to a credential owner, while only a smaller response group may be allowed to revoke it. If the inventory is broadly readable, it can reveal operational relationships or enable disruptive revocation attempts. Store only identifiers and metadata required by the process. Reconcile entries after token rotation and remove stale references. The inventory should not become a shadow token store containing both the accessor and raw token. In an incident, validate the environment and owner before taking action because similar workloads may have separate credentials in development, staging, and production. Management requests should identify the exact accessor and verify the result through safe metadata or a subsequent authorization check. This audit trail helps distinguish intended response from accidental revocation of a similarly named service.

Record the accessor owner, environment, lookup outcome, and revocation result under the inventory controls. Never add the raw bearer token to that record.

## Comparison

| Identifier | Authenticates as client | Management use |
|---|---|---|
| Token value | Yes, as bearer credential | Avoid exposing it |
| Accessor | No | Lookup or revoke where authorized |


### Diagnostic review

### Worked diagnostic: an accessor maps to a different environment

An alert for a production worker includes an accessor value, but the controlled inventory maps that accessor to a staging report service. The alert's workload identifier and the inventory owner do not match. The accessor could still identify a real token, but the mapping is not enough to justify revoking it. A mistaken accessor action can interrupt a separate workload even though no bearer value was exposed.

Pause revocation and preserve the alert ID, accessor, inventory version, environment, owner fields, and permitted token metadata. Use the authorized management identity to perform the documented accessor lookup in a controlled environment and compare nonsecret metadata with the service owner and Vault audit events. Do not send the accessor as an application Authorization credential or place a token value in the ticket. If lookup confirms staging ownership, update the alert mapping and notify the production responder that the target remains unresolved. If the inventory is stale, reconcile it through the ownership process before taking an action. For an immediate exposure concern, escalate to the incident lead with the mismatch and use the approved containment procedure.

Once the target is unambiguous, document the reason and expected child-token impact before revocation. Afterward, use an authorized harmless check to confirm the intended credential is no longer usable and attach the audit event reference. Update the inventory with the new state and owner. Keep lookup evidence and revocation evidence distinct: metadata is a point-in-time view, while a revoke is a disruptive state change.
:::predict Evidence: a production alert’s accessor maps to a staging owner, and workload identifiers disagree. What should happen before any revoke?
Pause the action. Verify the accessor through authorized metadata lookup and audit evidence, resolve environment ownership, and escalate the mismatch if containment is urgent. Revoke only after the target is confirmed.
:::

:::warning Common pitfalls
- Treating an accessor as a bearer token. Use it only for supported management operations.
- Storing accessors beside raw token values. Keep the inventory separate.
- Revoking before confirming owner and environment. Map the identifier first.
- Ignoring child-token impact when revoking a parent.
:::

:::exam-lens Exam focus
- Explain what an accessor identifies and what it cannot do.
- Select accessor lookup or revocation for a management task.
- Protect accessor inventories and confirm target ownership.
- Consider the effect on child tokens.
:::

## Summary

- Accessors identify tokens for specific management operations.
- They do not authenticate as the workload.
- Confirm ownership before lookup or revocation.
- Track child-token impact and update the controlled inventory.


For the audit, distinguish a management identifier from the credential used by the workload.
