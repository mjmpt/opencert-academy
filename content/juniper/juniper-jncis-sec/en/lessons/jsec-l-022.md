---
id: jsec-l-022
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-6
lang: en
title: Use Encrypted Traffic Insights without decrypting sessions
summary: Understand the metadata and certificate workflow used to assess encrypted connections and verify ETI operation.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/concept/atp-cloud-encrypted-traffic-insights-overview.html
  title: Encrypted Traffic Insights Overview
  checked: '2026-12-13'
  expect:
  - without intercepting and decrypting the traffic
  - sends it to the ATP Cloud for analysis
  - threat score of the host is recalculated
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/task/atp-cloud-encrypted-traffic-insights-configure.html
  title: Configure Encrypted Traffic Insights
  checked: '2026-12-13'
  expect:
  - Attach the security-metadata-streaming policy to a security firewall policy
  - show services security-metadata-streaming http statistics
  - show services security-metadata-streaming http whitelist
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/atp-cloud-encrypted-traffic-analysis-details.html
  title: Encrypted Traffic Insights Details
  checked: '2026-12-13'
  expect:
  - encrypted traffic insights only detects malicious threats but does not block it
  - Threat Level at Time
  - Date/Time Seen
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
A university security team receives a privacy complaint after a proposed TLS inspection rollout was described as the only way to find malware callbacks. The team needs visibility into suspicious encrypted sessions without terminating and decrypting them. You are asked to explain what Encrypted Traffic Insights (ETI) observes, what it sends for analysis, and what action the SRX can take afterward.
:::

## What you need to know

### ETI analyzes connection evidence, not decrypted payloads

ETI is designed to detect threats hidden in encrypted traffic without intercepting and decrypting the session. The SRX Series Firewall observes connection details and metadata, including certificate information and connection patterns, then sends relevant evidence to ATP Cloud. ATP Cloud uses behavioral analysis and machine-learning capabilities to classify the activity. The encrypted application payload is not exposed through TLS decryption as part of this design.

This changes both the visibility and the limits of the control. The security team can gain threat context without installing a trusted interception certificate on every endpoint or re-signing every session. At the same time, ETI cannot provide a plaintext copy of the user's encrypted request or response. It should be treated as an additional detection source alongside endpoint controls, DNS security, and policy logging, not as a substitute for every form of inspection.

During the documented flow, a client behind an SRX requests an internet resource. The firewall receives the server response and extracts the server certificate. It compares the certificate signature with blocklist certificate signatures received through the ATP Cloud feed. A match can cause the connection to be blocked at the firewall. The SRX also gathers metadata and connection statistics and sends them to ATP Cloud for analysis. The cloud classifies the connection as benign or malicious. If it detects malicious activity, the host threat score is recalculated. When the score crosses the configured threshold, the host can be added to the infected-host list and blocked according to SRX policy.

The sequence combines an immediate local comparison with a cloud analysis step. These steps should not be collapsed into a claim that the cloud decrypts or scans the complete payload. The certificate signature comparison uses the feed available to the SRX. Behavioral analysis uses the transmitted metadata and connection statistics. A resulting infected-host decision is conditional on the score and device policy.

### Detection and enforcement have separate owners

ETI reports suspicious encrypted destinations and their context. The detailed view can show the external server, threat summary, time range, affected hosts, protocol, data transfer, device, related domains, signatures, and certificate information. The page also distinguishes the threat level at the time of an event and the status of the communication. Juniper notes that ETI itself detects malicious threats but does not block them at that reporting layer. Blocking may be performed by features such as infected-host handling based on score and customer policy, or by a certificate blocklist match on the SRX.

This distinction prevents a common operational mistake. Seeing an ETI detection does not prove that the underlying session was denied. Check the device's policy and event logs for enforcement. Conversely, an allowlist exception for an external server changes detection behavior, so it should be narrowly scoped and reviewed. If analysts disagree with a classification, the portal supports reporting a false positive; Juniper says that the report does not itself change the verdict.

### Configuration binds streaming to traffic policy

Before enabling ETI, enroll the SRX with ATP Cloud. Configure a security-metadata-streaming policy for the encrypted C2 detection and attach that named policy under the relevant firewall security policy's application-services hierarchy. Commit the change. The policy attachment matters: a defined metadata-streaming policy that is not referenced by matching security policies is not sufficient to cover the intended sessions.

Use the platform's operational statistics to verify that sessions are inspected, allowlisted, or detected, and that records are submitted successfully. Submission failures indicate a different issue from zero detections. Check the whitelist when expected traffic is omitted. Validate trust boundaries and privacy requirements before expanding coverage, because metadata can still reveal communication patterns even when content remains encrypted.

| Mechanism | What it examines | Typical role |
|---|---|---|
| TLS decryption proxy | Decrypted session content after interception | Content inspection where policy and certificate deployment permit it |
| ETI | Certificates, metadata, connection statistics, and patterns | Threat detection without decrypting the session |
| Infected-host policy | Host threat state and later traffic | Enforcement after a host score or feed condition is met |
| Certificate blocklist | Server certificate signature against a feed | Local connection block when a signature matches |

## How it works in practice

The university begins with a pilot security policy for a small research VLAN. The SRX is already enrolled, and the change owner identifies the trust-to-untrust policies that carry the lab's HTTPS traffic. The operator defines and attaches the metadata-streaming policy using the documented hierarchy:

