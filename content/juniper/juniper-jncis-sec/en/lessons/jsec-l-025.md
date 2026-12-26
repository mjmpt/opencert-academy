---
id: jsec-l-025
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-9
lang: en
title: Diagnose an SRX connection to ATP Cloud
summary: Trace an ATP Cloud alert from firewall policy through service connectivity, then collect focused
  evidence.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-troubleshooting/topics/concept/atp-cloud-troubleshooting-overview.html
  title: Juniper ATP Cloud Troubleshooting Overview
  checked: 2026-12-13
  expect:
  - SRX Series Firewall can’t communicate with cloud
  - Files not being sent to cloud
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/concept/srx-firewall-commands-for-atp-cloud.html
  title: SRX Series Firewall Commands to Configure Juniper ATP Cloud
  checked: 2026-12-13
  expect:
  - show services advanced-anti-malware status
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
A regional hospital’s security team reports that a newly enrolled SRX stopped showing malware verdicts after a routing change. Ordinary traffic still passes, and no policy deployment was recorded. The network administrator must determine whether the firewall can reach ATP Cloud, whether the intended policy is active, and whether files are reaching the analysis service before changing enforcement.
:::

## What you need to know

### Separate the failure domains

ATP Cloud troubleshooting is easier when you divide the path into distinct checks. First confirm the firewall’s connection to the cloud service. Then confirm policy and profile selection on the SRX. Finally, inspect counters and logs to determine whether relevant sessions and files are being handled. A successful cloud connection alone does not prove that the correct traffic is selected for inspection. Conversely, an empty detection dashboard does not prove that the connection is down. It may mean that no qualifying traffic was sent.

Use the operational commands to collect evidence before changing configuration. `show services advanced-anti-malware status` reports connection status between the service and the firewall. The policy command shows the effective policy view used for debugging, while the profile command can help confirm which files are being sent. Statistics can show processed sessions and blocked sessions. Interpret each result in the context of the complaint and the traffic that should have triggered inspection.

### Check the network path and prerequisites

When the status indicates a connectivity problem, identify the cloud server hostname shown by the status output. Check that the SRX can resolve that name and has a usable route toward it. A routing policy change can leave general user traffic functional while removing the route used by the security service. The troubleshooting guide directs administrators to examine DNS and routing, certificates, and Routing Engine status when the firewall cannot communicate with the cloud.

Do not infer that a successful ping proves the service channel is healthy. ATP Cloud uses a service connection, so name resolution, routing, certificates, and the application’s own connection status all matter. Use the diagnostic command to verify Internet connectivity before enrollment when the device has not enrolled. Use the data-connection request when you need to test the connection by establishing a web socket and sending payloads. These commands answer different operational questions, so choose the one that matches the symptom.

### Confirm policy and content selection

If the connection is established, examine the effective advanced anti-malware policy and profile. Compare the configured policy with the intended security rule and the observed traffic. Check that the firewall security policy enables the relevant application service, and verify that the file type and protocol are within the configured inspection scope. An overly narrow rule can produce a healthy service status with no samples reaching the cloud.

A useful diagnostic sequence is to compare one known test flow with a control flow. Record source, destination, application, rule name, file type, and timestamp. Confirm that the matching firewall rule invokes the intended service. Then compare the service counters before and after the test. Avoid changing multiple policies at once, because that destroys the evidence about which condition was wrong.

### Choose low-risk evidence collection

Start with read-only operational commands. If they do not isolate the issue, use targeted trace options for the relevant component, such as connection, policy, content, or daemon behavior. Trace output can contain operational details and can grow quickly, so set a bounded file and a narrow flag. Review the settings before committing them. Remove temporary tracing after collecting a short reproduction window, then retain only the necessary evidence under the organization’s logging rules.

| Observation | Likely area to investigate | Next useful check |
|---|---|---|
| Service status is disconnected | DNS, route, certificates, service connection | Hostname resolution, route, diagnostic or data-connection test |
| Status is connected, policy view is unexpected | Policy deployment or rule selection | Effective policy and matching security rule |
| Status and policy look correct, counters do not move | Traffic does not match or no eligible file is present | Profile, application service, test flow, before and after statistics |
| Counters move but dashboard is stale | Reporting path, time window, or account view | Device logs, cloud view, timestamps, and reporting scope |

## How it works in practice

