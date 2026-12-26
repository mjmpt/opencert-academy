---
id: jsec-l-008
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-idp-4
lang: en
title: Diagnose IDP events and missing detections
summary: Trace an IDP alert from policy logging through device status and event records while controlling log volume.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-event-logging.html
  title: IDP Event Logging (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - IDP generates event logs when an event matches an IDP policy rule
  - log suppression is enabled by default
- url: https://www.juniper.net/documentation/us/en/software/junos/idp-policy/topics/topic-map/security-idp-policies-overview.html
  title: IDP Policies (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - verify the IDP policy compilation and load status
  - Display the IDP log files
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
A managed services provider receives a report that a customer saw suspicious outbound traffic, but the SIEM contains no matching IDP alert. The SRX administrator must determine whether the flow crossed the device, whether the active policy matched it, and whether event logging forwarded useful evidence. The investigation must preserve records and avoid creating a second outage through indiscriminate logging changes.
:::

## What you need to know

### A detection and its event record

IDP event logs are generated when traffic matches a rule whose logging behavior is enabled. Detection and event visibility therefore depend on several links: the traffic must reach the inspection point, the active policy must contain an applicable rule, the match conditions must fit the flow, and logging must be enabled for the relevant event. A missing SIEM record alone does not identify which link failed. Start with the narrowest observable fact and move through the chain.

Standard Junos system logging continues when IDP is enabled. IDP attack events add detailed records to the normal device messages. These are different streams of evidence, even though both may be collected centrally. A successful system log pipeline does not establish that the specific IDP rule logged an attack. Conversely, an IDP event on the device that never reaches the SIEM points toward forwarding, filtering, or collector-side processing rather than detection logic.

Event records may include attack identity, source and destination context, and information useful for triage. The documentation notes that some fields, including elapsed time and byte or packet counts, are not populated in the IDP attack event message. Do not interpret an absent field as proof that no data moved. Correlate with flow records, firewall session information, or other approved telemetry when the incident requires traffic volume or timing details.

### Log suppression and volume

An active attack can generate a burst of repeated events. Juniper IDP supports log suppression to consolidate repeated events from the same or similar sessions over a period. The documentation says log suppression is enabled by default. Suppression reduces repetitive output and can protect management and logging systems from excessive volume. It also means the number of records is not necessarily the number of matching packets or sessions.

Do not disable suppression merely because an analyst expects one record per packet. First determine whether the existing aggregate record contains enough detail for the investigation. If more detail is justified, define the needed scope and duration, estimate the expected log rate, and confirm storage and collector capacity. Ensure that the change has an owner and a restoration step. A focused temporary diagnostic is easier to assess than a global increase in event volume.

### Separate policy, detection, and transport failures

Use the current IDP status to confirm the running policy and detector version. A policy that did not compile or load cannot be assumed to provide the intended detection. If the policy is active, inspect the rule’s match conditions and notification settings. Then check whether the device emitted an event. Finally, follow the message to the configured logging destination and confirm receipt at the SIEM.

The sequence prevents common misdiagnoses. If no event exists locally, focus on traffic path, policy selection, match conditions, and logging configuration. If a local event exists but is absent centrally, inspect system log forwarding and collector filters. If the event exists centrally but lacks a field, check the event schema and corroborating sources rather than changing the IDP policy. Preserve timestamps and device identity when comparing records because clock differences and normalization can mislead correlation.

## How it works in practice

For a ticket about missing outbound detections, begin with a bounded time window and the source and destination addresses supplied by the incident team. Do not paste sensitive customer data into public tools. On the SRX, inspect the relevant IDP status and local security messages using the documented operational commands available to the role. The exact filters depend on the Junos release and logging setup, so use the configured local procedure rather than assuming a universal syslog filename.

The policy guide describes configuring trace options to a file and using system logging to track policy compilation and loading. This is most useful when the event trail suggests the active policy may not be the expected one. Use it as a targeted diagnostic, not as a substitute for event logging. Confirm local authorization for shell access, capture only the necessary interval, protect the output, and remove temporary trace settings after review.

An investigation worksheet might record these checkpoints:

```text
Ticket window: 14:05 to 14:20 UTC
Device: edge-srx-2
Policy status: active policy name and reported state
Detector: running detector version
Traffic path: ingress and egress zones confirmed
Local IDP event: found or not found, with event time
Central event: found or not found, with collector time
Suppression: enabled or configured value, per device evidence
```

If the local event exists, compare its timestamp and event identifier with the SIEM ingestion record. A mismatch can indicate timezone conversion, parsing, or forwarding delay. If no local event exists, verify that the observed flow traversed the expected device and that the policy rule includes the appropriate protocol, application, direction, and signature match. Review rule ordering and exclusions in the candidate and active configuration. Change one cause at a time, then repeat a benign authorized validation flow.

| Observation | Likely investigation area | Next evidence to collect |
|---|---|---|
| No local IDP event | Traffic path, active policy, match or logging setting | Status, policy rule, route and session context |
| Local event, no SIEM event | Forwarding, filters, parser or collector | Device message, forwarding counters, collector receipt |
| SIEM event lacks volume fields | Event schema and data source coverage | Flow records or session telemetry |
| Fewer records than repeated matches | Log suppression and aggregation | Suppression settings and event grouping |
| Unexpected policy or detector state | Compilation and load process | IDP status and targeted system or IDP logs |

Close the ticket with what the evidence establishes and what remains unknown. For example, “the device generated a local event, but the SIEM did not ingest it” is more useful than “IDP failed.” The former directs the next owner toward transport and collector checks. Keep policy changes tied to a separate change record unless remediation is urgent and authorized under incident procedures.

:::warning Common pitfalls
- **Equating no SIEM alert with no detection.** Check local device event evidence before changing rules.
- **Expecting one record per packet.** Understand suppression and event aggregation behavior.
- **Assuming all fields are populated.** Correlate with flow or session telemetry for volume details.
- **Changing policy before confirming traffic path.** Verify that the observed flow crossed the inspected device.
- **Leaving temporary tracing active.** Record the diagnostic window and remove temporary settings.
- **Disabling suppression globally.** Bound any logging change by scope, duration, capacity, and rollback.
:::

:::predict An application team reports a missing IDP event for one HTTPS session. The policy is active, but the session log shows an incomplete handshake and the signature package is behind the peer site. What evidence should be correlated before concluding inspection failed?
Correlate session tuple and timestamp with active policy, application classification, package version, and IDP logs. Incomplete handshake data can limit classification, while stale content can explain different detection coverage. Keep policy active and use a controlled supported test to distinguish visibility from policy loading.
:::

:::exam-lens Exam focus
- Explain when IDP generates an event log and how logging configuration affects visibility.
- Distinguish device detection from system log forwarding and SIEM ingestion.
- Identify log suppression as a control for repeated event volume.
- Use policy status and targeted logs to investigate compilation or load concerns.
- Recognize that event fields may require corroboration from other telemetry.
:::

## Summary

- IDP event creation depends on traffic, policy match, action, and logging behavior.
- System messages and IDP attack events provide related but distinct evidence.
- Suppression can consolidate repeated events and is enabled by default according to Juniper documentation.
- Check local events before diagnosing SIEM transport, and check forwarding before changing rules.
- Use status and targeted logs to resolve policy state questions.
- Preserve event context, bound diagnostics, and document uncertain conclusions.
