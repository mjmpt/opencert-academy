---
id: encor-l-1.4
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.4]
lang: en
title: "Interpreting QoS configurations: classification and marking"
summary: "Classification groups packets through class maps and policy actions. DSCP marks at Layer 3 and CoS marks at Layer 2 within VLAN tags. Trust settings decide whose markings survive each boundary. A defined policy does nothing until a service policy applies it. Counters confirm whether the intended class actually carries voice."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2474.txt
    title: "RFC 2474, Definition of the Differentiated Services Field (IETF)"
    checked: 2026-12-10
    expect: ["Differentiated Services Field"]
  - url: https://www.rfc-editor.org/rfc/rfc2598.txt
    title: "RFC 2598, An Expedited Forwarding PHB (IETF)"
    checked: 2026-12-10
    expect: ["Expedited Forwarding PHB"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A call center complains that voice sounds clipped during a busy hour while file transfers finish quickly. The network team suspects that Expedited Forwarding markings were applied on the access switch but removed at the wide area router. A junior engineer is given the running configuration from three devices and asked to interpret where classification happens, which values survive each hop and which policy actually protects voice. This lesson teaches that reading habit: find the classifier, find the marker, find the queue and name the trust boundary.
:::

:::predict A phone sends DSCP EF, but the access switch counters show the voice class at zero while laptop traffic matches a broad data class; what should the engineer inspect first?
Inspect the ingress classification match and trust boundary on the phone port. A visible DSCP value does not prove that the configured class map matches it or that a policy is attached in the relevant direction.
:::

## What you need to know

### Classification answers what kind of traffic this is

Quality of service starts with classification, which groups packets so the network can treat them differently. On Cisco IOS XE devices classification can match an access list, a protocol, a port, DSCP, CoS or NBAR application recognition. A class map holds those match statements, and a policy map applies actions to matching packets such as marking, policing, shaping or queueing. Reading a configuration means tracing that chain in order: class map matches, policy map references the class, an interface or control plane policy applies the policy map. Many exam configurations hide the active policy in a sub interface or in a service policy applied inbound on a trunk. A class that is defined but never referenced does nothing. A policy that is referenced only outbound on one interface does nothing for traffic entering another interface. The first skill is therefore structural, not numerical. Find the service policy statement, then follow each class to its action, then confirm the direction and the physical or logical interface. Only after that chain is visible does the DSCP or CoS value matter

### Marking with DSCP and CoS

Marking writes a trust signal into the packet header. At Layer 3 the Differentiated Services Code Point, DSCP, uses six bits in the type of service byte. Voice commonly receives Expedited Forwarding, with DSCP 46, because that class is built for low delay and jitter sensitive traffic. Interactive video often uses Assured Forwarding classes, and scavenger traffic can receive a low DSCP so bulk transfers yield under congestion. At Layer 2 Ethernet, Class of Service uses three priority bits in the VLAN tag, with values from 0 to 7. A trust boundary decision states where markings are trusted and where they are rewritten. Access switches often trust CoS or DSCP from phones, rewrite untrusted PC traffic to zero and remark at the distribution boundary. The exam trap is a mismatch between layers: a phone marks CoS 5, the switch ignores CoS, and the router later sees DSCP 0. Reading the configuration means checking the trust setting on every ingress interface and the mapping table that converts one field into the other. DSCP values in profiles are standardized, but the action a value receives depends on the local policy attached to the interface

### Trust boundaries and rewrite points

A trust boundary is the point where the network stops accepting markings from outside and starts setting its own. Inside the boundary, phones and trusted applications can mark traffic and the network honors it. Outside the boundary, customer or user markings are reset so one department cannot claim expedited treatment for bulk traffic. In campus designs the access switch is a common boundary because the phone can mark voice and the switch can remark PC traffic. In provider designs the boundary sits at the customer edge router. Interpreting a configuration therefore requires asking who set the value and who had authority to set it. A DSCP 46 packet arriving from an untrusted user port with no remarking rule is a policy hole, not a voice guarantee. A DSCP 0 packet leaving a distribution switch after a trust setting was removed is the opposite hole. Exam stems often place the correct policy on the wrong device or in the wrong direction. The disciplined answer names the boundary, names the ingress interface and confirms that the rewrite happens before congestion can occur. Marking after a queue has already dropped packets cannot recover interactive quality

### Reading a policy in four passes

A reliable reading method uses four passes over the configuration. Pass one finds every service policy statement and notes interface and direction. Pass two expands each policy map into its classes and actions, marking which class matches voice, signaling, video and default traffic. Pass three checks trust and remarking on ingress interfaces, especially phone ports and trunks from access layers. Pass four checks the queueing action attached to the voice class, because a correct DSCP with no priority queue still waits behind bulk traffic. The next lesson covers policing, shaping and queueing in depth. This lesson stays at interpretation level because the objective wording for 1.4 asks students to interpret configurations rather than build a full design. A typical exam item shows a class map matching DSCP 46, a policy that trusts it on one trunk and a second trunk with no trust setting. The correct conclusion is partial protection: voice is honored on one path and reset on another. That partial answer is more precise than a global claim that QoS is enabled, and precision is what the scoring rubric rewards

## How it works in practice

The engineer collects the relevant configuration fragments from the access switch, the distribution switch and the wide area router. The fragments below show a voice class, a trust setting and the point where markings were being reset.

```text
ACCESS1# show running-config interface GigabitEthernet1/0/5
interface GigabitEthernet1/0/5
 description Finance phone and PC
 switchport mode trunk
 switchport voice vlan 20
 mls qos trust device cisco-phone

DIST1# show running-config | section policy-map
policy-map CAMPUS-IN
 class VOICE
  set dscp ef
 class CALL-SIGNALING
  set dscp af31
 class class-default
  set dscp default
!
interface GigabitEthernet1/1
 service-policy input CAMPUS-IN
WAN-RTR# show policy-map interface GigabitEthernet2/0
  Service-policy output: WAN-OUT
    Class-map: VOICE (match-any)
      match dscp ef
    91248 packets, 18420512 bytes
```

The fragments explain the symptom without guessing. The access switch trusts a Cisco phone on the voice VLAN, and the distribution policy marks voice as Expedited Forwarding with DSCP EF. The wide area router matches DSCP EF on output, so the voice class survives to the branch when the path follows that design. The fault area is therefore narrow: any ingress path that lacks the inbound policy or the phone trust setting resets voice to default before the wide area router can honor it. The engineer records that boundary explicitly and fixes the missing trust statement at the affected access layer instead of rewriting every policy in the network.

Verification uses counters from the policy map rather than user opinion. After the correction, voice packets increment in the VOICE class on the wide area output and the default class no longer carries phone traffic during the busy hour test. The lesson habit is to tie each configuration statement to an observable counter. A class map with matches but no packets may be healthy on a quiet day. A policy with packets but no marking action explains clipped voice during congestion. Reading those two outputs together turns a configuration dump into a diagnosis.

### Comparison

| Configuration element | Question it answers | Common reading error |
| --- | --- | --- |
| Class map | Which packets belong to this class | Assuming a defined class is active |
| Policy map action | Mark, police, shape or queue | Reading DSCP values without the action |
| Trust setting | Whose marking is honored here | Trusting user ports by default |
| Service policy placement | Where and in which direction it applies | Checking output when policy is inbound |

:::warning Common pitfalls
- Declaring QoS enabled because a policy map exists, without confirming where the service policy is applied.
- Honoring DSCP EF from untrusted user ports and letting bulk traffic claim the voice class.
- Trusting CoS at Layer 2 while the router decision uses DSCP at Layer 3 with no mapping.
- Marking voice correctly but attaching no priority treatment, so packets still wait in a FIFO queue.
- Checking only the wide area router when the reset happened at an earlier campus boundary.
:::

:::exam-lens Exam focus
- Trace class map, policy map and service policy placement in interface and direction order.
- Name standard markings: Expedited Forwarding for voice and Assured Forwarding classes for video types.
- Locate the trust boundary and the rewrite point in a configuration fragment.
- Distinguish a defined class from an active class with packet counters.
:::

## Summary

- Classification groups packets through class maps and policy actions.
- DSCP marks at Layer 3 and CoS marks at Layer 2 within VLAN tags.
- Trust settings decide whose markings survive each boundary.
- A defined policy does nothing until a service policy applies it.
- Counters confirm whether the intended class actually carries voice.
