---
id: awsscs-l-017
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-infra-3.1
lang: en
title: Operate edge rules with logging and controlled change
summary: Use AWS WAF logs, metrics, and staged rule actions to troubleshoot edge security
  without losing evidence or availability.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/waf/latest/developerguide/logging.html
  title: Logging AWS WAF protection pack traffic
  checked: '2026-12-13'
  expect:
  - detailed information about traffic that is analyzed by your web ACL
  - CloudWatch Logs log group
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
  title: Testing and tuning your AWS WAF protections
  checked: '2026-12-13'
  expect:
  - test and tune it in a staging or testing environment
  - count mode with your production traffic
- url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl.html
  title: Configuring protection in AWS WAF
  checked: '2026-12-13'
  expect:
  - propagation time can be from a few seconds to a number of minutes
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
A healthcare scheduling service moved its public API behind CloudFront and attached an AWS WAF web ACL. After enabling a managed rule group, a subset of mobile clients receives intermittent 403 responses, while the origin reports successful responses for many other calls. The on-call security engineer needs evidence that links the edge decision to a rule, a request, and the affected release before changing enforcement.
:::

## What you need to know

### Evidence from WAF logs

AWS WAF logging can provide detailed information about traffic analyzed by a web ACL. Records include when WAF received a request, request details, and the rules that matched. Destinations include an Amazon CloudWatch Logs log group, an Amazon S3 bucket, or an Amazon Data Firehose delivery stream. Choose the destination based on how the team searches, retains, and forwards security data. A central analysis pipeline may favor a stream or bucket, while immediate operational queries may favor CloudWatch Logs.

Logging and request sampling are separate collection paths. The WAF logging configuration affects WAF logs, and redacting fields for logging does not automatically control request sampling or Security Lake collection. Data protection settings govern exclusions or masking across relevant collection mechanisms. Before enabling collection, identify sensitive request fields, access policy, retention, and downstream copies. A log destination with broad permissions can expose tokens, personal data, or session identifiers even when the application is otherwise protected.

### Diagnose a blocked request

Start with a client-visible timestamp, hostname, path, method, and request identifier if available. Correlate that evidence with WAF logs and CloudFront logs, then inspect the terminating rule and matched rule group. Compare the request with a known successful request from the same client version. Look for differences in headers, body structure, encoding, or request size. A 403 alone does not identify whether WAF, the origin, or another layer produced the response.

Metrics and sampled requests help identify trends, but they are not a substitute for complete logs. Sampling offers a view of evaluated requests. Logs support detailed investigation when enabled and delivered. If a team enables logging after an incident, earlier requests are not reconstructed by the later setting. Create a baseline before changing enforcement, and preserve the time window needed for incident response.

### Tune and deploy a fix

AWS recommends validating changes in staging or testing, then using count mode with production traffic before enabling them. Count mode is useful for estimating impact, but it does not prove that every user workflow is safe. Run representative workflows and compare counted matches with application behavior. If a managed rule group flags a legitimate request, investigate the exact rule and request component. Choose a narrow exclusion or scope-down condition, then repeat validation.

Changes to web ACLs and related resources can take seconds to minutes to propagate, with temporary differences between locations. During a deployment, retain the previous known-good configuration and state the rollback trigger. If behavior differs by geography or persists after a change, consider propagation and cache behavior, but use logs and request identifiers rather than assuming either is the cause. A rollback is another configuration update and also requires verification.

### Protect the logging path

Logs should support investigation without becoming a second data exposure. Restrict write permissions to the delivery service and read permissions to approved analyst roles. Use retention aligned with incident response and organizational policy. Avoid placing raw log records in tickets or chat when they contain sensitive values. Where redaction or data protection applies, verify the behavior in the actual collection path. Also review access to exports and analytics systems, because data can move beyond the original destination.

| Evidence source | Useful for | Limitation to remember |
|---|---|---|
| WAF logs | Request details and matched rules when logging is enabled | Does not recreate events from before logging began |
| Request sampling | Quick view of selected evaluated requests | Sampling is not a complete event history |
| CloudFront logs | Viewer and distribution request context | Does not alone explain the WAF rule evaluation |
| Application logs | Handler outcome and application-level errors | Requests blocked before reaching the origin may be absent |

## How it works in practice

