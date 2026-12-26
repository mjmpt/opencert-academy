---
id: jsec-l-033
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-identity-3
lang: en
title: Follow identity data from directory to policy lookup
summary: Trace how identity sources, JIMS, IP mappings, and SRX user identification tables contribute to a user-aware
  policy decision.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/jims/JIMS/topics/topic-map/how-jims-works.html
  title: JIMS Architecture, Workflow and Functionalities (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - maps IP addresses to users and devices
  - authentication tables
- url: https://www.juniper.net/documentation/us/en/software/junos/security-policies/topics/topic-map/security-user-role-firewall-policy.html
  title: User Role Firewall Security Policies (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - user identification table
  - unauthenticated-user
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
A regional hospital lets clinicians reach a records application from wired and wireless networks. A clinician moves from a desk subnet to a roaming workstation, and the firewall must continue to apply the clinician role rather than a subnet-wide exception. The security team needs to understand which system learns the identity, how the firewall associates it with traffic, and what happens when that association is missing.
:::

## What you need to know

### Identity is a chain of evidence

An identity-aware policy needs more than a username in a directory. The firewall evaluates a packet with a source address, zones, destination, and application. To use a username or role as a match condition, it must also have identity data associated with the source address. The mapping connects a user or device to a current address and may include group membership. The group is usable as a role in SRX policy matching.

Juniper Identity Management Service (JIMS) acts as an identity collection and distribution service in supported deployments. It obtains user-to-group information from Microsoft Active Directory and address-to-user information from domain controller or Exchange event data. It correlates these records, keeps the mapping in its cache, and makes reports available to SRX enforcement points. The SRX then uses the received data to populate authentication table entries. These are separate steps: a directory group alone does not tell a firewall which live packet belongs to that user.

The relationship is time-sensitive. A user can log in on a new device, receive another address, or leave a group. The identity source and collection path must update the mapping, and the enforcement point must receive that update. A policy can be syntactically valid while the identity path is stale or unavailable. Treat the mapping as operational data with a source, transport, freshness, and consumer.

### What the SRX consults

The user identification table (UIT) holds IP address, username, and role information for authenticated users. Depending on the design, user information can come from a local authentication table, Unified Access Control (UAC), or firewall authentication. A local table is statically populated. UAC can push dynamic entries. Firewall authentication can create a dynamic entry after a user authenticates. JIMS is another way to deliver correlated directory and address data in deployments configured for it.

When a policy in a zone pair uses `source-identity`, the SRX checks enabled identity tables for the packet's source address. A match supplies the associated name and roles for policy evaluation. If no entry matches, policy lookup uses the `unauthenticated-user` identity. That state is not the same as a known user with an empty role list. It is the firewall's indication that it could not associate the source address with an authenticated identity.

Identity acquisition and policy lookup are related but distinct. A firewall may successfully retrieve an entry and still deny traffic because no policy permits the user's role, application, or destination. Conversely, an identity policy can be present while a missing mapping sends the packet into a rule for unauthenticated users. Debug the identity table before changing the access rule when the policy result is unexpected.

### Data flow at a glance

| Stage | Data or action | Operational question |
|---|---|---|
| Directory and event sources | User, group, and address evidence | Is the account in the expected group, and is its current address visible? |
| JIMS correlation | IP address associated with user and groups | Did JIMS collect and correlate recent source records? |
| SRX identity table | Address, username, and role available to enforcement | Did the firewall receive an entry for the packet source? |
| Policy lookup | Identity is considered with zone, address, and application matches | Does an earlier policy match this identity and traffic? |
| Session result | The matched action permits or denies the session | Does the result agree with the intended access boundary? |

The important boundary is the address association. A role is not attached to every packet by inspecting its payload. The firewall uses an identity entry associated with the source IP, then applies the configured match criteria. Address changes and overlapping address use can therefore affect attribution. Validate the identity source and the actual packet source on the same enforcement point.

## How it works in practice

The hospital's identity team reports that account `clinician17` belongs to the `clinical-staff` group. The workstation receives `10.24.18.42` on the wireless network. The security operator traces the request in this order:

1. Confirm the directory record and group membership at the authoritative identity source. Do not infer the role from the user's job title or a stale ticket.
2. Confirm that the event or identity source contains a current association between `10.24.18.42` and `clinician17`. If the address changed during roaming, locate the new address record.
3. Confirm that JIMS has collected and correlated the relevant user, group, and address data. If it has not, investigate its source connectivity, collection configuration, and update status before touching SRX policy order.
4. On the SRX, inspect the identity information and provisioned role names. A useful operational starting point for the available identity entries is:

```text
show security user-identification source-identity-provision all
```

This command reports provisioned users and roles, not a substitute for checking whether the live source address has a usable authentication-table entry. Use the operational commands appropriate to the configured identity source to inspect its table and connection state.

5. Compare the observed source address and role with the policy that should match. Check the `from-zone`, `to-zone`, source and destination addresses, application, and `source-identity` together. A correctly learned `clinical-staff` role cannot override an earlier matching deny rule.
6. Confirm the resulting session and logs. If a packet has no matching UIT address, inspect the `unauthenticated-user` path. If it has the expected user but a different result, inspect policy sequence and the other match fields.

For example, the intended policy conceptually matches traffic from an employee zone to the records zone when the source identity is `clinical-staff` and the application is the approved records service. A separate earlier rule can handle unauthenticated traffic, such as redirecting eligible web requests to an authentication service. The identity lookup determines which identity label enters policy processing; the ordered policy list determines the action.

Suppose the SRX shows no identity for `10.24.18.42`, while JIMS shows the user at `10.24.18.24`. The likely problem is a stale or mismatched address record, not a missing `clinical-staff` policy. Check the DHCP or event data and the user's active endpoint. If JIMS has the current address but the SRX does not, examine the enforcement point connection and table update. This evidence-led sequence avoids weakening a rule to work around an identity transport problem.

:::predict A clinician is correctly shown in the directory group and JIMS reports the clinician's current address, yet the SRX evaluates the session as unauthenticated. Which layer is the strongest next check?
Inspect the SRX user identification table for the exact source address and received role, then confirm the JIMS delivery path to that enforcement point. Group membership and a JIMS-side address mapping are upstream evidence; neither proves the firewall installed the entry. If the table contains the expected mapping, move on to policy lookup, zone pair, and other match conditions. If it does not, investigate synchronization or the receiving firewall rather than changing the role policy. The unauthenticated identity indicates a lookup miss for the packet source, not a known user who simply lacks an allowed role.
:::

:::warning Common pitfalls
- **Treating a directory group as a complete firewall identity.** The SRX needs an address-to-user association for the packet it evaluates. Verify both group membership and the current source address.
- **Assuming the role is carried in the packet.** The policy uses identity information learned through configured tables. Check the table and source data instead of packet payload.
- **Calling every lookup miss an authorization failure.** A miss is represented as `unauthenticated-user`; a known user's role can also be denied by policy. Separate identity acquisition from the final action.
- **Ignoring roaming and address changes.** A previous mapping may not describe the current endpoint. Compare the observed flow source with the current identity record.
- **Changing policy order before checking identity data.** A broader allow rule can hide a broken mapping and create unintended access. Establish which identity reached lookup first.
:::

:::exam-lens Exam focus
- Explain why identity-aware policy requires user or group information associated with a source address.
- Trace directory and event information through JIMS to an SRX enforcement point.
- Distinguish a missing identity entry from a known identity that fails policy matching.
- Explain the role of SRX user identification tables in identity-based policy evaluation.
:::

## Summary

- JIMS correlates identity, group, and address information and supplies data for SRX enforcement.
- The SRX uses identity table entries to associate a packet's source address with a user and roles.
- A source address without an entry is evaluated as `unauthenticated-user` where identity matching applies.
- Identity lookup supplies match data. Ordered security policies still determine the traffic action.
- Troubleshooting should follow the evidence from identity source to JIMS, SRX table, and policy result.
