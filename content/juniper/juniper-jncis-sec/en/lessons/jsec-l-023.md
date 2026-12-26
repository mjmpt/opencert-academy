---
id: jsec-l-023
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-7
lang: en
title: Detect DNS threats and classify IoT devices
summary: Use DNS threat inspection and IoT behavior classification to identify risky endpoints and choose
  proportionate remediation.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/concept/atp-cloud-dns-sinkhole-overview.html
  title: DNS Sinkhole Overview
  checked: '2026-12-13'
  expect:
  - block DNS requests for the disallowed domains
  - redirect malicious requests
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/task/atp-cloud-enable-dns-secintel-detection.html
  title: Enable DNS SecIntel Detection
  checked: '2026-12-13'
  expect:
  - Configure DNS profile
  - Domain Name System Security Extensions
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/atp-cloud-admin-guide/topics/concept/atp-cloud-about.html
  title: About Juniper ATP Cloud
  checked: '2026-12-13'
  expect:
  - identify and categorize the IoT devices
  - DNS tunneling techniques
- url: https://www.juniper.net/documentation/us/en/software/junos/security-policies/topics/topic-map/security-iot-overview.html
  title: Junos OS Security IoT User Guide, Viewing Discovered Devices
  checked: '2026-12-13'
  expect:
  - IoT security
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
A regional hospital sees repeated DNS requests from a biomedical device subnet to newly registered domains. The security team needs to distinguish suspicious DNS behavior from normal device discovery, then limit exposure without interrupting every device in the building. The firewall team uses ATP Cloud findings and existing security policy controls to investigate and contain the affected endpoints.
:::

## What you need to know

### DNS security observes names used by applications

DNS converts a name such as `updates.example` into an address that a client can use. Attackers also use DNS for command and control, phishing, and data movement. Domain generation algorithms produce many changing names, while DNS tunneling hides data inside query and response patterns. ATP Cloud DNS security combines known intelligence with detection capabilities for suspicious domains and DNS behavior.

The SRX sits on the path used by the protected clients. Depending on the configured profile and action, it can allow, log, block, or sinkhole a request. A sinkhole gives a client a controlled destination instead of the malicious destination. This can prevent a connection while producing evidence that the client attempted to resolve the name. Sinkholing is a response to a DNS decision. It does not repair the endpoint or prove which process generated the request.

Juniper documents DNS security as a combination of SecIntel and DNS detection configuration. SecIntel provides feed based decisions. DGA and tunnel detection add analysis of DNS patterns. Treat these as related controls with distinct inputs. A known bad domain may match a feed directly. A newly generated domain may require behavioral detection. A DNS tunnel finding depends on the configured inspection path and supported traffic.

### IoT security adds identity and behavior context

IoT devices often have limited management agents and long replacement cycles. A camera, badge reader, or infusion pump may expose its type through network behavior rather than a reliable host inventory record. ATP Cloud IoT security uses streamed metadata and profiling to identify and categorize devices. Administrators can use the findings to improve inventory and shape policy around device class.

Classification is not a compromise verdict. A category describes what a device appears to be. A threat observation says that traffic matched a detection. Keep those conclusions separate in the incident record. A newly identified printer might be unmanaged but expected. A camera contacting a command server needs containment.

IoT visibility depends on the data path and service prerequisites. The SRX must be enrolled and able to communicate with ATP Cloud. Security metadata streaming and applicable features must be configured and licensed. Validate platform, Junos release, and license requirements before changing production. Do not assume a portal view means every VLAN or device is visible.

### Choose the response from evidence and impact

For a suspicious DNS request, identify the source address, time, requested name, verdict, and action. Correlate it with DHCP leases, switch port records, and inventory. Shared addresses can move between devices, so timestamps matter. For IoT traffic, compare the category and destinations with the device's expected role and maintenance schedule.

If the finding is credible, choose a narrow action. A security policy can restrict the device or zone. A DNS profile can block or sinkhole malicious destinations. Device classification can inform an allowlist, but broad allow rules can hide risk. Keep a way to restore service for safety equipment. Coordinate with its owner before isolation.

| Signal | What it tells you | Useful next check |
|---|---|---|
| SecIntel domain match | A requested name matched available intelligence | Confirm the source host and configured action |
| DGA detection | A name or pattern resembles algorithmically generated domains | Review repeated queries and related endpoint activity |
| DNS tunnel detection | DNS traffic may carry hidden or unusual data | Check the device role and query volume |
| IoT category | The device appears to fit a device class | Compare with inventory, port, and owner records |
| Sinkhole event | A request was redirected to a controlled destination | Identify the client and determine whether it needs remediation |