```text
set services security-metadata-streaming policy sms_policy http detections encryptedc2 action permit
set services security-metadata-streaming policy sms_policy http detections encryptedc2 notification log
set security policies from-zone trust to-zone untrust application-services security-metadata-streaming-policy sms_policy
commit
```

The second direction is configured only if that traffic direction is part of the design and the relevant policy exists:

```text
set security policies from-zone untrust to-zone trust application-services security-metadata-streaming-policy sms_policy
```

After the commit, the operator checks the streaming counters:

```text
show services security-metadata-streaming http statistics
show services security-metadata-streaming http whitelist
```

The statistics help separate inspected sessions from detected sessions and successful submissions from failures. If inspection rises but submissions fail, the operator investigates service reachability and enrollment. If the external server is listed as allowlisted, the analyst checks who approved the exception and whether its address range remains correct. A zero detection count during a brief pilot is not proof of failure; compare it with expected traffic and the counters that show whether inspection and submission occurred.

When ETI identifies a suspicious server, the analyst opens its details and compares the event time with proxy, endpoint, DNS, and firewall records. The analyst reviews the hosts, threat level at time, connection status, domains, signatures, certificate details, and transfer volumes. This context helps determine whether the event is a real incident or a false positive. If evidence supports containment, the operator uses the separately configured host or security policy action and confirms the result in device logs. They do not assume that the ETI detail page itself blocked the connection.

```oca-lab
{
  "id": "jsec-eti-metadata-triage",
  "title": "Trace missing ETI metadata",
  "prompt": "Use session and service evidence to locate why a permitted encrypted flow lacks an ETI record.",
  "start": "policy_match",
  "nodes": {
    "policy_match": {
      "prompt": "Two sessions are permitted. At 10:06 the policy export counter increments and certificate metadata appears. At 10:11 the application works, but the export counter does not increment. What is the next check?",
      "choices": [
        {
          "label": "Compare the 10:11 session against the intended ETI policy match and its eligibility conditions, then record the matched rule.",
          "next": "stream_path",
          "verdict": "best",
          "outcome": "The session path is isolated before service changes.",
          "explain": "The differing export counter points to policy matching or eligibility. Confirm the session context first so an unrelated service change does not mask a classification error."
        },
        {
          "label": "Enable TLS decryption for the subnet so ETI can see the application payload.",
          "verdict": "avoid",
          "outcome": "An unnecessary inspection change is proposed.",
          "explain": "ETI metadata visibility does not require payload decryption. Decryption changes privacy and policy scope while leaving the missing export match unexplained."
        }
      ]
    },
    "stream_path": {
      "prompt": "The session matches the export policy, but the ETI service status shows a streaming retry at 10:11 while ordinary application reachability is normal. What should the administrator verify next?",
      "choices": [
        {
          "label": "Check the documented streaming destination, source path, and time-correlated service logs, then retest one permitted session.",
          "verdict": "best",
          "outcome": "The service path is checked with bounded evidence.",
          "explain": "A retry with a confirmed policy match shifts attention to the streaming dependency. Correlate destination and source path before making a scoped correction."
        },
        {
          "label": "Broaden the export policy to all encrypted sessions and wait for the next daily report.",
          "verdict": "avoid",
          "outcome": "The change expands scope without diagnosing the retry.",
          "explain": "The rule already matches this session. A broader export increases scope and the daily report delays verification of the known streaming failure."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Describing ETI as TLS decryption.** It uses metadata and connection patterns without decrypting application traffic.
- **Assuming every detection blocks traffic.** Verify the SRX enforcement path and the event's communication status.
- **Defining but not attaching the streaming policy.** Confirm the matching security policies reference it.
- **Treating a failed submission as a clean result.** Inspect submission counters and enrollment state.
- **Ignoring allowlists during triage.** Check whether an exception explains why an expected destination is absent.
- **Claiming that false-positive reporting changes a verdict.** The report requests investigation and does not change it directly.
:::

:::predict At 10:06, an encrypted connection is permitted and ETI reports certificate metadata; at 10:11, an otherwise similar connection has no ETI record, while application traffic remains reachable and no decryption policy is configured. Which evidence should be checked first to distinguish expected visibility limits from a streaming or policy mismatch?
Compare the two sessions against the ETI eligibility and traffic policy path, then check the configured streaming destination and service status for the relevant interval. ETI uses connection and certificate metadata and does not require payload decryption. Reachability of the application does not prove that the session matched the policy that exports metadata. Do not enable decryption as a diagnostic shortcut; use the documented ETI status and logs to identify where the expected record stopped.
:::

:::exam-lens Exam focus
- Describe the metadata-based ETI workflow from SRX observation to cloud classification.
- Distinguish ETI from SSL proxy decryption and from host-level enforcement.
- Identify the configuration dependency between the streaming policy and security policy.
- Interpret inspection, detection, submission, and allowlist evidence separately.
:::

## Summary

- ETI detects threats in encrypted sessions without intercepting and decrypting them.
- The SRX provides certificate and connection metadata for ATP Cloud analysis.
- A local certificate match, cloud classification, and infected-host response are distinct stages.
- ETI reporting does not by itself establish that the session was blocked.
- The streaming policy must be attached to the relevant firewall security policy.
- Statistics and whitelist output help diagnose coverage and submission behavior.
