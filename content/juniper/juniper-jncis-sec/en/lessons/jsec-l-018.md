---
id: jsec-l-018
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-2
lang: en
title: Mapping the ATP Cloud service components
summary: Trace how an enrolled SRX, cloud analysis services, security intelligence, and local policy enforcement
  contribute to ATP Cloud protection.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/atp-cloud-admin-guide/topics/concept/atp-cloud-about.html
  title: About Juniper ATP Cloud (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - cloud-based threat detection software
  - Table 1
  - C&C cloud feeds
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/atp-cloud-config-overview.html
  title: Juniper ATP Cloud Configuration Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Only those listed in the management interface
  - Advanced anti-malware security policies reside on the SRX Series Firewall
  - the cloud does not continually send all data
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
A managed service provider has enrolled three SRX firewalls in ATP Cloud, but a newly deployed branch firewall sends no files for analysis. The operations team sees cloud intelligence feeds on the other devices and assumes the new device inherited the same protection. You need to explain the service components, identify the role of enrollment, and show where analysis and enforcement responsibilities sit.
:::

## What you need to know

### A service framework with multiple functions

Juniper Advanced Threat Prevention Cloud is a cloud-based threat detection service used with Juniper security devices. It combines cloud analysis and intelligence with enforcement at the network edge. The term ATP Cloud describes a framework, not one single scanner. The User Guide's component overview identifies Adaptive Threat Profiling, IoT Discovery, DNS Filtering, and Encrypted Traffic Insights in the cloud service. It also lists SecIntel feeds, malware analysis functions, and the SRX firewall as parts of the overall design.

These components solve different problems. Malware analysis evaluates files and supplies a verdict or threat score. SecIntel feeds provide information such as command-and-control destinations, infected hosts, custom indicators, and geographic mappings. Adaptive Threat Profiling uses observed behavior to identify suspicious patterns. IoT Discovery and DNS Filtering address device and domain risks. Encrypted Traffic Insights provides visibility into selected encrypted traffic characteristics. Their presence under the ATP Cloud umbrella does not mean every feature is enabled by every license or supported on every device.

The SRX remains a key control point. It observes traffic, submits eligible files or requests according to configuration, receives cloud results or intelligence, and applies local security policy. The cloud service does not replace the firewall's zone policy. A threat score or intelligence entry is input to a configured decision. Administrators define thresholds, actions, and logging in the relevant policies.

### The enrollment boundary

Juniper's configuration overview says that only SRX firewalls listed in the ATP Cloud management interface can send files to the cloud for inspection and receive results. This gives enrollment a concrete operational meaning. An account can show functioning cloud components while an individual firewall remains unregistered or disconnected. Verify enrollment for the specific device instead of inferring it from another site or from the existence of an organization account.

Configuration spans the cloud portal and the SRX. The portal manages service settings such as profiles, allowlists, blocklists, and administrative thresholds. On the SRX, an advanced anti-malware policy controls which conditions submit files and what action follows a verdict. Separate SecIntel policy can act on infected hosts or attempts to connect to command-and-control servers. These controls have different purposes and should be traced independently during troubleshooting.

Juniper states that cloud data such as allowlists, blocklists, and profiles is sent to the SRX every few seconds, with only new or updated information transmitted. Administrators do not need to manually push those updates. This automatic distribution is distinct from device enrollment. A firewall must still be listed and configured for communication before it can use the service as intended.

### Analysis and feeds are distinct inputs

File analysis evaluates the content submitted for inspection. The service overview lists static analysis, dynamic analysis, antivirus, and cache as malware analysis components. A cached result can reduce repeated work for a previously seen file, while static or dynamic analysis contributes evidence for a new or less familiar sample. The operational result is a verdict or score that a local policy can use. Do not describe a feed lookup as equivalent to full file analysis.

SecIntel feeds answer a different question: what network indicators or hosts are known to be suspicious? C&C feeds contain servers associated with botnet command and control or malware downloads. Infected-host information highlights local devices that may be compromised. Custom feeds allow administrators to provide their own indicators. GeoIP feeds map addresses to regions, enabling a policy to consider geography. The feed may help detect or block a connection without analyzing a downloaded file.

Adaptive Threat Profiling focuses on behavior and patterns. A device may display activity that differs from its normal profile even if no known malicious file hash exists. This is why a feed-only view is incomplete. Likewise, a behavioral alert does not itself tell an administrator which policy action occurred. Check the relevant profile, license, event, and firewall policy.

### Control plane and enforcement plane

The portal is the administrative interface for ATP Cloud configuration and monitoring. The SRX is the enforcement point for security policy. The service architecture depends on communication between them, but administration and packet handling occur in different places. When a cloud verdict crosses a configured threshold, the SRX policy can block or permit a transfer and optionally log or notify. A SecIntel policy can separately block traffic to an indicator or take action on a host.

### Comparison

| Component | Primary input | Operational role |
|---|---|---|
| Malware analysis | Submitted file content or hash | Returns analysis evidence and a verdict or score |
| SecIntel feeds | Threat indicators and host intelligence | Helps policies recognize suspicious hosts or destinations |
| Adaptive Threat Profiling | Observed behavior and patterns | Identifies activity that warrants investigation or response |
| ATP Cloud portal | Administrator configuration | Manages service settings and displays analysis information |
| SRX firewall | Network traffic and configured policy | Submits eligible traffic and enforces local actions |

## How it works in practice

For the branch firewall ticket, first confirm the device appears in the ATP Cloud management interface. If it is absent, the configuration overview indicates it cannot send files or receive results as an enrolled device. Complete enrollment using the supported portal and SRX procedure for that deployment. Then confirm cloud communication and verify that the relevant profile and advanced anti-malware policy are present.

Next trace a controlled test download. The SRX policy determines which traffic is eligible for submission. The profile determines the file types sent for inspection. ATP Cloud performs analysis and returns a result. The SRX policy compares that result with its configured threshold and action. The service overview's policy example demonstrates a threshold and an action such as blocking and logging when the returned score meets the threshold. In an operational change, validate the exact syntax for the device's Junos release before entering commands.

The conceptual sequence is:

```text
Client requests a download
        |
SRX policy selects eligible traffic and file profile
        |
Enrolled SRX submits the file or lookup to ATP Cloud
        |
Cloud analysis and intelligence return evidence
        |
SRX policy applies the configured action and logging
```

If the download is allowed, do not immediately conclude the cloud component failed. Check whether the file matched a selected category, exceeded a configured size, or arrived after a daily submission limit paused inspection. Then inspect the policy's threshold and default action. A low score may legitimately result in a permitted transfer, while a high score may trigger a block according to configuration. This diagnosis separates coverage from enforcement.

:::warning Common pitfalls
- **Treating ATP Cloud as one scanner.** It includes analysis, feeds, profiling, and other features. Identify which component generated the evidence.
- **Assuming organization registration enrolls every firewall.** Verify that the specific SRX is listed in the management interface.
- **Expecting an alert to block traffic automatically.** Enforcement depends on the SRX policy, threshold, and action.
- **Confusing SecIntel with malware analysis.** Feeds describe indicators or hosts; file analysis examines submitted content.
- **Manually pushing every profile update.** Juniper documents automatic distribution of new or changed data to the SRX.
- **Using one successful device as proof for a branch.** Enrollment and policy state are device-specific operational checks.
:::

:::exam-lens Exam focus
- Identify the major ATP Cloud components and distinguish their roles.
- Explain the relationship between cloud analysis and SRX enforcement.
- Recognize that enrollment is required for a firewall to send files and receive results.
- Distinguish file verdicts from SecIntel feed matches and behavioral profiling.
- Troubleshoot whether a failure is in enrollment, coverage, analysis, data synchronization, or local policy.
:::

:::predict A service review finds that the SRX keeps advanced anti-malware policy locally, while the cloud does not continually send all data. An application owner interprets that as proof that the cloud service is disconnected. What should the administrator establish before accepting that conclusion?
Establish which device is enrolled, what information the management interface lists for that device, and whether the expected cloud analysis and feed functions are available. Local policy residence and selective cloud communication are documented parts of the service model, so they do not by themselves prove disconnection. Use enrollment status and service-specific evidence to distinguish expected architecture from a delivery fault.
:::

## Summary

- ATP Cloud combines file analysis, intelligence feeds, profiling, and other security functions.
- The enrolled SRX submits eligible traffic and applies configured local actions.
- Portal settings and firewall policies have complementary responsibilities.
- Enrollment, file coverage, cloud results, and enforcement are separate troubleshooting checkpoints.
- Cloud profiles and intelligence updates are sent to the SRX automatically as changes occur.
