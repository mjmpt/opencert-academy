---
id: encor-l-1.3
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.3]
lang: en
title: "Cisco SD-Access working principles: fabric control and data planes"
summary: "SD-Access separates endpoint location, forwarding and policy decisions. Edge nodes attach endpoints while border nodes connect traditional networks. Virtual networks segment traffic and group tags label policy identity. The control plane mapping replaces flooding for endpoint discovery. Staged migration keeps legacy VLANs reachable through routed borders."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348.txt
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-12-10
    expect: ["Virtual eXtensible Local Area Network"]
  - url: https://www.rfc-editor.org/rfc/rfc6830.txt
    title: "RFC 6830, The Locator/ID Separation Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Locator/ID Separation Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A university replaces a flat campus network where every incoming cable could reach the finance VLAN. The security office needs per user policy that follows a student from a dormitory jack to a library wireless connection. The network team proposes Cisco SD-Access with a fabric control plane, virtual networks and scalable group tags. The project lead must explain how the fabric differs from a traditional campus, how traditional devices remain connected during migration and why the control plane matters more than another VLAN design.
:::

:::predict The campus pilot shows the endpoint in the correct virtual network but packets are denied because its group policy class differs from the server group; which fabric concept is evidenced?
The virtual network provides segmentation, while scalable group policy expresses the group based access decision. Correcting a route or VLAN alone would not resolve a policy classification mismatch.
:::

## What you need to know

### Fabric roles in plain language

An SD-Access fabric divides campus forwarding into named roles. The control plane node maintains the mapping between endpoint addresses and their current locations. Fabric edge nodes connect wired endpoints and report them to the control plane. Fabric border nodes connect the fabric to the rest of the campus, to data centers and to the wide area edge. Wireless controllers integrate access points so wireless endpoints join the same fabric model. Catalyst Center acts as the automation and assurance platform that provisions these roles and applies policy. The exam expects those role names and their plane assignment. Control plane work answers the question where is this endpoint now. Data plane work carries the frame or packet to that location using VXLAN encapsulation between fabric nodes. Policy work answers a different question: is this endpoint allowed to talk to that endpoint at all. Keeping those three questions separate prevents most confusion. A host moving between buildings keeps the same IP address in many designs, while the control plane updates the location mapping and the data plane forwards to the new edge node. Traditional campus design answers location with spanning tree and ARP tables. Fabric design answers location with a mapping database and a host routing protocol

### Virtual networks, scalable groups and policy

Inside the fabric, virtual networks provide segmentation similar in purpose to VRFs: finance, student, faculty and guest traffic keep separate routing and policy domains. Scalable group tags, abbreviated SGTs, label endpoints and devices by group so policy can match groups instead of thousands of individual IP addresses. A policy decision can then state that the student group may reach the library service group but not the finance group, and fabric devices enforce that decision locally. That identity based model is the headline difference from a traditional access list tied to subnets and switch ports. The data plane still uses VLANs locally at the edge for practical attachment, and border nodes still hand traffic to traditional routed networks. The exam trap is to describe SGTs as VLAN numbers or VXLAN network identifiers. They are policy labels carried with traffic inside the fabric, often in a security group tag field, while the VXLAN identifier carries the virtual network segment. Naming which field carries which meaning resolves multi option questions quickly during the exam

### Control plane compared with traditional learning

In a traditional campus, switches learn MAC addresses from flooded frames and spanning tree decides which links forward. Endpoint movement works, but broadcasts, unknown unicast flooding and wide spanning tree domains travel with the design. In an SD-Access fabric, the edge node registers the endpoint with the control plane, and the control plane distributes a mapping system database entry similar in spirit to a LISP mapping. When a source edge node needs a destination, it consults the control plane mapping instead of flooding a broadcast to discover the location. The result is fewer floods, faster host mobility across fabric edges and a central view of which endpoint sits where. The principles resemble LISP because both separate endpoint identity from locator information. LISP itself appears in a later objective, and the resemblance is intentional in the curriculum: SD-Access uses modern fabric protocols, while the exam still asks students to explain LISP as a network virtualization concept. Do not answer an SD-Access stem with spanning tree root claims, and do not answer a LISP stem with SGT policy claims. The shared idea is identity to location mapping. The product facts and policy features differ

### Traditional campus interoperation during migration

Real campuses migrate in stages, and the blueprint explicitly asks how a traditional campus interoperates with SD-Access. Border nodes provide the meeting point. Traditional distribution switches, server VLANs and non fabric sites route into the fabric through border devices, which translate between fabric virtual networks and traditional Layer 3 adjacencies. During migration a method sets range can include a traditional VLAN inside a fabric virtual network so legacy devices keep working while new edge nodes join the fabric. Wireless integration follows the same staged idea: a wireless LAN controller can anchor clients into the fabric so a roaming client keeps fabric policy. The main design risk is inconsistency at the border: mismatched virtual network to VRF mappings, missing routes between segments or policy that differs between fabric and traditional paths. Exam answers that describe interoperation by border nodes and routed handoffs are correct. Answers that describe stretching a traditional VLAN across the whole fabric with no border control describe the old problem, not the migration path. The end state can still route at borders for external services, because the fabric purpose is campus segmentation and policy, not isolation from the rest of the enterprise

