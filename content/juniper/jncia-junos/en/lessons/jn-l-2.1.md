---
id: jn-l-2.1
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-2.1]
lang: en
title: "Junos OS architecture: Routing Engine, Packet Forwarding Engine, routing and forwarding tables"
summary: "Why Junos separates the control plane from the forwarding plane, what the Routing Engine and Packet Forwarding Engine each do, and how routes move from the routing table into the forwarding table."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-architecture.html
    title: "Junos OS architecture overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["routing engine", "packet forwarding engine"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-routing-forwarding-table-overview.html
    title: "Routing and forwarding tables overview (Juniper documentation)"
    checked: 2026-11-24
    expect: ["forwarding table"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/junos-overview/topics/concept/junos-software-components-and-processes.html
    title: "Junos OS components and processes (Juniper documentation)"
    checked: 2026-11-24
    expect: ["rpd"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
On a Monday morning the NOC of a hosting provider sees a strange pattern on its edge router `mx-edge-1`. A large route churn from an upstream BGP peer pushes Routing Engine CPU to 90 percent for twenty minutes. SSH to the router is slow and a commit takes a long time. Yet the customer traffic graphs show no drop at all, and no customer opens a ticket. The NOC manager asks the on-call engineer to explain in the incident review why customers saw nothing while the router itself felt sick. The answer is the split between the control plane and the forwarding plane, which is the core of Junos OS architecture.
:::

## What you need to know

### One operating system across platforms

Junos OS runs on Juniper routers, switches and security devices. The same CLI, the same configuration style and the same release model apply across them. That is a design goal: an engineer who knows Junos on an EX switch can read the configuration of an MX router or an SRX firewall. Platform-specific features exist, but the base stays the same.

### Separation of control and forwarding

Every Junos device has two main functional parts.

| Component | Plane | Main jobs |
|---|---|---|
| **Routing Engine (RE)** | Control plane | Runs Junos OS and its processes, routing protocols, the CLI, J-Web, SNMP, SSH, NTP and system logging. Builds the routing tables and the master forwarding table. Manages the chassis |
| **Packet Forwarding Engine (PFE)** | Forwarding (data) plane | Forwards transit packets using its copy of the forwarding table. Applies firewall filters, policers and class of service at line rate, usually in purpose-built hardware |

The RE and the PFE are connected by an internal link. The RE pushes forwarding table updates to the PFE. The PFE sends the RE the packets that need its attention.

### Why the split matters

Because forwarding happens in the PFE, a busy RE does not slow down transit traffic. In the scenario, the RE was busy with BGP updates, so management and commits were slow. The PFE kept forwarding with the table it already had. When the RE finished, it sent the changes to the PFE. The design gives stability: a problem in management or routing software does not immediately stop the data plane.

On platforms with two Routing Engines, one is primary and the other is backup. Features such as graceful Routing Engine switchover can keep forwarding going while the backup takes over. You only need the idea at this level: redundancy exists at the RE level too.

### Routing table versus forwarding table

- The **routing table** lives on the RE. It holds every route learned from every source: directly connected networks, static routes, OSPF, IS-IS, BGP and others. Several routes to the same prefix can be present.
- For each prefix, Junos selects one **active route**, using route preference and then protocol tie breakers.
- Only active routes are copied into the **forwarding table**. The RE keeps the master copy, and the PFE holds the copy it uses to forward.

| Table | Where | Contains | Used for |
|---|---|---|---|
| Routing table (for example `inet.0`) | Routing Engine | All learned routes, active and inactive | Route selection, policy, advertisement |
| Forwarding table | RE master copy, PFE working copy | Active routes with resolved next hops | Packet forwarding |

### Processes on the Routing Engine

Junos OS is modular. Separate processes, also called daemons, handle separate jobs. The routing protocol process (`rpd`) runs routing protocols and maintains the routing tables. Other processes manage interfaces, the chassis, management access and the CLI. Each process runs in its own protected memory space, so a fault in one process does not normally crash the others. Many processes can be restarted from the CLI for troubleshooting, under guidance from support.

## How it works in practice

### Following a route from protocol to packet

```text
1. OSPF on the RE learns 10.50.0.0/16 from a neighbor.
2. A static route for 10.50.0.0/16 already exists (preference 5).
3. rpd places both routes in inet.0 and marks the static route active (5 beats 10).
4. The RE installs the active route in its master forwarding table.
5. The RE sends the update to the PFE over the internal link.
6. A transit packet to 10.50.1.1 arrives on ge-0/0/1.
7. The PFE looks up its forwarding table, finds 10.50.0.0/16, and sends the packet out.
   The RE is not involved in step 7.
```

### Commands that show each layer

```text
user@mx-edge-1> show chassis routing-engine
user@mx-edge-1> show route 10.50.1.1
user@mx-edge-1> show route forwarding-table destination 10.50.1.1
```

`show chassis routing-engine` shows RE CPU, memory and uptime. During the incident it would show high user CPU. `show route` reads the routing table on the RE and lists all routes for the prefix, with the active one marked by `*`. `show route forwarding-table` shows what the device actually uses to forward. If the two disagree for a short time during churn, the forwarding table is still being updated.

### Writing the incident review

The engineer writes: "RE CPU was high because of BGP churn. Transit forwarding is done by the PFE, which kept its forwarding table, so customer traffic was not affected. Management access and commits run on the RE and were slow. Action: review BGP damping and prefix limits with the upstream." This is a typical good answer: it names the plane, the component and the effect.

### Reading the incident evidence

A useful review separates the symptom from the customer-facing effect. High RE CPU is evidence about work on the control plane. It can explain why an SSH session responds slowly or why a candidate takes longer to validate. It does not by itself show that the PFE stopped forwarding. In this case, the route lookup and forwarding-table entry agree on the active destination and next hop, and the traffic graphs show no drop. Those observations support the narrower conclusion that management was degraded while transit continued.

The review should preserve what was measured and when. Note the BGP churn window, the RE CPU observation, the route and forwarding-table lookup for the synthetic destination, and the traffic counter interval. Avoid claiming that every flow was healthy based on one lookup. A route entry confirms the selected next hop for that destination, while counters summarize traffic at their own interface and time scope. If users later report loss, collect the affected destination and compare the RE route view, PFE forwarding view, and relevant interface counters for that interval. Do not clear routes or restart a process merely to make the CLI responsive.

:::predict During BGP churn, `show chassis routing-engine` shows 90% RE CPU. `show route 10.50.1.1` selects the static `10.50.0.0/16`, the forwarding table contains that next hop, and customer traffic counters remain steady. What should the incident review conclude?

**Answer:** The Routing Engine is busy processing control-plane updates and management work, while the Packet Forwarding Engine continues forwarding with its installed table. The evidence supports a management slowdown rather than a transit outage.
:::

```oca-lab
{
  "id": "jn-l-2.1-re-pfe-route-evidence",
  "type": "branch",
  "title": "Separate RE pressure from transit forwarding",
  "prompt": "Follow the route evidence through the control and forwarding planes before drawing an outage conclusion.",
  "trademark": "Illustrative JNCIA-Junos learning exercise using synthetic values.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "On `mx-edge-1`, RE CPU reaches 90% during BGP churn. `show route 10.50.1.1` selects `10.50.0.0/16` via `192.0.2.6`; the forwarding-table lookup shows the same destination and next hop. Customer traffic counters remain steady. What is the best interpretation?",
      "choices": [
        {
          "label": "Transit packets are being forwarded by the RE, so high RE CPU proves the customer path is congested.",
          "verdict": "avoid",
          "outcome": "This assigns ordinary transit forwarding to the wrong component and conflicts with the steady traffic evidence.",
          "explain": "The PFE forwards transit packets using its installed forwarding-table copy."
        },
        {
          "label": "BGP churn is making the RE slow, while the PFE continues to forward using the installed route.",
          "verdict": "best",
          "outcome": "The routing and forwarding views agree, and stable customer counters support continued transit forwarding.",
          "explain": "The RE handles control and management work; the PFE handles transit forwarding.",
          "next": "second"
        },
        {
          "label": "The static route is inactive because the routing table has more than one route source.",
          "verdict": "avoid",
          "outcome": "The lookup explicitly marks the selected route active; other route sources do not make it inactive.",
          "explain": "Read the active marker and compare the forwarding-table entry for the same destination."
        }
      ]
    },
    "second": {
      "prompt": "SSH and commits remain slow, but the PFE route and customer counters stay stable during the event. Which incident note and follow-up are supported by this evidence?",
      "choices": [
        {
          "label": "Declare a customer traffic outage and clear the forwarding table to reduce RE work.",
          "verdict": "avoid",
          "outcome": "The observed data does not show a transit outage, and clearing forwarding state is an unsafe response to control-plane load.",
          "explain": "Do not change forwarding state without evidence and an approved change plan."
        },
        {
          "label": "Record a control-plane management slowdown with transit forwarding intact, then review BGP churn and peer prefix controls with the upstream.",
          "verdict": "best",
          "outcome": "The note matches both plane-specific observations and keeps follow-up focused on the route-update source.",
          "explain": "State the measured impact precisely and investigate the control-plane event."
        },
        {
          "label": "Restart `rpd` immediately because any busy routing process means the PFE has lost its route.",
          "verdict": "avoid",
          "outcome": "The forwarding-table evidence still shows the route, so the claimed failure is not established.",
          "explain": "Use the route and forwarding views before selecting a process-level action."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Believing the RE forwards transit traffic.** It does not on hardware platforms. Transit forwarding is the PFE's job.
- **Expecting every route in the forwarding table.** Only active routes are installed. Inactive routes stay in the routing table as backups.
- **Reading `show route` and assuming the PFE uses the same view.** It is very close, but `show route forwarding-table` is the forwarding view.
- **Assuming a slow CLI means an outage.** A busy RE slows management while forwarding continues. Check traffic counters before declaring an outage.
- **Thinking one daemon failure stops the router.** The modular design isolates processes, so one fault usually stays contained.
:::

:::exam-lens Exam focus
- Identify which component runs routing protocols and management, and which forwards packets.
- Explain the benefit of separating control and forwarding planes.
- Say which routes are copied into the forwarding table.
- Recognize that Junos uses one operating system and CLI across platforms.
- Name `rpd` as the routing protocol process.
:::

## Summary

- Junos OS uses one operating system, CLI and configuration style across Juniper platforms.
- The Routing Engine is the control plane: protocols, CLI, management, routing tables.
- The Packet Forwarding Engine is the forwarding plane: transit packets, filters, policers and CoS at line rate.
- The routing table holds all routes; only active routes go into the forwarding table.
- A busy RE slows management but does not stop transit forwarding.
- Modular processes such as `rpd` run in protected memory, so faults stay contained.
