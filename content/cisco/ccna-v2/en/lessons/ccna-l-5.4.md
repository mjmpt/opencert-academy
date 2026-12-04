---
id: ccna-l-5.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.4]
lang: en
title: "SNMP in network operations: managers, agents, MIBs, polls, traps and versions"
summary: "How SNMP collects device data and sends alerts, the roles of manager, agent, MIB and OID, the operations and ports, the security differences between SNMPv2c and SNMPv3, and a safe IOS configuration."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc3411
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-11-25
    expect: ["SNMP"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A company's monitoring system graphs bandwidth for every WAN link and alerts when an interface goes down. It uses SNMPv2c with the community string "public" on all 200 devices. A security audit flags three problems: the community is a default value, it travels in clear text, and any host on the network can query the devices. The audit also notes that some interface-down alerts never reached the monitoring server during last month's outage. The network team must move to SNMPv3, restrict access, make alerts reliable, and show that graphs still work.

## What you need to know

### What SNMP is for

The Simple Network Management Protocol lets a central system read values from devices, such as interface counters, CPU load and temperature, and receive alerts when something happens. It is the classic foundation of network monitoring, and many tools still depend on it, even as streaming telemetry and APIs grow.

### Components

| Component | Role |
|---|---|
| **SNMP manager** (NMS) | The monitoring server that polls devices and receives notifications |
| **SNMP agent** | Software on the device that answers queries and sends notifications |
| **MIB** (Management Information Base) | The structured collection of variables a device exposes |
| **OID** (object identifier) | The unique numeric address of each variable in the MIB tree |

For example, interface counters are defined in the standard IF-MIB. A manager asks for an OID, and the agent returns the value.

### Operations

| Operation | Direction | Port | Use |
|---|---|---|---|
| **Get**, **GetNext**, **GetBulk** | Manager to agent | UDP 161 | Read values; GetBulk reads many at once (v2c and v3) |
| **Set** | Manager to agent | UDP 161 | Change a value; rarely allowed in practice |
| **Trap** | Agent to manager | UDP 162 | Unacknowledged notification, such as link down |
| **Inform** | Agent to manager | UDP 162 | Acknowledged notification; the agent resends until confirmed |

**Polling** builds graphs and trends: the manager asks every few minutes. **Notifications** give fast alerts: the device reports at once. A trap can be lost in a congested or failing network, and nobody knows. An inform is confirmed by the manager, which is why informs are more reliable for important alerts.

### Versions

| Version | Security | Notes |
|---|---|---|
| SNMPv1 | Community string, clear text | Legacy |
| SNMPv2c | Community string, clear text | Adds GetBulk and informs |
| **SNMPv3** | Users with authentication and encryption | Recommended |

A community string works like a shared password sent in clear text. Anyone who captures it can read, or with a read-write community change, the device.

SNMPv3 defines **security levels**:

| Level | Authentication | Encryption |
|---|---|---|
| noAuthNoPriv | No (username only) | No |
| authNoPriv | Yes, for example SHA | No |
| **authPriv** | Yes | Yes, for example AES |

Use **authPriv**, and restrict which manager addresses may query each device with an ACL.

### Polling interval and counter wrap

Graphs come from repeated polls of counters that only grow, such as octets received on an interface. The manager subtracts one reading from the next and divides by the time between them to get a rate. Older 32-bit counters wrap around quickly on fast links, so a gigabit interface polled every five minutes can wrap between polls and produce wrong graphs. The IF-MIB defines 64-bit high-capacity counters for this reason, and SNMPv2c and SNMPv3 can read them. A shorter polling interval gives finer graphs but adds load on devices and the manager, so teams pick an interval per device role.

## How it works in practice

### The old configuration

```text
snmp-server community public RO
snmp-server host 10.0.0.70 version 2c public
snmp-server enable traps snmp linkdown linkup
```

No ACL, a default community, clear text, and unacknowledged traps.

### The new SNMPv3 configuration

```text
no snmp-server community public RO
access-list 20 remark NMS servers only
access-list 20 permit host 10.0.0.70
snmp-server view ALL iso included
snmp-server group MON v3 priv read ALL access 20
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server host 10.0.0.70 informs version 3 priv nms
snmp-server enable traps snmp linkdown linkup
```

- The **view** defines which part of the MIB the group can see; `iso included` means everything.
- The **group** sets the security level (`priv` means authPriv), the read view and the ACL.
- The **user** belongs to the group and has its own authentication and privacy passwords.
- The **host** line sends notifications as informs with SNMPv3 authPriv.

SNMPv3 users do not appear in `show running-config`, because their keys are stored separately. Check them with:

```text
show snmp user
show snmp group
show snmp
```

`show snmp` shows packet counters, including bad community names or unknown users, which help when the manager reports timeouts.

### Updating the manager

On the monitoring server, each device entry changes to SNMPv3 with the same username, authentication protocol and password, and privacy protocol and password. The team migrates one site first, confirms the graphs continue without gaps, then rolls the change out with an automation tool.

### Testing alerts

In a maintenance window the team shuts a test interface on a lab router. The manager receives the inform, and the router's counters show the inform was acknowledged. With informs, a notification sent during a brief network problem is retried instead of lost.

## Common pitfalls

- **Leaving default communities** such as public and private on devices.
- **Allowing read-write access** with SNMP when no tool needs Set.
- **No ACL on SNMP**, so any host can query devices.
- **Expecting traps to be reliable.** Traps are not acknowledged; use informs for important alerts.
- **Looking for SNMPv3 users in the running configuration.** Use `show snmp user`.

## Exam focus

- Describe the manager, agent, MIB and OID.
- Know the operations and ports: Get and Set on UDP 161, traps and informs to UDP 162.
- Explain the difference between traps and informs.
- Compare SNMPv2c and SNMPv3 security, including the authPriv level.
- Recognize a safe SNMPv3 configuration with a group, user, view and ACL.

## Summary

- SNMP lets a manager poll agents for MIB values identified by OIDs.
- Polling uses UDP 161; notifications go to the manager on UDP 162.
- Informs are acknowledged and resent; traps are fire and forget.
- SNMPv2c uses clear-text community strings; SNMPv3 adds authentication and encryption.
- Use SNMPv3 authPriv, restrict access with an ACL and remove default communities.