The on-call engineer opens the incident with three examples: a failing request and two successful requests from the same mobile release. They normalize timestamps to UTC and record the distribution hostname, path, method, and request identifiers. In the WAF logging destination they locate the matching records, then identify a terminating managed rule. The failing requests include a header ordering and value pattern that the rule treats differently. The application logs show no matching request, which is consistent with the edge decision occurring before origin handling.

The engineer checks whether the rule is in count or block mode and confirms the ACL is attached to the intended distribution. They compare the same traffic in staging, then add a narrow exclusion for the identified rule and the specific API path after review. They do not exclude the whole managed group. With the adjusted rule in count mode, the team replays approved synthetic workflows and monitors production counts through a representative traffic period.

After the evidence shows the false positive is contained, the team enables the intended action in a change window. They monitor WAF logs, CloudFront responses, application error rates, and customer reports. They keep the old ACL definition ready for rollback and account for propagation delay. The incident record includes the matched rule, request samples with sensitive values removed, the configuration revision, and the time when behavior was confirmed at the edge.

For recurring operations, create an alarm around a meaningful metric such as an unexpected rise in blocked requests, but pair it with a runbook that points to logs and affected paths. A sudden increase can be an attack, a client release defect, or a rule rollout. The response should classify those causes before broadening allow conditions. Alert thresholds should reflect the service's normal traffic and an agreed response objective.

:::predict Mobile clients receive intermittent 403 responses after a managed rule group was enabled, while some origin calls succeed. What evidence should the on call engineer collect before changing the rule?
Correlate a failing request timestamp and path across WAF logs, CloudFront records, and application logs, then inspect the terminating rule and action in WAF. Compare affected client requests with successful requests and note the release, headers, and request shape without collecting unnecessary personal data. If evidence points to a false positive, use a narrow scope down or exception and test it in count mode before enforcement. Keep the rule group enabled for other traffic, record the change, and confirm the mobile flow and security signals after deployment.
:::

```oca-lab
{
  "id": "awsscs-017-waf-branch",
  "type": "branch",
  "title": "Trace intermittent edge denials",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Mobile clients report intermittent 403 responses after a managed rule group change. What should the engineer inspect first?",
      "choices": [
        {
          "label": "Correlate a failing request across WAF, CloudFront and application evidence.",
          "verdict": "best",
          "outcome": "The rejection layer and terminating rule can be identified.",
          "explain": "A status code alone does not identify which layer rejected the request.",
          "next": "second"
        },
        {
          "label": "Disable the whole web ACL based on the 403 report.",
          "verdict": "avoid",
          "outcome": "All edge protections are removed without identifying the matching condition.",
          "explain": "Use request evidence to isolate the rule and affected traffic."
        }
      ]
    },
    "second": {
      "prompt": "Logs show one rule falsely matches a mobile request shape. What is the controlled adjustment?",
      "choices": [
        {
          "label": "Replace the managed rule group with an empty ACL.",
          "verdict": "avoid",
          "outcome": "The change removes unrelated protections and does not target the cause.",
          "explain": "Keep the change limited to the evidenced false positive."
        },
        {
          "label": "Add a narrow exception, test in count mode, then validate the mobile flow.",
          "verdict": "best",
          "outcome": "The false positive is addressed while other protections remain active.",
          "explain": "A scoped change can be reviewed before enforcement and checked after release."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a 403 as the diagnosis.** Correlate WAF, CloudFront, and application evidence to locate the rejecting layer.
- **Treating samples as complete history.** Enable and protect a suitable logging destination for investigations that require detailed records.
- **Changing a broad rule group to fix one endpoint.** Target the specific match and repeat tests against unrelated routes.
- **Forgetting data exposure in logs.** Restrict access, retention, exports, and sensitive fields across every destination.
- **Assuming the rollback is instant.** Observe affected edge locations after the rollback configuration propagates.
- **Alerting without a response path.** Pair metrics with log queries, ownership, and an actionable runbook.
:::

:::exam-lens Exam focus
- Select WAF logging when investigators need request and matched-rule detail.
- Distinguish logging from sampling and Security Lake collection settings.
- Trace a blocked request from the viewer through WAF to the origin.
- Apply count mode, narrow exceptions, and representative validation to troubleshoot false positives.
- Include propagation, rollback, and sensitive log data in change planning.
:::

## Summary

- WAF logs can record request details and matched rules in supported destinations.
- Sampling, logging, and Security Lake collection have distinct controls.
- Correlate edge and origin evidence before changing a rule.
- Stage changes, evaluate production in count mode, then enable enforcement deliberately.
- Protect logs and verify behavior after configuration propagation.
