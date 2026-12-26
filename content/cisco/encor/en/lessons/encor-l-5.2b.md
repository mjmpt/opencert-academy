---
id: encor-l-5.2b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.2]
lang: en
title: "Control plane policing: protecting device management and routing processes"
summary: "Control plane traffic is addressed to the device processor for management and routing. CoPP classifies that traffic and polices each class by engineered rates. Policy attachment under control-plane distinguishes CoPP from interface QoS. Routing and management classes need allocations that survive legitimate bursts. Drop counters per class prove protection without starving adjacency protocols."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2474.txt
    title: "RFC 2474, Definition of the Differentiated Services Field (IETF)"
    checked: 2026-12-10
    expect: ["Differentiated Services Field"]
  - url: https://www.rfc-editor.org/rfc/rfc8519.txt
    title: "RFC 8519, YANG Data Model for Access Control Lists (IETF)"
    checked: 2026-12-10
    expect: ["Access Control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
During a network incident a core router stops answering SSH and SNMP for several minutes while user traffic continues to forward. Interface counters show a flood of packets addressed to the router itself, far beyond normal management rates. The team suspects the control plane is starved by traffic nobody needs the device to process. The fix uses Control Plane Policing with class maps for management, routing and scavenger traffic. The lesson explains how CoPP differs from interface ACLs and QoS policing on transit traffic.
:::

## What you need to know

### The control plane is traffic addressed to the device

Routers forward transit packets through interfaces toward other networks. Control plane packets are addressed to the device itself: SSH and HTTPS management sessions, SNMP polls, routing protocol hellos and updates, ICMP errors and ARP requests for connected subnets. Those packets consume device processor resources rather than interface bandwidth alone. A flood addressed to the router can exhaust CPU while transit forwarding continues on hardware paths, which explains the symptom of a device that routes traffic yet refuses management logins. Control Plane Policing, CoPP, protects that processor by classifying control plane packets and policing each class with rates appropriate to its function. Routing protocols receive protected allocations because adjacency loss damages the whole network. Management traffic receives a bounded allocation sized for legitimate operator rates. Scavenger or unknown traffic receives a small allocation or drop treatment. The exam discriminator is destination identity: packets destined to the device processor belong to CoPP discussion, packets merely passing through belong to interface ACL or QoS discussion

### CoPP uses class maps, policy maps and a control plane attachment

The CoPP configuration pattern mirrors QoS structure with a different attachment point. A class map matches control plane traffic by ACL, protocol or DSCP. A policy map applies police actions with committed and peak rates to each class. The service policy attaches to the control-plane global configuration context rather than to a physical interface. Reading a CoPP configuration therefore begins at the attachment statement, then expands classes and police rates. A policy attached to GigabitEthernet0/0 is interface QoS, not CoPP, even if the classes resemble management traffic. A CoPP policy with a management class that permits SSH at a realistic rate and a routing class that protects neighbor traffic reflects intent. A class with no match statement catches nothing. The exam expects that structural reading because options frequently move the same policy text to the wrong attachment point. Naming the attachment first prevents the swap between control plane protection and transit QoS every time

### Rates must match engineered expectations

CoPP rates are engineering judgments based on observed legitimate traffic. SSH administration from a jump host needs bursts during login and file transfer, so an excessively low police rate can break legitimate management while appearing secure on paper. Routing protocols need enough allocation for convergence bursts after topology changes, so starving BGP or OSPF classes can turn a protection feature into an outage cause. ICMP error messages that support path discovery and diagnostics deserve measured treatment rather than blanket drops in many designs. Unknown or scavenger classes collect traffic that matches no legitimate control need and can be dropped aggressively. Counters after deployment show conforming, exceeding and dropped packets per class, which validate the rates against real traffic. A class dropping legitimate SSH during normal operator sessions has a rate problem, not a security victory. Exam stems signal rate faults with management failures at low legitimate volume or routing flaps after CoPP deployment. The corrective action adjusts the specific class rate with evidence, rather than disabling CoPP and losing protection entirely

### CoPP complements ACLs, firewall policy and QoS

Interface ACLs filter transit and ingress traffic early. Zone based firewall policy inspects sessions crossing security zones. QoS policing shapes transit classes on congested links. CoPP protects the processor against traffic addressed to the device. Layers overlap in packet path order without becoming interchangeable. An ACL inbound on the WAN interface can drop unauthorized sources before packets reach the control plane, reducing CoPP load. CoPP still protects against authorized source floods, distributed sources that pass ACLs and protocol traffic that must reach the device. Management plane protection features that restrict which sources may reach VTY lines provide another complementary layer at the session level. Exam answers that describe CoPP as a replacement for interface ACLs miss the destination based scope. Answers that describe CoPP as bandwidth allocation for user transit miss the processor scope. The professional design states each layer job: ACL decides ingress admissibility, CoPP decides processor allocation and management line controls decide session admission. That three sentence boundary is the concept the objective tests

## How it works in practice

The core router CoPP policy protects routing adjacencies, bounds SSH management to an operator group and drops unclassified control traffic. The IOS XE fragments show the class structure and the attachment point that students must verify first.

```text
CORE1(config)# class-map match-any CM-MANAGEMENT
CORE1(config-cmap)# match access-group 110
CORE1(config)# policy-map PM-CONTROL-PLANE
CORE1(config-pmap)# class CM-MANAGEMENT
CORE1(config-pmap-c)# police rate 20000 bps conform-action transmit exceed-action drop
CORE1(config-pmap)# class class-default
CORE1(config-pmap-c)# police rate 8000 bps conform-action transmit exceed-action drop
CORE1(config)# control-plane
CORE1(config-cp)# service-policy input PM-CONTROL-PLANE
CORE1# show policy-map control-plane input
CORE1# show access-lists 110
```

The attachment line is the first verification result. The service policy sits under control-plane input, which confirms that the policy governs packets addressed to the device processor rather than transit traffic on a physical interface. The management class matches ACL 110 sources and polices SSH related control traffic to the engineered rate, while the default class bounds everything else that reaches the processor. During the next flood test, transit forwarding counters remain stable while CoPP drop counters increment in the default class and SSH from the approved jump host continues to answer.

The team tunes one rate after observing legitimate file transfer bursts exceed the initial management allocation. That adjustment is recorded with before and after drop counters, showing that the first rate was operationally low rather than the protection concept being wrong. Routing neighbor counters show no conforming traffic drops during a planned adjacency reset, which proves the routing allocation survived a convergence burst. The ticket closes with rates, classes and counters documented as a processor protection design instead of an anonymous police statement copied from another device.

### Comparison

| Protection layer | Traffic scope | Failure it prevents |
| --- | --- | --- |
| Interface ACL | Packets arriving on an interface | Unauthorized sources entering the device path |
| CoPP | Packets addressed to the device processor | Management and routing starvation during floods |
| Management line controls | Sessions attempting VTY or console login | Unauthorized or weak operator access |
| Transit QoS policing | User packets crossing congested interfaces | Bulk classes crowding voice on a link |

```oca-lab
{
  "id": "encor-5-2b-5-2b-branch",
  "type": "branch",
  "title": "Check management traffic under CoPP",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Jump-host SSH is intermittent. CoPP shows drops only in the management class; routing class counters are conforming. What evidence should guide the change?",
      "choices": [
        {
          "label": "Increase the routing class rate because SSH uses a routed path.",
          "verdict": "avoid",
          "outcome": "Management drops continue.",
          "explain": "The observed drops belong to a different class. A routing policy change leaves the measured limit intact."
        },
        {
          "label": "Compare management class matches and drop counters with representative login and transfer bursts, then adjust that class through change control.",
          "verdict": "best",
          "outcome": "The proposed rate follows measured demand.",
          "explain": "The counters localize drops to the management allocation. Evidence-based tuning preserves the other protected classes.",
          "next": "resolution"
        }
      ]
    },
    "resolution": {
      "prompt": "A measured adjustment stops drops during normal approved sessions. What should the engineer verify before closing?",
      "choices": [
        {
          "label": "Accept the first successful login as the only closure test.",
          "verdict": "avoid",
          "outcome": "Burst behavior remains untested.",
          "explain": "One session cannot represent a normal peak or demonstrate that routing remains stable."
        },
        {
          "label": "Observe management response and class counters during normal use, confirm routing adjacencies remain stable, and record the before and after rates.",
          "verdict": "best",
          "outcome": "Both access and routing stability are documented.",
          "explain": "The ticket needs service evidence and proof that routing protection remains effective, not only a changed configuration."
        }
      ]
    }
  },
  "trademark": "Illustrative Cisco network operations exercise. Cisco is a trademark of Cisco Systems, Inc. OpenCert Academy is not affiliated with Cisco."
}
```

:::warning Common pitfalls
- Attaching a CoPP style policy to a physical interface and calling it processor protection.
- Rate limiting routing protocol traffic so aggressively that convergence bursts flap adjacencies.
- Setting SSH rates from a template without measuring legitimate operator bursts at the site.
- Disabling CoPP entirely when one class rate proves too low for legitimate management.
- Expecting CoPP to filter transit user traffic that never reaches the device processor.
:::

:::exam-lens Exam focus
- Identify control plane packets by destination to the device rather than transit forwarding.
- Attach CoPP policy under the control-plane context and verify per class counters.
- Rate routing, management and default classes from legitimate traffic expectations.
- Separate CoPP processor protection from interface ACL filtering and transit QoS.
:::

:::predict Jump-host SSH becomes intermittent after CoPP deployment. Only the management class has exceed drops; routing counters conform. Which evidence should guide remediation?
Compare management matches and drops with normal login bursts, then tune only that class through change control.
:::

## Case review and decision evidence

After a CoPP policy rollout, SSH from the approved jump host becomes intermittent while transit traffic remains steady. The control-plane policy counters show exceed drops in the management class; routing-class counters remain conforming. One hypothesis is a WAN ACL blocking SSH, but the class-specific drops and continued arrival of management packets show they reach the processor. Another is a routing flood, but routing counters do not support it. Compare the configured management rate with a baseline that includes login bursts and approved file transfers. Inspect class match criteria so routing or management packets are not accidentally classified into the default class. Raise only the measured class allocation through change control, then observe conforming and exceeded counters during representative use. Do not remove the entire policy, since that would also remove processor protection for other classes. Verify adjacency stability and management response after adjustment. Preserve the observed rates and timestamps as evidence for later tuning. The control plane attachment point matters: a similar policy attached to an interface would police transit traffic and would not explain these processor counters.

The per-class drop pattern locates the symptom in management policing. Stable routing-class counters and packets arriving at the control plane weaken the ACL and routing-flood explanations.

## Summary

- Control plane traffic is addressed to the device processor for management and routing.
- CoPP classifies that traffic and polices each class by engineered rates.
- Policy attachment under control-plane distinguishes CoPP from interface QoS.
- Routing and management classes need allocations that survive legitimate bursts.
- Drop counters per class prove protection without starving adjacency protocols.
