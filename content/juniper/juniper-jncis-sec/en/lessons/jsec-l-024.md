---
id: jsec-l-024
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-atp-8
lang: en
title: Build and enforce adaptive threat profiles
summary: Collect selected identities or addresses in ATP Cloud feeds, control their lifetime, and use the feeds
  in SRX policy.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/concept/adaptive-threat-profiling-overview-and-deployment.html
  title: Adaptive Threat Profiling Overview and Configuration
  checked: '2026-12-13'
  expect:
  - feed-aggregator
  - Time to Live
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-admin-guide/topics/task/atp-cloud-adaptive-threat-profiling-configure.html
  title: Configure and Deploy Adaptive Threat Profiling
  checked: '2026-12-13'
  expect:
  - detection solution
  - show services security-intelligence sec-profiling-feed status
- url: https://www.juniper.net/documentation/us/en/software/atp-cloud/atp-cloud-user-guide/topics/task/atp-cloud-security-profile-add.html
  title: Create an Adaptive Threat Profiling Feed
  checked: '2026-12-13'
  expect:
  - Time to Live
  - You can create a maximum of 64 feeds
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
A managed service provider operates SRX firewalls at a headquarters and three branch sites. One branch detects an infected workstation, while the other sites still allow traffic from the same internal address after it roams through a VPN. The security team wants a centrally shared feed that can inform policy at each location, with an expiry period and a review path for false positives.
:::

## What you need to know

### A profile feed turns selected events into shared indicators

Adaptive threat profiling lets security or IDP policy matches add selected flow attributes to a named feed. Attributes can include source or destination IP address and source or destination identity. ATP Cloud aggregates entries from enrolled SRX devices and distributes deduplicated results back to the organization's firewalls at intervals.

The feature can support detection, enforcement, or both. In a detection design, a match populates a feed and analysts observe which devices contributed entries. In an enforcement design, a security policy refers to that feed as a dynamic address group and takes an action when traffic matches. A combined design collects an indicator and applies a controlled response. These are policy choices. Creating a feed alone does not automatically block traffic.

The feed has a type, such as IP or User ID, and a time to live. TTL controls how long each entry remains before removal. A short value can expire an indicator before response ends. A long one can keep stale addresses or identities in policy. The portal exposes entries and exclusions for review.

### Feed type and policy use must match

Juniper documents adaptive threat profiling feeds for use as dynamic address groups or IP filters in security policy. A feed must be referenced in policy to drive the intended traffic decision. The overview documents IP and USER_ID as feed types, while the SRX policy matching path describes dynamic address groups. Verify the supported match for the particular Junos release and policy type before designing around identity data. Do not treat every feed field as a conventional IP address.

The policy can contribute data from a security policy action or an IDP policy application service. When using an IDP policy, apply that IDP policy to a traditional or unified security policy for the behavior to take effect. A feed that is not populated may indicate a missing event, wrong source or destination selection, an unapplied IDP policy, or a feed delivery problem. A feed that is populated but does not affect traffic may be unreferenced or used in the wrong policy direction.

The feature requires a SecIntel license. Additional detection can require AppID, IDP, or Enhanced Web Filtering licensing. Confirm subscription, software support, enrollment, and SecIntel feed configuration before rollout.

### Start with a bounded collection rule

Do not add every event to a shared feed. Define the signal, inserted value, and consuming systems. Adding a source IP after a high confidence malware event is easier to explain than collecting every deny. Select a USER_ID feed only when identity is available and the consuming policy supports the match.

Plan for exceptions. A scanner, shared proxy, or jump host can generate events for many systems. Adding its address to a block feed could disrupt unrelated work. Use exclusions and scope enforcement to relevant zones, applications, and destinations. Monitor entries before applying a disruptive action.

| Design choice | Operational effect | Review question |
|---|---|---|
| IP feed | Shares address indicators for policy matching | Can the address be shared, translated, or reassigned? |
| USER_ID feed | Shares an identity value | Does the SRX have reliable identity data for this flow? |
| Detection only | Populates and observes indicators | Who reviews entries and decides response? |
| Enforcement | Uses the feed in a policy match | What traffic is affected, and how is rollback done? |
| Short TTL | Removes entries sooner | Is the incident response cycle shorter than the TTL? |
| Excluded item | Prevents a selected value from entering action path | Is the exception documented and time-bounded? |

## How it works in practice

The provider's runbook uses an IP feed called `Branch_Confirmed_Compromise`. The team creates it in ATP Cloud with a TTL aligned to containment. It enables collection for a confirmed detection in a pilot policy and reviews entries before blocking.

Before adding the enforcement rule, an operator confirms enrollment and feed service status on the SRX. The documented workflow includes checking the SecIntel URL and feed download. The following operational commands help verify delivery and visibility:

```text
show services security-intelligence url
show services security-intelligence sec-profiling-feed status
show security dynamic-address category-name SecProfiling
```

The status command reports profiling feed state. Dynamic address entries appear in the listed category when a feed is referenced as a source or destination in a security policy. Therefore, an empty dynamic-address display is not by itself proof that the cloud feed contains no data. Check the portal feed contents as well, then confirm that the policy references the feed under the intended address match.

