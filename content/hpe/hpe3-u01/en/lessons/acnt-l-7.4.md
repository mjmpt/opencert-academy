---
id: acnt-l-7.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-7.4]
lang: en
title: "Central requisites and AP communication"
summary: "Cloud managed APs initiate outbound management sessions. Address, gateway and DNS precede platform contact. Time and certificates gate secure check in. Claiming binds identity; site assignment applies policy. Local SSID success does not prove manageability."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1035.txt
    title: "RFC 1035, Domain Names (IETF)"
    checked: 2026-12-10
    expect: ["Domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "RFC 4251, Secure Shell (IETF)"
    checked: 2026-12-10
    expect: ["Secure Shell"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-10
    expect: ["Wireless LAN"]
  - url: https://developer.arubanetworks.com/new-central/docs/onboarding.md
    title: "HPE Aruba Networking Central onboarding guide (HPE)"
    checked: 2026-12-10
    expect: ["Site creation and device assignment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A branch AP is screwed to the ceiling, powered, and associating clients with a default SSID, yet it never appears in the cloud console at headquarters. The local network works perfectly, which misleads everyone. Missing from the site checklist is the management path: name resolution, outbound reachability to the management service, and device claiming. Local user traffic needs none of those, which is why the AP looks healthy while staying unmanaged.
:::

:::predict Onboarding prompt: An AP serves its default local SSID, has an address and gateway, but the console has no device record. What should be checked next?
Check DNS resolution and outbound management reachability, then verify claim and site assignment. Local SSID service does not establish cloud onboarding.
:::


## What you need to know

### Reachability from site to platform

Cloud managed APs must reach the management service over the internet, typically outbound through the site firewall and NAT, using DNS names translated to service addresses. The AP needs a reachable IP configuration, usually DHCP with gateway and DNS options, plus a path that permits the vendor documented outbound flows to the platform endpoints. Exact ports and hostnames are vendor published per platform release, so designs verify current requirements in vendor documentation during implementation rather than memorising port lists for an exam. The fundamentals model is directional: AP initiates outbound management sessions to the cloud, headquarters reaches the AP indirectly through that established management relationship, and inbound internet initiation to the AP is neither needed nor desirable. Exam stems cue missing reachability with an AP that forwards clients fine yet stays invisible centrally. The fix list starts with IP configuration, DNS resolution and outbound permission, in that dependency order.

### DNS, time and certificates

Three supporting services quietly gate cloud management. DNS resolves the platform hostnames the AP must contact at boot and after restarts, so broken DNS leaves devices orphaned while local WiFi still works. Accurate time supports certificate validity checks during secure connection establishment, so dead NTP sources produce clock skew failures that look like network faults. Certificates authenticate the platform to the AP and the AP to the platform, with device identity established at claiming or provisioning time. A factory reset AP without claiming presents as unknown hardware until the claim step binds its serial identity to the organisation and site. Exam items may hide the fault in any of the three: unresolvable platform name, skewed clock, unclaimed device. The diagnostic order mirrors dependency. Confirm address and gateway, resolve the platform name, confirm time sanity, then recheck claiming state in the console.

### Claiming and site assignment

Provisioning binds hardware identity to management intent. New APs are claimed to the organisation using serial numbers or claim codes supplied with the devices, then assigned to the correct site so site policies, maps and reports inherit properly. Skipping assignment leaves devices visible but homeless, receiving no site WLAN policy and confusing inventory counts. Replacing a failed AP repeats the pattern: claim the replacement, assign it to the site and role of its predecessor, and let policy push restore configuration. Decommissioning removes retired units from sites so stale inventory does not trigger false outages. Exam stems describe an AP replaced after failure, expecting the claim and assign sequence in the answer. They also describe a correctly claimed AP sitting in no site, expecting assignment as the missing verb. Lifecycle verbs from the platform lesson return here as provisioning facts.

### Pre go live verification

A short checklist prevents the ceiling mounted orphan scenario. Power and PoE verified at the switch port. DHCP address, gateway and DNS verified on the AP. Platform name resolution verified from the site. Outbound reachability verified through firewall rules and NAT policy. Time source verified sane. Device claimed and assigned to the site in the console. Site policy pushed and AP status shows managed. Client test on the intended SSID completes acceptance. NAT behaviour deserves one line: site private addressing is normal, with the AP outbound management session translated like other site internet traffic, returning replies along the established flow. Firewall design keeps inbound unsolicited access closed while permitting documented outbound platform flows. Exam answers compress this list into requisites language: IP reachability, DNS, time, certificates, outbound permission and claiming. Any stem describing a working local WLAN with an absent AP points at the management prerequisites before radio theories.

## How it works in practice

The orphan AP checklist is worked in dependency order. Each item passes or fails independently, which keeps the fault hunt short.

```text
Site readiness checklist for cloud managed APs
 [x] PoE power at switch port, link up
 [x] DHCP lease: address, gateway, DNS servers present
 [ ] Platform hostname resolution test from the site
 [ ] Outbound session to management service permitted
 [ ] Device clock sane via NTP source
 [ ] AP claimed to organisation and assigned to site
 [ ] Site WLAN policy pushed, AP shows managed
 [ ] Client association test on the production SSID

Diagnosis pattern:
 local SSID works + AP absent in console
 -> management prerequisites, not radio settings
Fix order: address, DNS, outbound path, time, claim
```

In the branch case DNS pointed at a dead server, so the AP never resolved the platform name despite perfect local service. Correcting DHCP DNS options and rebooting the AP brought it into the console within minutes. The checklist ordering matters because each failure masquerades as the next one. Working the list top down converts a mystery orphan into a named prerequisite. Power deserves its checklist position for completeness. Many ceiling APs depend on switch PoE within budget, so a port showing link without wireless service can indicate insufficient PoE class rather than a radio fault. Confirming power delivery belongs beside addressing checks in every new AP acceptance.

### Comparison

| Prerequisite | Why it gates management | Failure accent |
| --- | --- | --- |
| IP address and gateway | AP needs a routed path out | No lease, no check in at all |
| DNS resolution | Platform hostnames must resolve | Local WiFi fine, AP invisible centrally |
| Outbound permission | AP initiates to the cloud service | Resolution works, session never establishes |
| Accurate time | Certificate validity checks | TLS failures after outages or dead NTP |
| Claiming and site assignment | Identity bound to organisation and site | Visible or invisible hardware with no policy |

Local forwarding health proves nothing about management reachability. Check prerequisites in dependency order.

:::warning Common pitfalls
- Troubleshooting radio settings for an AP that cannot resolve the platform name.
- Opening inbound internet access instead of permitting documented outbound flows.
- Leaving replacement APs unclaimed after a hardware swap.
- Ignoring clock skew when certificate errors appear at check in.
- Skipping site assignment so policy never reaches the device.
:::

:::exam-lens Exam focus
- Order IP, gateway, DNS, outbound path and time checks.
- Explain AP initiated outbound management sessions.
- Sequence claim then site assignment for new devices.
- Separate local WLAN health from management health.
:::

### Evidence review: the absent AP
The installation record shows PoE, a DHCP lease, a default gateway and successful local client association. The AP is absent from the organisation inventory. A radio fault does not explain the missing inventory record, and a basic address failure is contradicted by the lease. Verify that the configured DNS resolver can resolve the vendor documented management hostname and that the approved outbound path is available. If those pass, inspect the claiming record for the device identity and confirm that it belongs to the correct organisation. A claimed device without a site assignment is a separate state from an unclaimed device; distinguish them in the console before correcting anything. Record the AP serial, site and observed check-in state in the change ticket. Avoid opening unsolicited inbound access as a shortcut because the documented management session is initiated outward from the site.

## Summary

- Cloud managed APs initiate outbound management sessions.
- Address, gateway and DNS precede platform contact.
- Time and certificates gate secure check in.
- Claiming binds identity; site assignment applies policy.
- Local SSID success does not prove manageability.