Use a controlled test rather than a broad production change. The change ticket names a test client, a permitted test destination, and a harmless test file that the organization is authorized to use. First capture the current service status and counters. Then verify that the intended SRX policy is selected. If the device is disconnected, resolve the path problem before altering the inspection policy.

A practical read-only collection might look like this:

```text
show services advanced-anti-malware status
show services advanced-anti-malware policy
show services advanced-anti-malware profile
show services advanced-anti-malware statistics
show log messages | match "anti-malware"
```

The exact log messages depend on the event and software release. Do not treat the sample filter as a complete diagnostic. If status lists a cloud hostname, check the device’s DNS and routing for that name using the tools available in the installed Junos release. If a route is missing, confirm the intended routing instance and next hop with the network owner before adding one. A security service that uses an unexpected egress path may violate the design even if it becomes reachable.

If the device is not enrolled, the administrator can use the documented diagnostic before enrollment. For an already enrolled firewall with suspected service-channel failure, the data-connection request is a more direct test. Run only the command appropriate to the case, capture its result, and correlate it with the status output. Avoid repeatedly triggering enrollment as a generic repair; enrollment is a lifecycle operation, not a substitute for diagnosing routing or certificate problems.

When connectivity is healthy, check policy behavior using a known matching flow. Read the policy output and compare its profile and action with the approved design. Capture statistics immediately before and after the test. If the session count changes but the file transfer count does not, review the profile and traffic eligibility. If neither changes, verify that the flow actually traverses this SRX and matches the expected rule. If the profile is incorrect, stage a narrow policy correction and review its impact before commit.

Use trace options only after basic status and policy checks. For example, an administrator could configure a temporary trace file and a connection or policy flag under the advanced anti-malware service. Validate the candidate settings with the corresponding `show services advanced-anti-malware` configuration display before committing. Reproduce the issue for a short interval, inspect the trace, and disable tracing. Preserve command output, timestamps, configuration revision, and test-flow details in the ticket. This evidence gives the next shift a way to distinguish a cloud reachability fault from a rule-selection fault.

A good resolution record states which layer failed, what observation confirmed it, and how the fix was verified. It should not say only “ATP fixed.” Record whether DNS, routing, certificate validation, policy matching, or file selection changed. After the change, repeat the same test and confirm both service status and the expected counter movement. Then review normal traffic and alerts to ensure that the correction did not broaden inspection or block unrelated sessions.

:::warning Common pitfalls
- **Treating a quiet dashboard as proof of disconnection.** Check service status and traffic counters before drawing that conclusion.
- **Changing the policy before checking connectivity.** A disconnected service will not be repaired by broadening a rule.
- **Using a generic reachability test as the only evidence.** Confirm the service’s own status and, when needed, its data connection.
- **Ignoring the effective policy view.** The intended configuration may not be the policy currently selected for the traffic.
- **Leaving verbose tracing enabled.** Collect a bounded sample, then disable temporary tracing.
- **Testing with uncontrolled traffic.** Use a documented test flow so counter changes can be attributed to the test.
:::

:::predict At 14:02, an SRX reports ATP Cloud connection failures after a routing change; policy commits succeeded, DNS resolves the service name, and a second firewall on the same subnet remains connected. Which failure domains should be compared before altering security policy?
Compare the affected SRX's route and source address selection, interface reachability, service prerequisites, and time-aligned service logs with the working peer. DNS resolution and a successful commit do not establish that the firewall can reach the service endpoint over the intended path. The neighboring firewall narrows the issue but may use a different route, source interface, or configuration. Gather read-only evidence and change the failed dependency only after identifying where connectivity diverges.
:::

:::exam-lens Exam focus
- Choose the ATP Cloud operational command that answers a connection, policy, profile, or statistics question.
- Distinguish cloud reachability from traffic selection and file submission.
- Investigate DNS, routing, certificate, and Routing Engine conditions when the firewall cannot communicate with the service.
- Use targeted trace collection only after simpler status and policy checks.
:::

## Summary

- Troubleshoot ATP Cloud by separating connectivity, policy selection, and traffic-processing evidence.
- Service status, effective policy, profile, and statistics provide different views.
- Resolve DNS, routing, or certificate issues before changing enforcement policy.
- Use a controlled flow and compare counters before and after it.
- Bound temporary tracing and record the evidence that supports the repair.