## How it works in practice

The hospital change ticket names one device, `10.42.18.27`, but its IP lease is not enough to isolate it safely. The analyst records the timestamp, DNS name, SRX zone, policy, and ATP verdict. The switch team confirms that the address belonged to a medication refrigerator monitor on the east wing port. Its owner confirms that it should contact the vendor update service, but not the observed generated domains.

The administrator reviews the DNS profile and confirms the intended treatment for the matching threat feed. Juniper's documented CLI example shows profile and rule hierarchy such as the following. The exact feed and threat levels must match the organization's configuration.

```text
show configuration services security-intelligence profile
show services security-intelligence dns-statistics
show log messages | match dns
```

The first command verifies profile configuration. The second reviews DNS counters supported by the deployed release. The log query helps only if event logging is configured and messages are retained. The administrator compares local configuration with the documented DNS SecIntel procedure and stages changes through review.

If sinkholing is the selected action, the sinkhole target must be configured as required by the feature. Juniper documents that sinkhole configuration is mandatory when that action is selected. An example FQDN in the documentation is illustrative and should not be copied as an operational destination. Verify the actual address and DNS behavior for the site. After commit and deployment, generate a controlled test from an authorized test client, then check the DNS security counters and logs. A test proves the path for that client, not all network segments.

The team checks ATP Cloud's discovered devices, comparing category with asset owner and switch location. It confirms whether the DNS pattern is unique. The device stays on its restricted zone while the vendor investigates firmware and update endpoints. The logged rule targets the device or a narrow group. The analyst records the observation, owner confirmation, change, and rollback condition.

| Decision | Preferred treatment | Reason |
|---|---|---|
| Known malicious domain, high confidence | Block or sinkhole according to policy | Stops resolution and preserves an observable event |
| Unfamiliar domain on a critical device | Investigate and monitor, then constrain narrowly | Avoids an unreviewed outage while gathering context |
| IoT category differs from inventory | Verify physical port and owner | Classification can reveal an inventory gap without proving compromise |
| DNS tunnel alert with repeated traffic | Correlate host activity and restrict egress if validated | DNS controls alone may not remove endpoint persistence |

:::warning Common pitfalls
- Treating every unfamiliar DNS name as malicious. Check the device owner, update process, and verdict context before disruption.
- Assuming sinkholing cleans an infected endpoint. It redirects a request and still requires endpoint investigation.
- Treating an IoT category as a compromise verdict. Classification and threat detection answer different questions.
- Enabling a DNS action without a valid sinkhole destination. Verify the target and test the resulting client behavior.
- Assuming ATP Cloud sees all devices. Confirm enrollment, metadata streaming, licenses, and coverage for the relevant segment.
- Blocking a whole medical or operational subnet after one alert. Identify the specific host and establish a safe rollback path.
:::

:::predict A facilities VLAN generated 38 DNS reputation events from one building controller in 12 minutes, but DHCP records show the controller's address changed once and its device profile is based on observed behavior. What should the administrator correlate before isolating the device?
Correlate the event timestamps and queried names with DHCP lease history, the current device identity, and the profile confidence or classification evidence. A burst can indicate a compromised or misconfigured endpoint, but address reuse or an incorrect device association can produce a misleading attribution. Validate the current owner and business function, then apply the least disruptive documented response that fits the confirmed evidence. Preserve the query and identity records for follow-up.
:::

:::exam-lens Exam focus
- Explain how DNS SecIntel, DGA detection, and DNS tunnel detection contribute different evidence.
- Describe the purpose of sinkholing and why it does not remediate an endpoint.
- Relate IoT profiling to device identification and security policy decisions.
- Recognize the need to verify service enrollment, data visibility, and licensing.
- Select a response that uses a confirmed source, narrow scope, and operational impact review.
:::

## Summary

- DNS is both a required service and a channel attackers may misuse.
- ATP Cloud DNS controls can use threat feeds and detection for suspicious DNS behavior.
- Sinkholing redirects a request and creates an investigation lead.
- IoT classification improves device context but does not establish compromise by itself.
- Safe response correlates DNS evidence with IP assignment, port, owner, and device role.
- Test the actual path and document scope, impact, and rollback conditions.
