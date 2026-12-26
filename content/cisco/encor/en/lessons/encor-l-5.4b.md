---
id: encor-l-5.4b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.4]
lang: en
title: "TrustSec, MACsec and next generation firewall roles in security design"
summary: "TrustSec SGTs label endpoints and devices by security group. Matrix policy permits or denies communication between groups. MACsec authenticates and encrypts participating Ethernet links. NGFW inspection still governs application flows between zones. Coverage limits appear wherever devices do not participate."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.1AE/7154
    title: "IEEE 802.1AE-2018, Media Access Control Security (IEEE)"
    checked: 2026-12-10
    expect: ["MACsec"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "RFC 8446, The Transport Layer Security Protocol Version 1.3 (IETF)"
    checked: 2026-12-10
    expect: ["Transport Layer Security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A financial campus needs investment banking workstations isolated from general office access even when both groups plug in to ports in the same wiring closets. Address based rules keep multiplying as laptops move rooms. The architect proposes identity based segmentation with TrustSec scalable group tags, MACsec protection on sensitive links and NGFW inspection at zone borders. The review must explain what travels with each packet, what encrypts each link and what inspects flows between zones.
:::

## What you need to know

### TrustSec carries security group identity through the campus

Cisco TrustSec uses Scalable Group Tags, SGTs, to label users, devices and workloads by security group. Policy can then permit or deny communication between groups, such as allowing the trading workstation group to reach market data services while denying the guest group the same path. The tag travels with traffic inside participating infrastructure through techniques such as inline tag propagation on switch to switch links or security group tag exchange mechanisms. A policy server maintains group definitions and distributes policy through a policy matrix concept. The exam contrast with the previous lessons is labeling versus addressing. ACLs match addresses. Firewalls inspect crossing flows. TrustSec lets intermediate devices enforce group policy without rewriting rules for every subnet a mobile user visits. Students must not confuse SGTs with VLAN identifiers or VXLAN network identifiers. The SGT is a policy label. The VLAN is a broadcast domain. The VNI is an overlay segment. Naming the field that carries which meaning resolves the frequent multi option trap

### MACsec encrypts and authenticates Ethernet links

Media Access Control security, MACsec, protects frames on Ethernet links through IEEE 802.1AE mechanisms. Participating ports negotiate keys, usually with 802.1X based admission in campus deployments, and then encrypt payloads while preserving necessary header information for forwarding. Integrity protection lets the receiver verify origin authenticity and frame integrity. The exam expectation is descriptive: MACsec secures the link layer between connected devices, commonly switch to switch or switch to endpoint, and depends on key agreement and capable hardware. It does not inspect application content, authorize users by itself or replace firewall policy between zones. A stem that mentions encrypted wiring closet uplinks or protected access ports points toward MACsec. A stem that mentions group policy traveling across devices points toward TrustSec. A stem that mentions application inspection between zones points toward an NGFW. Those three signals can coexist in one design, and the blueprint lists them together because modern campus security combines link encryption, identity labels and zone inspection rather than choosing one fashionable mechanism

### NGFW inspection remains the zone border control

TrustSec labels can enforce policy inside the campus fabric, MACsec can protect frames on participating links, and an NGFW still inspects traffic between security zones where application, user and threat context matter. The NGFW can receive identity context from admission systems and apply intrusion prevention or application control to flows leaving a zone. That division of labor prevents a common design error: assuming link encryption equals traffic authorization. An encrypted frame between two switches still needs a policy decision about whether the labeled endpoints may communicate. Conversely, a group tag without link protection exposes campus traffic to passive observation on unprotected segments. Exam answers should name each mechanism job in one sentence. MACsec protects the wire. TrustSec labels the group and distributes matrix policy. The NGFW inspects application flows at zone boundaries and enforces threat controls. Endpoint tooling from the previous lesson detects host behavior after delivery. A design that states those four jobs can be audited control by control during an incident review

### Deployment limits belong in the design answer

Identity based designs fail in predictable places when prerequisites are ignored. Switches that do not participate in tag propagation become blind spots where labels are lost and address based fallback rules must be stated. MACsec requires capable interfaces and successful key negotiation on both ends, so a mixed estate needs a migration list rather than a global claim. Policy servers and admission systems must agree on group assignments for users, devices and workloads, otherwise the same laptop receives different groups on wired and wireless paths. NGFW identity integration needs reliable directory or admission feeds. The exam may compress those limits into one condition such as a non participating access switch or a port without MACsec support. The correct descriptive answer names the resulting gap and the fallback policy boundary. Professional security design does not pretend a labeled architecture covers devices that never learned the labels. Explicit coverage scope is part of the security claim

## How it works in practice

The campus pilot labels trading and guest groups, enables MACsec on the distribution uplink and sends zone exits through the NGFW. The IOS XE style fragments show admission, tag context and link protection state.

```text
ACCESS1# show cts role-based policy
Current Policy: ENABLED
  interface GigabitEthernet1/0/12
    Three-Tap: 0  SGT: 0010  Trusted SGT
ACCESS1# show macsec mka interface GigabitEthernet1/1/1
Interface Gi1/1/1
  MACsec KeyServer: active
  Policy: should-secure
  Cipher Suite: GCM-AES-256
DIST1# show cts role-based matrix
Source SGT   Dest SGT   Permit
0010        0020       Yes
0020        0020       Yes
```

The output separates labeling, protection and policy in three lines. The access port trusts a security group tag for the admitted endpoint, which lets downstream devices apply group policy as the client moves within participating infrastructure. The MACsec line proves that the uplink negotiates keys and uses an authenticated encryption cipher suite under a should secure policy. The matrix excerpt then shows one permitted group pair, which is the authorization result after identity and link layers have done their separate jobs. A guest group attempt toward the same destination would be evaluated by that matrix rather than by a new subnet rule written on every closet switch.

The rollout record lists non participating legacy switches as an explicit coverage gap with interim ACL boundaries. That honesty prevents the board from approving a claim full campus labeling before hardware refresh completes. NGFW zone policy remains in place for exits toward data center and internet zones, where application inspection complements campus group enforcement. The combined design survives an audit because each mechanism claim matches observed state on the pilot devices and named limits elsewhere.

### Comparison

| Mechanism | Carries or enforces | Does not do |
| --- | --- | --- |
| TrustSec SGT | Group identity label and matrix policy | Encrypt Ethernet frames by itself |
| MACsec | Authenticated encryption on a participating link | Decide application authorization between zones |
| NGFW | Application and threat inspection at zone borders | Label every endpoint inside the campus fabric |
| Endpoint control | Host posture and local behavior detection | Enforce group policy on transit switch links |

:::warning Common pitfalls
- Calling an SGT a VLAN number because both are numeric labels near access ports.
- Installing MACsec capable hardware on one end and expecting link encryption without negotiation.
- Assuming encrypted links authorize traffic that group policy should deny.
- Claiming campus wide TrustSec coverage while legacy switches strip tags silently.
- Replacing zone NGFW inspection with link encryption and losing application awareness.
:::

:::exam-lens Exam focus
- Separate SGT labeling, MACsec link protection and NGFW zone inspection jobs.
- Read matrix style output as group to group permit or deny decisions.
- Activate verification for tag trust, MACsec key state and cipher policy.
- State coverage gaps for non participating devices instead of claiming estate wide labels.
:::

:::predict Two access switches carry SGT 0010 and 0020, the matrix permits 0010 to 0020, and MACsec is active only on the distribution uplink. A legacy switch between two closets does not propagate tags. What does the evidence establish, and where does coverage remain incomplete?
The matrix permits the labeled 0010 to 0020 traffic, and MACsec protects the participating uplink. The legacy switch is a tag propagation gap, so do not claim campus wide SGT enforcement; retain an explicit boundary policy there.
:::

```oca-lab
{
  "id": "encor-l-5.4b-branch",
  "type": "branch",
  "title": "Validate campus security coverage",
  "prompt": "Choose the response supported by the operational evidence, then reassess after the follow-up fact.",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "The distribution uplink shows active MACsec. A legacy closet switch is documented as not propagating SGTs. What should the change review conclude?",
      "choices": [
        {
          "label": "Claim SGT enforcement across all closets because the uplink is encrypted.",
          "verdict": "avoid",
          "outcome": "Coverage overclaimed",
          "explain": "MACsec protects a participating link. It does not carry or enforce SGT policy through a nonparticipating switch."
        },
        {
          "label": "Record the uplink MACsec state and retain an explicit policy boundary for the legacy switch.",
          "verdict": "best",
          "outcome": "Coverage matched to evidence",
          "explain": "This separates link protection from group policy and documents the known tag propagation gap.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "A refreshed pilot switch now propagates tags, and its matrix permits group 0010 to reach group 0020. What evidence is still needed before broad rollout?",
      "choices": [
        {
          "label": "Verify tag propagation and matrix behavior on the scoped participating path, then expand by the approved device role.",
          "verdict": "best",
          "outcome": "Scoped validation",
          "explain": "Path and role checks establish where the policy applies before a broader deployment."
        },
        {
          "label": "Treat the single pilot as proof that all legacy paths now propagate tags.",
          "verdict": "avoid",
          "outcome": "Pilot scope exceeded",
          "explain": "One device does not establish estate wide participation. Verify the intended path and device coverage."
        }
      ]
    }
  }
}
```

## Summary

- TrustSec SGTs label endpoints and devices by security group.
- Matrix policy permits or denies communication between groups.
- MACsec authenticates and encrypts participating Ethernet links.
- NGFW inspection still governs application flows between zones.
- Coverage limits appear wherever devices do not participate.