## How it works in practice

The university pilot covers one library floor and one finance office. The checks below show fabric node roles, a virtual network and an endpoint mapping entry so the team can verify policy before expanding to dormitories.

```text
LIB-EDGE# show fabric summary
Role            Device          Status
Border          BDR1            provisioned
Edge            LIB-EDGE        provisioned
Control        CTRL1           provisioned
LIB-EDGE# show lisp instance-id 4096 ipv4 route
10.20.30.0/24, uptime 2d21h, expires never
  via 2001:db8:1::1, publish uptime 2d21h, RLOC 10.255.0.11
LIB-EDGE# show cts role-based policy
Current Policy: ENABLED
  interface GigabitEthernet1/0/10
    Three-Tap: 0  SGT: 0010  Trusted SGT
```

The summary output proves the role separation that the design promised. One node is the border, one is the edge and one is the control plane, so a question about endpoint location belongs to the control node while user traffic enters through the edge node. The mapping entry shows the identity to locator idea in operational form: a campus prefix resolves to a routing locator that the fabric can reach. The security tag output adds the third question. The library port trusts a group tag, which lets policy follow the endpoint group instead of a single IP address rule written on one switch.

Migration testing then connects a traditional finance server VLAN through the border node and confirms routed reachability without extending its broadcast domain into the fabric. Student wireless clients join through the wireless controller and receive the same group policy in the library and in a dormitory. The after action note records the residual work plainly: border route maps and segment mappings need review at every expansion stage. That staged discipline is exactly what the interoperation part of the objective expects students to name.

### Comparison

| Campus element | Traditional campus | SD-Access fabric |
| --- | --- | --- |
| Endpoint location | MAC learning and spanning tree | Control plane mapping database |
| Segmentation | VLANs and router ACLs | Virtual networks plus group based policy |
| Endpoint movement | New MAC learned at new switch | Mapping updated, address can stay stable |
| Legacy connection | Direct trunk or routed link | Border node handoff to traditional networks |

```oca-lab
{
  "id": "encor-13-fabric-policy-check",
  "title": "Separate fabric location from group policy",
  "type": "branch",
  "start": "classification",
  "nodes": {
    "classification": {
      "prompt": "The moved endpoint is visible in the correct virtual network, but the server denies its session because the endpoint group differs from the server group. What should the operator inspect?",
      "choices": [
        {
          "label": "Change the underlay route to the server subnet",
          "verdict": "avoid",
          "outcome": "A route change does not correct a group based policy mismatch.",
          "explain": "The endpoint is already visible in its virtual network and the denial names group difference. Routing is not the first unresolved decision."
        },
        {
          "label": "Verify endpoint group assignment and the group policy rule for the server",
          "next": "location",
          "verdict": "best",
          "outcome": "The evidence points to policy classification, not missing endpoint location.",
          "explain": "Reachability within the virtual network is established. Compare the observed source group and destination group with the intended access rule."
        }
      ]
    },
    "location": {
      "prompt": "After correcting the group, the moved endpoint is still intermittently sent to its previous site; what evidence distinguishes this from the policy issue?",
      "choices": [
        {
          "label": "Compare current endpoint registration and cached location at the ingress edge",
          "verdict": "best",
          "outcome": "Stale location state can direct traffic to an old attachment even after policy is correct.",
          "explain": "The intermittent old-site path is a location symptom. Check control plane registration and edge cache timestamps separately from the group rule."
        },
        {
          "label": "Broaden the group policy to permit all destinations",
          "verdict": "avoid",
          "outcome": "A broad permit hides the original policy boundary and cannot update location state.",
          "explain": "The symptom is now a stale path to the previous site. Expanding access would neither refresh the endpoint map nor preserve least privilege."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Describing SGT values as VLAN numbers or VXLAN identifiers instead of policy labels.
- Answering an SD-Access stem with spanning tree root election as the main mechanism.
- Forgetting the border node when a stem asks how a traditional server VLAN reaches fabric endpoints.
- Assuming fabric policy removes the need for routed borders to data centers and the wide area.
- Confusing the SD-Access control plane mapping with a DNS lookup performed by the host.
:::

:::exam-lens Exam focus
- Assign edge, border and control roles to the data plane, control plane and policy questions.
- Explain virtual networks for segmentation and SGTs for group based policy.
- Describe identity to location mapping as the fabric answer to endpoint mobility.
- Name border nodes as the interoperation point with a traditional campus.
:::

## Case decision lab

## Summary

- SD-Access separates endpoint location, forwarding and policy decisions.
- Edge nodes attach endpoints while border nodes connect traditional networks.
- Virtual networks segment traffic and group tags label policy identity.
- The control plane mapping replaces flooding for endpoint discovery.
- Staged migration keeps legacy VLANs reachable through routed borders.
