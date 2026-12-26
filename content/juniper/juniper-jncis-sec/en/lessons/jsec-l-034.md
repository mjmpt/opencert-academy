---
id: jsec-l-034
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-identity-4
lang: en
title: Configure and troubleshoot identity-aware policy enforcement
summary: Build an identity policy rollout around source provisioning, safe rule order, and evidence from the SRX
  enforcement point.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/security-policies/topics/topic-map/security-user-role-firewall-policy.html
  title: User Role Firewall Security Policies (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - source-identity-provision all
  - policy is committed even if a user or role is not yet defined
  - policy match is a terminal event
- url: https://www.juniper.net/documentation/us/en/software/jims/JIMS/topics/topic-map/jims-ui-configuration.html
  title: JIMS Administrative User Interface and Configuration (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - enforcement points
  - cannot pull user, device, and group information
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
A managed services provider is replacing a broad subnet allow rule with role-based access to a billing portal. The pilot works for one administrator but fails for a finance user, and the change window closes in an hour. The operator must check role availability, policy order, identity source health, and the actual packet match without opening access for the entire subnet.
:::

## What you need to know

### Make the identity source usable first

An identity-aware policy depends on both a valid role name and an identity source capable of supplying it. The source might be JIMS, an authentication service, a local authentication table, or another supported identity method in the deployment. Configure the SRX as an enforcement point for the chosen service and confirm the service can deliver current user, device, and group information. For JIMS deployments, the JIMS configuration and the firewall-side connection must agree. A firewall that is not configured as an enforcement point cannot obtain the intended identity data from JIMS.

Before a rollout, write down the expected identity chain: authoritative group, resulting SRX role string, source address, and policy using that role. Confirm exact spelling and case conventions used by the configured source. A role called `finance-read` in an access request will not match a differently named group unless the source maps it accordingly. Keep this identity contract alongside the policy change so directory, JIMS, and firewall operators can check the same expected value.

Junos checks user and role names referenced by policies against provisioned identity information at commit time. A missing user or role can produce a warning, but the policy can still commit. A successful commit therefore proves that Junos accepted the configuration syntax; it does not prove that the identity will be present at runtime. Review provisioning output and operational tables before calling the rollout complete.

### Use ordered rules to define failure behavior

Within a zone-pair context, security policies are evaluated in configured order. A match is terminal, so later rules are not evaluated after a policy matches. This makes rule placement part of the access design, not just a formatting choice. If unauthenticated traffic should be redirected, its policy must precede a broader policy that would otherwise match the same traffic. If a sensitive application should be denied to users outside named roles, that deny must also be placed before a general permit that covers the same address and application range.

Build the rule set from narrow to broad. Start with any explicit unauthenticated handling, followed by permitted role-specific access, then a targeted deny for the protected destination, and finally the intended catch-all behavior. The exact action depends on the security design. Review the complete zone-pair policy list because a single broad rule can shadow every carefully written identity condition below it.

| Policy purpose | Example source identity | Intended treatment | Placement concern |
|---|---|---|---|
| Handle users without an identity entry | `unauthenticated-user` | Redirect or deny as designed | Must be evaluated before an overlapping broad rule |
| Permit a named workforce role | `finance-read` | Permit only approved app and destination | Keep address and application scope narrow |
| Block other identities from the sensitive service | `any` for the protected target | Deny or reject as designed | Place before a general permit for that target |
| Preserve unrelated access | `any` | Apply the organization's remaining policy | Broad scope can shadow earlier intended cases |

Do not treat this table as a ready-to-paste policy. It describes the match logic to review against the actual zones, addresses, applications, authentication method, and desired action. Validate the specific platform and Junos release before applying features that depend on authentication services.

### Troubleshoot by layer

When a user reports a denial, first identify the packet's actual source address and zone pair from the flow or session evidence. Then check whether the identity table associates that address with the expected user and role. Next verify that the role is available for provisioning and is spelled as the source supplies it. Finally inspect policy ordering and every match field. This sequence distinguishes a missing identity, a role mismatch, and an ordinary destination or application mismatch.

When identity data is stale, investigate the data producer and distribution path. For a JIMS deployment, check the JIMS service, source collection, enforcement point definition, and the SRX connection. If the SRX has current identity but the wrong action, focus on the policy list and match criteria. Avoid changing multiple layers at once, because doing so removes the evidence that identifies the fault.

## How it works in practice

For the billing portal change, the team agrees that `finance-read` should reach HTTPS at the portal while other user groups must not. The operator stages the change and follows this review sequence:

1. Confirm the identity source has an active finance user and that it supplies the expected group or role. For JIMS, verify the firewall is listed and configured as an enforcement point and that the identity information is reaching it.
2. Before policy commit, check what names Junos can provision:

```text
show security user-identification source-identity-provision all
```

Compare the output with the role value planned for the match. If it is absent, correct the source or mapping instead of assuming commit success will create it.

3. Inspect the active policy configuration and sequence for the correct zone pair:

```text
show security policies
```

Confirm that the unauthenticated path, the `finance-read` allowance, any protected-resource deny, and broader policies appear in an order that gives each rule a chance to match.

4. Commit through the normal change process, then test with a finance account and a non-finance account. Confirm the source address seen by the SRX and the identity associated with that address. Test the portal application specifically, and verify basic reachability separately.
5. Review the resulting session and logs. A finance user's entry with the expected role but a deny points toward policy ordering or a different match field. A missing entry points toward authentication, collection, or distribution. A permit for a non-finance user suggests a broader earlier policy or an incomplete protected-resource deny.

For an unknown-user redirect design, the critical ordering check is concrete: the rule matching `unauthenticated-user` must precede the policy with an overlapping `source-identity any` match. Otherwise, the broad rule can terminate lookup before the redirect policy is considered. Confirm the effective sequence after commit and inspect the matched policy during a controlled test.

If the role exists in the source but not at the SRX, do not widen the policy to `any` during troubleshooting. Check the enforcement connection, identity table updates, and address association. A narrowly scoped test can use a controlled account and known destination while the normal access boundary remains intact. Record the observed table state and policy match so the identity and firewall teams can resolve the correct layer.

:::predict A finance role policy commits with a warning that the role is not yet defined. The test packet matches the zone pair but falls through to the unauthenticated rule. Should the operator add a temporary subnet permit before the window closes?
No. A successful commit with an undefined identity does not establish runtime role availability, and a subnet permit would authorize unrelated sources. Check the configured identity source, exact role spelling, enforcement-point status, and the SRX identity table for the test address. Then inspect policy order and the actual match result. If the source has not provisioned the role, defer the identity-dependent rollout or use the approved existing control while resolving provisioning. Record the evidence and retest after the mapping appears. This preserves the intended boundary while distinguishing identity readiness from rule ordering.
:::

```oca-lab
{
  "id": "jsec034-identity-pilot-gate",
  "type": "branch",
  "title": "Gate the identity policy pilot",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "The role is undefined at commit and the test source is unauthenticated. What first?",
      "choices": [
        {
          "label": "Check the configured source, exact role value, enforcement point, and table entry for the address.",
          "next": "policy",
          "verdict": "best",
          "outcome": "identity choice 1: Evidence isolates the decision.",
          "explain": "Commit acceptance does not prove runtime identity. These checks distinguish provisioning from policy behavior."
        },
        {
          "label": "Permit the whole finance subnet temporarily.",
          "verdict": "avoid",
          "outcome": "identity choice 2: The proposed shortcut lacks support.",
          "explain": "A subnet permit bypasses the intended role check and may include unapproved users."
        }
      ]
    },
    "policy": {
      "prompt": "The role now appears in the table, but traffic still misses the permit. What next?",
      "choices": [
        {
          "label": "Check zone pair, policy order, other match fields, and the session match result.",
          "verdict": "best",
          "outcome": "policy choice 1: The next action is bounded and verifiable.",
          "explain": "With identity present, packet context and ordered policy evidence become decisive."
        },
        {
          "label": "Reconfigure JIMS repeatedly because a denied packet proves it is broken.",
          "verdict": "avoid",
          "outcome": "policy choice 2: The alternative exceeds or ignores the evidence.",
          "explain": "The role is present in the SRX table, shifting evidence to policy context."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a successful commit as proof of role availability.** Junos can commit a policy with an undefined user or role and warn about it. Check provisioned names and runtime entries.
- **Putting a broad permit above the identity rules.** Policy lookup stops at the first match. Inspect the full zone-pair order after every change.
- **Using `any` as a quick diagnostic fix.** This conceals identity-path failures and can grant access to users outside the intended group. Test with a controlled account and preserve the narrow match.
- **Troubleshooting only the directory.** A correct group does not prove JIMS correlated the address or that the SRX received the entry. Verify each handoff.
- **Changing source, role mapping, and policy together.** Multiple simultaneous changes make it difficult to identify the failing layer. Change one boundary at a time and capture the resulting evidence.
:::

:::exam-lens Exam focus
- Explain why enforcement points and identity source connectivity are prerequisites for identity-aware policies.
- Interpret provisioned user and role information and understand commit warnings.
- Apply first-match policy sequencing to unauthenticated, role-specific, and broad rules.
- Select checks that separate identity collection problems from policy-match problems.
:::

## Summary

- Configure the identity source and SRX enforcement point before depending on role matches.
- A committed policy may refer to a role that is not yet provisioned, so verify names and runtime entries.
- Ordered policy lookup stops at the first matching policy; broad rules can shadow identity handling.
- Troubleshoot from packet source and identity table through role provisioning, policy order, and session result.
- Keep production access narrow while diagnosing the identity distribution path.
