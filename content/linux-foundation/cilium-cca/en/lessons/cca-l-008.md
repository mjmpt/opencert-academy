---
id: cca-l-008
exam: cilium-cca
objective_ids:
- cilium-cca-network-policy-2
lang: en
title: Choose and validate policy enforcement modes
summary: Predict how default, always, and never enforcement behave, including the direction-specific effect of a
  selecting rule.
origin: ai-draft
sources:
- url: https://docs.cilium.io/en/stable/security/policy/intro/
  title: Policy Enforcement Modes (Cilium)
  checked: '2026-12-13'
  expect:
  - default behavior for policy enforcement
  - With always mode, policy enforcement is enabled on all endpoints
  - With never mode, policy enforcement is disabled on all endpoints
- url: https://docs.cilium.io/en/stable/security/policy/
  title: Overview of Network Policy (Cilium)
  checked: '2026-12-13'
  expect:
  - policy language used to configure network policies in Cilium
  - CiliumClusterwideNetworkPolicy
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Not stated on the current public exam page or exam-language guide
---

:::brief Scenario
A healthcare software team is introducing Cilium policy to a cluster that already hosts several services. The security team wants a phased rollout that measures impact before the application teams rely on restrictive rules. A change request also asks what `always` and `never` mean, and whether a policy can enforce ingress while leaving egress open.
:::

## What you need to know

### The three agent enforcement modes

Cilium documents three policy enforcement modes: `default`, `always`, and `never`. The mode is configured for the Cilium agent, using the Helm value `policyEnforcementMode` or the corresponding `enable-policy` configuration. Confirm the active installation method and configuration source before changing it. A value in a Helm chart, a mounted configuration file, and a running agent can differ if a release has not been applied or rolled out.

In `default` mode, endpoints initially have unrestricted network access. When a policy selects an endpoint, the endpoint permits only traffic allowed by policy, with enforcement evaluated separately for ingress and egress. This is the ordinary model for gradually introducing policy around selected workloads. The first selecting rule matters. A rule with ingress can switch that endpoint’s ingress direction into default-deny behavior; a rule with egress can do so for egress.

In `always` mode, enforcement is enabled for every endpoint, including endpoints that no policy specifically selects. This can be useful where the cluster is designed around policy coverage, but it changes the baseline for workloads that relied on unrestricted access. Validate required cluster communications, including health-related flows described by the Cilium documentation, before enabling it broadly.

In `never` mode, enforcement is disabled for every endpoint even if policy rules select endpoints. Traffic is allowed regardless of those rules. This mode is not a way to test a restrictive policy while leaving the rules active. A policy object may exist and appear syntactically valid, yet it will not enforce traffic in this mode.

### Default-deny is per direction

In the default behavior, ingress and egress do not become restrictive as a pair automatically. If a rule selects an endpoint and has an ingress section, ingress enters default-deny mode for that endpoint. If a selecting rule has an egress section, egress enters default-deny mode. The direction with no selecting rule section can remain unrestricted. Explicit allows then define the traffic that is permitted in the restricted direction.

This distinction helps stage a migration. A team might first control ingress to a database while leaving its required outbound traffic unchanged. That approach still requires careful application testing. A rule can be logically valid and still omit a required source, DNS dependency, monitoring flow, or health check. Document which direction is being restricted and who owns its dependency list.

### Policy selection and rule combination

Policies do not behave like ordered firewall rules where a later rule cancels an earlier one. Cilium describes policy rules as a whitelist model. Matching allow rules contribute to the allowed traffic set. If one applicable rule allows a broad set, a narrower rule does not subtract from that broader permission. When rules overlap, matching traffic in the union is allowed.

Therefore, a rollout review must identify every policy selecting the endpoint, not only the new object in the pull request. Inspect endpoint selectors, ingress and egress blocks, and any broader namespace-level or cluster-wide rules. A narrow rule can introduce default-deny for one direction, while another matching rule may still authorize additional traffic in that direction.

### Explicitly disabling default-deny on a rule

Cilium provides `EnableDefaultDeny` controls for rules that should not activate default-deny when they select endpoints. The documentation gives DNS interception as an example where a policy can be applied without blocking all other traffic. This is a specialized behavior. Do not treat it as a general substitute for modeling allowed flows.

There is a specific limitation for Layer 7 policy: `EnableDefaultDeny` does not apply to Layer 7 rules. Adding a Layer 7 rule without a Layer 7 allow-all can cause drops even when default-deny is explicitly disabled. When a policy includes HTTP, DNS, or other application-layer handling, check the exact rule semantics and test the resulting flow behavior.

### Enforcement mode comparison

