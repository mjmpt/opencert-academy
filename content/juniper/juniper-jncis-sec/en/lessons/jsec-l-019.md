---
id: jsec-l-019
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-3
lang: en
title: Using ATP Cloud security feeds as operational inputs
summary: Distinguish Juniper, integrated, customer, and infected-host feeds, then account for their scope and update
  lifetimes.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/secintel-feeds-overview-and-benefits.html
  title: SecIntel Feeds Overview (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Command and Control Feed
  - The expiration of SecIntel feeds is determined by the time-to-live (TTL) value
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/concept/atp-cloud-cloud-feed-overview.html
  title: Cloud Feeds for Juniper ATP Cloud (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Customer Feeds
  - Feed Update Intervals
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
A regional bank has an SRX firewall at each branch and uses Juniper ATP Cloud for threat intelligence. An incident review finds an unfamiliar DNS domain on one workstation, while the security team also maintains an internal list of known command-and-control indicators. The firewall team must determine which feeds supply those indicators and whether a recently edited feed should already have reached the branch.
:::

## What you need to know

### A feed is intelligence, not a complete response

A security feed is a collection of indicators made available to a consumer such as an SRX Series Firewall. Depending on the category, an indicator can represent a command-and-control server, a malicious DNS domain, an infected local host, or a customer supplied IP address or domain. A feed lets policy evaluate current intelligence without requiring an operator to add each indicator as a separate static rule. The presence of an indicator does not by itself describe every response. Policy configuration and the feed category determine how the firewall treats matching traffic.

This distinction matters during incident response. If an analyst sees a domain in an intelligence list, that observation establishes why the name is considered relevant. It does not prove that every device downloads every feed, that every feed is enabled on a particular platform, or that a matching session is dropped. Verify the configured feed, its subscriber, and the enforcing policy before telling an application owner that traffic is blocked.

### Feed sources and their ownership

Juniper feeds are maintained by Juniper and are available as built-in intelligence categories. The SecIntel documentation identifies Command and Control, malicious DNS domains, and infected hosts among the Juniper threat feeds. A C&C feed identifies servers associated with botnet control or malware downloads. A malicious-domain feed supports decisions about DNS names associated with harmful activity. An infected-host feed identifies local devices that ATP Cloud assesses as potentially compromised. These categories answer different questions. One describes a remote destination, another a name, and another a local source host.

Integrated feeds add intelligence from sources such as third parties. Customer feeds let an organization distribute indicators it owns or has approved for use. The cloud-feed documentation distinguishes Juniper Feeds, Integrated Feeds, and Customer Feeds. That ownership distinction is useful in an audit: an operator can trace whether an indicator was maintained by Juniper, supplied by a subscribed external source, or published by the organization. Treat third-party data as an input that needs source and quality review. A feed being technically accepted does not make its contents accurate for every network.

### Scope, support, and freshness

Feed availability depends on the device family, service configuration, and applicable license. Juniper's SecIntel overview states that SRX Series Firewalls support all listed SecIntel feed categories, while MX Series routers support only C&C and GeoIP feeds. It also says the Infected Host Feed is enabled by default for all license tiers and supported only on SRX Series Firewalls; other SecIntel feeds require a ThreatFeeds or Premium license. Confirm the current platform and entitlement before troubleshooting an apparently absent category. Do not copy a feature matrix from one device family to another.

Feed data has a lifetime or update interval. The SecIntel overview says expiration is determined by the feed's time-to-live, which varies by feed. The administrator guide gives category-specific intervals for SRX updates. For example, its table lists Juniper C&C feeds at 1,800 seconds, integrated feeds at 86,400 seconds, customer C&C feeds at 60 seconds, and infected hosts at 60 seconds. Those values describe the documented categories in that guide. They are not a universal promise that every external source changes at the same rate or that every update request returns new content.

An unchanged feed may produce no new download. Customer indicators can follow a different schedule from Juniper-maintained categories. When a ticket reports stale data, check the category and configured source first. Then check enrollment, reachability, licensing, and the firewall's installed feed data. Manual download commands exist for troubleshooting, but Juniper documents them for that purpose. Repeatedly forcing downloads is not a substitute for confirming the configured pipeline.

### Feed records and policy use

Treat each indicator as structured threat data rather than a free-form note. The policy needs to know which category supplied it, what value is matched, and any associated threat level or expiration. Infected-host data, for example, describes local IP addresses and threat levels. DNS indicators require a DNS-aware policy path. A C&C destination indicator is relevant when a local endpoint attempts to contact the listed server. The category helps the operator select an appropriate control and avoids broad rules that accidentally apply one response to unrelated intelligence.

| Feed class | Typical owner | Operational use | Key check |
|---|---|---|---|
| Juniper feed | Juniper | Built-in C&C, DNS, or infected-host intelligence | Confirm category and device support |
| Integrated feed | External provider integrated with the service | Additional IP or URL intelligence | Confirm license and external source quality |
| Customer feed | Organization | Internal indicators and approved threat data | Confirm publishing owner and update behavior |
| Infected-host feed | ATP Cloud assessment of local hosts | Identify local systems for a response policy | Confirm the profile is enabled and policy consumes it |

## How it works in practice

A branch team submits an indicator for `updates.bad-example.invalid` after endpoint investigation. The security analyst confirms that it is an organization-approved domain indicator and publishes it through the customer feed workflow. The firewall administrator does not paste it into a broad rule. Instead, the administrator verifies that the intended DNS feed category is enabled for the enrolled SRX, that the branch has the required service configuration, and that policy references the relevant category.

The review proceeds in a controlled sequence:

1. Record the indicator, the incident reference, its source, and the approving analyst.
2. Confirm that the feed is a customer DNS feed rather than a C&C IP list or infected-host list.
3. Check that the firewall is enrolled and that the expected ATP Cloud feed endpoint is configured. Juniper says the URL is set automatically when an SRX is enrolled.
4. Check the update interval for the exact feed category. Do not assume the integrated-feed interval applies to customer data.
5. Confirm the matching policy action in a controlled change review, then validate with a test query and firewall logs.
6. Record the result and an expiry or removal plan for the indicator.

For an existing alert, the operator can use the ATP Cloud portal to review SecIntel feed status and then inspect the SRX's relevant security-intelligence statistics and policy logs. A missing indicator calls for a source and delivery investigation. An allowed session calls for policy and match-path evidence.

The bank also reviews an infected-host alert. The cloud feed identifies local hosts assessed as compromised, while a C&C feed identifies remote destinations. If the branch expects quarantine, it must have an infected-host profile configured and enabled in a firewall policy. Juniper documents that the Infected-Host feed is downloaded to the SRX only when that profile is configured and enabled. A dashboard entry alone does not demonstrate that a firewall has installed the feed or applies an action.

:::warning Common pitfalls
- **Treating all feeds as one list.** Separate destination, DNS, and local-host categories before choosing a control.
- **Assuming the firewall blocks every feed match automatically.** Verify the profile and policy action that consume the data.
- **Applying SRX assumptions to MX.** Check the device-specific supported categories and license.
- **Calling a feed stale without checking its category.** Update intervals vary, and unchanged content may not be downloaded again.
- **Trusting external indicators without ownership review.** Preserve source provenance and have a false-positive process.
- **Using manual download as normal synchronization.** Reserve the troubleshooting command for diagnosis and verify the underlying enrollment and feed path.
:::

:::exam-lens Exam focus
- Identify the difference between Juniper, integrated, and customer feed ownership.
- Match C&C, DNS, and infected-host feeds to the kind of indicator they carry.
- Recognize that platform support and license affect available categories.
- Explain why feed TTL and update interval are category-specific.
- Trace an absent or stale indicator through source, enrollment, delivery, and policy consumption.
:::

```oca-lab
{
  "id": "jncis-sec-019-feed-freshness-branch",
  "type": "branch",
  "title": "Investigate a missing customer indicator",
  "prompt": "Use feed ownership, category, and installed state to resolve the service desk report.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "A branch ticket says an approved customer DNS indicator is absent from the SRX. The Juniper C&C feed appears current. What should the operator establish first?",
      "choices": [
        {"label":"Confirm the indicator's customer DNS feed ownership and category, then check the branch SRX enrollment, configured feed path, and category-specific update interval.","verdict":"best","next":"policy","outcome":"The correct feed pipeline is investigated","explain":"A current Juniper C&C feed does not establish delivery of a customer DNS indicator. Ownership and category identify which update behavior and service path to inspect."},
        {"label":"Declare the SRX feed service healthy because the Juniper C&C feed is current and close the ticket.","verdict":"avoid","outcome":"Evidence from a different feed is used to dismiss the report","explain":"Feed categories can have different owners and update behavior. A current C&C category does not demonstrate that the customer DNS entry reached this device."}
      ]
    },
    "policy": {
      "prompt": "The customer DNS indicator is present in the intended feed and the installed category, but a matching test query is allowed. What should the firewall administrator inspect next?",
      "choices": [
        {"label":"Trace the DNS-aware policy match and action, then review the authorized test query and relevant policy logs.","verdict":"best","outcome":"Feed delivery is separated from enforcement behavior","explain":"The indicator is installed, so the remaining question is whether the intended policy consumes that category and applies the expected action to this query."},
        {"label":"Force repeated downloads of every feed until the query is blocked.","verdict":"avoid","outcome":"A policy-path issue is obscured by unrelated synchronization activity","explain":"The indicator is already installed. Re-downloading feeds cannot correct a missing or misordered policy match, and it does not identify why this DNS query was permitted."}
      ]
    }
  }
}
```

:::predict A customer DNS indicator is visible in the installed category, but the authorized test query is allowed. Is feed freshness still the leading explanation?
No. Installed indicator evidence moves the investigation to policy consumption. Confirm that a DNS-aware policy references the intended category, matches the test query and applies the expected action. Keep the query, policy logs, and timestamps together so an unrelated session or feed update is not mistaken for proof of enforcement.
:::

## Summary

- ATP Cloud feeds distribute threat intelligence to enforcement devices.
- Feed categories represent different objects, including destinations, domains, and local hosts.
- Juniper, integrated, and customer feeds have different ownership and operational review needs.
- Device support and licensing determine which categories are available.
- Feed lifetime and update interval vary, so troubleshooting starts with the exact category.
- A feed match is useful only when the intended policy consumes it.
