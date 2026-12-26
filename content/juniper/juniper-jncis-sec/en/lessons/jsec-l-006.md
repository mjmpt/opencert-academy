---
id: jsec-l-006
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-idp-3
lang: en
title: Control IDP rule order and handle exceptions safely
summary: Use rule ordering, terminal behavior, exemptions, and runtime checks to keep an IDP policy predictable
  during incident response.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-policy-rules-and-rulebases.html
  title: IDP Policy Rules and IDP Rule Bases (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - ordered set of rules
  - exempt rulebase works in conjunction
  - The exempt rulebase works in conjunction with the intrusion prevention system
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-policy-templates.html
  title: Predefined IDP Policy Templates (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - predefined IDP policy templates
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
A managed service provider sees repeated IDP alerts for a vulnerability scanner used by its own operations team. The scanner is authorized for a narrow maintenance subnet, but it shares a destination service with customer traffic. The incident lead must reduce noise without hiding real attacks, and must confirm the intended policy compiled and reached the firewall data plane.
:::

## What you need to know

### Rule order is operational logic

An IPS rulebase is ordered. The order can affect which rules are considered and whether later matching stops. A terminal rule stops matching rules for a session after it matches. This makes rule placement and terminal behavior part of the security design, not just a formatting preference. Review the sequence after adding a rule, moving one, or changing a template-derived policy.

Juniper documents an explicit CLI operation for positioning a rule before another rule. For example, an administrator can insert a more specific rule before a broader rule. Before doing so, determine whether the rule is intended to add a specialized response or to suppress a broad response. Read neighboring rules and document why the ordering change is necessary. A narrow rule placed after an earlier terminal rule may never be reached.

The match itself may include zones, addresses, application, and attack objects. A rule for an approved scanner should identify the exact source range and the relevant attack condition. Do not equate “authorized tool” with “trusted traffic.” A compromised scanner or an unexpected payload can still require investigation. The exception should address the observed false positive, not disable inspection for the entire scanner segment.

### IPS and exempt rulebases

The IPS rulebase identifies traffic and attack objects, then specifies outcomes such as dropping a packet, closing a connection, or logging an event. The exempt rulebase works with the IPS rulebase to exclude a specific source, destination, or pair from matching an IPS rule. Juniper notes that the system checks the exempt rulebase when traffic matches an IPS rule and before it performs the IPS action. Thus exemption design changes enforcement, not merely log presentation.

The exempt rulebase has limits. Its match conditions do not include an application field, which is treated as `any`. This means a rule scoped only to a host pair can exclude matching attack objects across applications for that pair. The source and destination scope must therefore be chosen carefully. If the requirement is specific to one application, consider whether the IPS rule itself can be narrowed instead of relying on an exempt rule that cannot express that application match.

Exemptions can reduce false positives, but they can also remove useful visibility. Juniper provides logging support for exempt rule matches in applicable configurations, which can help operators understand what is being excluded. Preserve that evidence when available and make the exception visible to monitoring staff. An exemption with no owner or expiration criteria tends to become permanent even after the underlying test or application has changed.

### Templates and runtime validation

Predefined IDP policy templates can serve as starting points. Juniper recommends making a copy and modifying the copy, which keeps local changes separate from source templates. Device memory also matters for template selection. Juniper documents separate 1G and 2G client/server variants and warns that a mismatched template can cause compilation errors or limited coverage. Confirm the device model and memory before deployment.

Configuration and runtime state can diverge. A commit can succeed while IDP policy compilation and data-plane push continue, or a compilation failure can leave the actual running policy different from the one visible in configuration. Use the IDP status command and relevant IDP logs to establish the running policy and compilation outcome. During a maintenance window, preserve a before-and-after record of the configured policy, runtime status, and a controlled test event.

| Change choice | Benefit | Risk to control |
|---|---|---|
| Narrow IPS match | Keeps inspection while limiting a noisy rule's scope | A mistaken scope can leave intended traffic uninspected |
| Add exempt rule | Excludes a verified false positive from IPS action | Exempt match can cover more protocols than expected |
| Reorder or mark terminal | Makes rule processing explicit | A broad earlier terminal rule can shadow later logic |
| Edit vendor template in place | Fast initial adjustment | Future template operations may overwrite local changes |
| Copy template then modify | Separates local policy ownership | Still requires correct device-specific template selection |

## How it works in practice

The provider first confirms scanner source addresses from the asset inventory and the maintenance ticket. The security engineer identifies the alert's attack object and destination. They inspect the current IPS rule sequence and test whether a less broad traffic match can remove the unwanted event while preserving inspection for customer sessions. Only if the attack is a verified false positive for that exact scanner-to-service flow does the team consider an exemption.

The engineer checks the exempt rule's source and destination, remembering that its application match is `any`. They compare the exclusion against all services reachable between those hosts. If the pair carries unrelated management or customer protocols, they reject the exemption and adjust the IPS match or use a more suitable segmentation boundary. If the pair is dedicated and the exception is justified, the change record states the signature, observed payload, owner, review date, and expected monitoring signal.

For a rule-order correction, an example configuration-mode operation is:

```text
insert security idp idp-policy provider-policy rulebase-ips rule scanner-observation before rule general-server-protection
```

This command changes sequence; it does not create the rule or prove that it is correct. The administrator reviews the candidate configuration and verifies the rule names and hierarchy before commit. If a terminal rule appears earlier, the reviewer tests whether the proposed rule can be reached. The change plan also includes a rollback command or prior configuration checkpoint under the provider's normal change process.

After the commit, the operator checks configured policy and runtime status. A useful verification sequence is:

```text
show security idp
show security idp status
```

The first command helps inspect configuration. The second helps verify operational IDP state and the running policy. If the expected policy is not running, the operator checks IDP logs for compilation or loading errors and resolves those before calling the change successful. A synthetic event should use an approved, non-destructive test method and a controlled endpoint. The team verifies that the event appears with the expected rule and action; it does not send exploit traffic at a production service.

During the observation period, compare alert volume and application health with the baseline. A lower alert count alone is not success, because it could indicate that the exemption is too broad or the policy failed to load. Confirm that representative non-exempt traffic still triggers the expected rule and that the approved scanner no longer creates the identified false positive. If coverage cannot be demonstrated safely, revert the exception and continue the analysis in a lab or maintenance window.

Close the ticket with the final rule order, exemption scope if one was added, status output, test result, and monitoring owner. Set a review condition such as the scanner subnet changing or the application being retired. This creates a future prompt to remove stale exceptions. It also gives another administrator enough context to tell a deliberate policy choice from an accidental hole.

:::warning Common pitfalls
- **Moving a rule without checking terminal rules.** Inspect earlier rules and confirm the intended rule can still be evaluated.
- **Exempting an entire subnet for one scanner alert.** Use verified endpoints and attack context, then assess all applications between them.
- **Assuming an exempt rule can match one application.** Its application condition is `any`; narrow the IPS rule when application scope is required.
- **Changing a vendor template directly.** Work from a copy and preserve the original as a known baseline.
- **Selecting a template without checking memory requirements.** Match the documented template variant to the device capacity.
- **Equating commit success with active inspection.** Confirm the runtime policy and inspect logs when compilation or loading is incomplete.
:::

:::predict After a rule reorder, a permitted test flow matches a broad earlier rule and never reaches the narrow inspection rule. An engineer proposes disabling the broad rule globally. What evidence should guide correction?
Use ordered rule matches and the test flow criteria to identify overlap. Correct the specific ordering or match scope through review, then repeat intended-match and unrelated-flow tests. A global disable can remove coverage for other traffic and does not explain the precedence issue.
:::

:::exam-lens Exam focus
- Explain why rule sequence and terminal behavior affect policy results.
- Choose between narrowing an IPS rule and creating an exempt rule.
- Recognize the application-matching limitation of exempt rules.
- Identify why local template changes should use a copy.
- Select runtime status and log evidence to validate policy deployment.
:::

## Summary

- IDP rule order can change which rule acts on a session.
- Exempt rules are checked before the IPS action and can suppress detection for a host pair.
- Exempt rules do not provide application-specific matching.
- Copy templates and select a device-appropriate variant before local changes.
- Verify the running policy after commit and preserve monitoring evidence.