| Mode | Endpoint baseline | Policy effect | Change risk |
|---|---|---|---|
| `default` | Unrestricted until selected | Selected directions become default-deny and allow rules define access | New selectors can affect a workload |
| `always` | Enforcement on every endpoint | Rules govern all endpoints under enforcement | Unselected workloads may lose connectivity |
| `never` | Enforcement disabled | Policies do not restrict traffic | Policy presence can create false confidence |

## How it works in practice

The team uses Helm to manage Cilium and decides to pilot ingress restrictions for the `billing-db` Deployment. Before the change, record the installed release, chart values, agent configuration, and the database’s current required inbound sources. Review the rendered configuration rather than assuming that a values file has reached the running agent.

An operator might inspect the current Helm release values with the established cluster administration workflow, then verify the effective Cilium status using the installed Cilium CLI. The precise deployment commands vary by cluster and installation process, so use the change repository’s pinned chart version and approved runbook rather than copying an unverified command into production. The essential check is that the active agent setting is the intended mode and that the policy resource is accepted by the API.

For `default` mode, begin by examining the proposed policy’s selector and direction. If it selects `billing-db` and contains ingress rules, expect ingress to become restricted for selected database endpoints. Enumerate permitted application, migration, monitoring, and operational sources. Test them from representative pods. Then test a connection from a non-approved workload to confirm the boundary. Observe application health and policy drop telemetry during the pilot window.

Review should include a rollback decision before apply. If the database loses a required inbound flow, revert or adjust the policy through the same controlled deployment process. Do not solve an unknown drop by switching the entire cluster to `never`; that removes enforcement globally and can mask the missing dependency. Likewise, do not switch to `always` as a shortcut for enabling restrictions only on the pilot endpoint.

For a broad change to `always`, inventory endpoints without explicit policies and test essential node, health, DNS, and application traffic. Coordinate with service owners and define success checks before the change window. For `never`, communicate that policy rules are not acting as controls while this setting is active, and restore enforcement only after confirming the policy inventory and expected flows. A change record should identify the selected mode and observed runtime state.

### Safe review sequence

1. Confirm which agent configuration source controls the mode.
2. Read the rendered or effective value, not only a local values file.
3. Identify the endpoint selector and whether ingress, egress, or both are present.
4. List every applicable allow rule and required workload dependency.
5. Test allowed and denied flows in a controlled environment.
6. Monitor drops and application health during the rollout.
7. Keep a scoped rollback that restores the prior configuration and policy revision.

### Diagnostic follow-up: reason about the selected direction

A policy selects the billing database and contains an ingress rule for the application. In `default` mode, that selection restricts ingress for the selected endpoints; it does not, by itself, make egress restrictive. Check the active mode and rule direction before interpreting a successful outbound connection as a policy bypass. Another applicable policy may also allow traffic because allow rules are additive. Review the policies selecting the endpoint and their direction-specific effects.

For a pilot, write the expected flow matrix before changing the agent mode: application to database allowed, unapproved peer to database denied, and database egress behavior recorded separately. Test the same cases after the change and observe policy verdicts and application health. If the setting is `always`, all endpoints are subject to enforcement and the team must review endpoints without explicit policies. If it is `never`, policy rules are not acting as controls. Do not use either mode as a quick way to fix one missing flow.

:::predict A selected database endpoint has an ingress allow rule, and an operator assumes its egress is also denied in `default` mode. What should be checked before relying on that assumption?
Check the active enforcement mode and the policy's egress section, then review other policies selecting the endpoint. Enforcement is direction-specific, and allow rules from applicable policies are additive.
:::

:::warning Common pitfalls
- **Assuming `default` means default-deny everywhere.** It starts unrestricted and changes per selected endpoint and direction.
- **Treating `always` as equivalent to `default`.** `always` enables enforcement even on endpoints without selecting rules.
- **Assuming `never` merely logs policy decisions.** It disables policy enforcement and permits traffic.
- **Forgetting the other policies.** Review every rule selecting the endpoint because matching allows combine.
- **Ignoring health traffic.** Check the documented cluster health requirements before broad enforcement changes.
- **Applying the default-deny exception to Layer 7 rules.** The documented exception does not neutralize Layer 7 drops.
:::

:::exam-lens Exam focus
- Compare the baseline behavior of `default`, `always`, and `never`.
- Determine which traffic direction changes when a selected rule has ingress or egress content.
- Explain why multiple allow rules must be reviewed together.
- Recognize the Layer 7 limitation of the default-deny control.
:::

## Summary

- `default` begins with open endpoint traffic and restricts selected endpoints by direction.
- `always` enforces policy on all endpoints, including those without a selecting rule.
- `never` disables enforcement even when policy resources exist.
- Cilium allow rules combine, so broader applicable permissions remain effective.
- Validate effective agent configuration, required flows, and rollback steps before a mode change.