The change is staged. First, the detection rule adds only the suspected source address after a high confidence event. The analyst validates it against endpoint records and excludes a known scanner. Next, a policy matches the dynamic group for access to sensitive management networks and logs results. After monitoring, the service owner approves the narrower prevention action.

The incident response team observes a new entry from a second branch. It validates the address and confirms that the feed reached the local SRX. Because the compromised device has already been reimaged, the entry is retained only for the planned response period. The TTL removes it automatically. If evidence shows a false positive, the operator can exclude the value, review the originating event, and correct the collection rule. Removing the indicator from a feed does not replace checking whether an existing session or another policy still permits traffic.

| Observed state | Likely area to inspect | Next action |
|---|---|---|
| No feed entries in the portal | Match condition, source policy, event, or feed type | Verify the triggering policy and selected value |
| Portal contains entries, SRX status is stale | Enrollment, SecIntel URL, connectivity, or download | Validate delivery and wait for or trigger supported refresh |
| Feed status is healthy, DAG output is empty | Policy reference and address category use | Confirm feed is a source or destination match in policy |
| Entry causes unexpected disruption | Shared address, overly broad policy, or stale data | Exclude or remove the item and narrow policy scope |

```oca-lab
{
  "id": "jsec-adaptive-feed-scope",
  "title": "Bound an adaptive indicator",
  "prompt": "Decide whether an observed address belongs in a shared threat feed and how to limit its impact.",
  "start": "validate_indicator",
  "nodes": {
    "validate_indicator": {
      "prompt": "Three alerts cite one address in a shared cloud range; two tenant names and rotating ownership appear in the evidence. What should the analyst establish first?",
      "choices": [
        {
          "label": "Add the address immediately because three alerts satisfy the proposed count threshold.",
          "verdict": "avoid",
          "outcome": "A weakly attributed shared address could affect unrelated tenants.",
          "explain": "A count does not resolve ownership. A shared address can cause unrelated traffic to inherit the indicator treatment."
        },
        {
          "label": "Validate the event sources and determine whether a more specific identity or indicator can represent the activity.",
          "verdict": "best",
          "outcome": "Attribution is checked before feed collection.",
          "explain": "Shared and rotating ownership makes address-only attribution uncertain. Validate the evidence and specificity before creating a reusable indicator.",
          "next": "feed_scope"
        }
      ]
    },
    "feed_scope": {
      "prompt": "The evidence supports a specific tenant identity, and two production policies consume the feed. What is the safer next step?",
      "choices": [
        {
          "label": "Keep the shared address indefinitely and let both policies inherit it without review.",
          "verdict": "avoid",
          "outcome": "The feed becomes broad and stale.",
          "explain": "An indefinite shared address can outlive its evidence and affect both consumers without a verified need."
        },
        {
          "label": "Set a documented bounded lifetime for the specific identity, review both consumers, and validate the scoped policy effect before enforcement.",
          "verdict": "best",
          "outcome": "Collection and enforcement remain bounded and reviewable.",
          "explain": "A specific identity reduces collateral scope. Expiry and consumer review make the indicator effect explicit before enforcement."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- Assuming feed creation blocks traffic. Add and validate a policy reference for enforcement.
- Adding low confidence events to a broad blocking feed. Pilot collection and review entries first.
- Selecting a USER_ID feed but designing only an IP address group workflow. Match the feed type to supported policy use.
- Forgetting to apply an IDP policy to a traditional or unified security policy. Confirm the full policy attachment path.
- Treating an empty DAG command output as proof that no portal data exists. The feed must be referenced in policy for entries to display there.
- Setting a TTL without aligning it to response time. Ensure the indicator remains available while containment is active.
:::

:::predict The security team proposes adding an address to a shared ATP Cloud feed after three detections, but the address belongs to a rotating cloud service and the feed currently affects two production policy groups. What must be established before the indicator is collected or enforced?
Confirm the indicator's source evidence, scope, lifetime, feed type, and every policy consumer before changing collection. Three detections are not enough if they refer to a shared or reassigned service address. Check whether a more specific identity or indicator is available, set a bounded expiry consistent with the evidence, and test the policy effect in the approved scope. Keep collection and enforcement decisions distinct so a feed update does not silently broaden production impact.
:::

:::exam-lens Exam focus
- Explain how matched security or IDP policy events populate adaptive feeds.
- Describe ATP Cloud's role in aggregating and redistributing feed entries.
- Distinguish collection, detection, and enforcement stages.
- Select feed type, TTL, and exclusions based on the indicator and response design.
- Troubleshoot feed delivery separately from policy reference and traffic behavior.
:::

## Summary

- Adaptive threat profiling turns selected policy events into shared feed entries.
- ATP Cloud aggregates and redistributes deduplicated entries among enrolled SRX devices.
- A configured feed requires a policy reference before it changes traffic handling.
- TTL and exclusions help keep indicators useful and reduce unintended impact.
- Check enrollment, feed service status, portal contents, and policy use as separate steps.
- Detection, enforcement, and combined deployment are distinct design choices.
