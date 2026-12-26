---
id: encor-l-6.6
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-6.6]
lang: en
title: "Constructing EEM applets for device local automation"
summary: "EEM applets bind device local events to ordered actions on IOS XE. Event arguments narrow triggers to the exact interface or pattern intended. Action order and safety limits prevent loops and unintended state changes. Controlled trigger tests prove history, counters and resulting configuration. Local applets complement central controllers during shared fate outages."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc6241.txt
    title: "RFC 6241, Network Configuration Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Network Configuration Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc3411.txt
    title: "RFC 3411, An Architecture for Describing SNMP Management Frameworks (IETF)"
    checked: 2026-12-10
    expect: ["Simple Network Management Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A branch router loses its primary uplink several times a month. Each time an operator manually enables a backup enabling configuration through a secondary path and records the outage. The team wants the router itself to react to a specific interface event: when the primary link goes down, log the event, send a message and apply a prepared backup route change for a bounded period. The engineer builds an Embedded Event Manager applet with a clear trigger, actions, persistence limits and a test plan.
:::

## What you need to know

### EEM applets react to device local events

Embedded Event Manager, EEM, lets an IOS XE device watch for events and execute configured actions without an external controller. Event detectors include interface link state changes, syslog patterns, timer expiration, routing changes and SNMP related triggers depending on platform support. An applet binds one or more events to a sequence of actions such as CLI commands, syslog messages, SNMP traps or script execution in supported designs. That local reaction model fits branch survivability needs where controller reachability may fail with the same uplink event. The exam expects students to construct an applet at structural level: event clause, action statements, persistence or authorization settings and verification. Applet names identify the automation purpose. Action numbers order execution. A trigger that matches every interface event would fire constantly, so event arguments narrow scope by interface and state. The design habit mirrors conditional debugs: state the exact event sentence first, then bind actions that sentence justifies

### Action sequencing and safety limits need care

Actions inside an applet run in numeric order and can include CLI commands, echo messages for logging, delay instructions and failure policy statements. A link down trigger might log a message, increment an action presence in syslog and apply a prepared route preference through CLI commands that the applet is authorized to execute. Safety limits include maximum run time, action failure handling and restrictions that prevent recursive triggering by the applet own actions. Persistent applets that survive reloads need startup configuration storage, while non persistent test applets disappear after reload by design. Exam construction questions test event argument correctness, action order and the presence of a matching trigger. An applet with actions but no event never runs. An applet with an event but no actions observes without helping. An applet whose actions trigger its own event repeatedly creates a loop that run time limits must contain. Naming those structural faults is the scored skill at blueprint depth

### Testing applets without creating a second outage

Applet testing uses a controlled trigger in a maintenance window. The engineer shuts the test interface or generates the matched syslog pattern, watches applet execution through EEM history and debug output where appropriate, verifies the intended configuration state and reverses the action by hand or by a paired event. Rollback commands are written before the test because an applet that disables a primary route and fails to restore it can extend an outage. Authorization for applet CLI execution follows device privilege design, so test identities and applet execution context are documented. Verification reads applet registered state, event detector counters, history runs and device configuration after the trigger. Those outputs prove the applet fired once for the intended event and produced the intended state. A campus wide template then scopes applets by device role so a lab pattern does not deploy to core routers where the same event semantics differ. Staged deployment mirrors controller template discipline even though execution is local

### EEM complements controllers rather than replacing them

Controller automation excels at estate wide consistency, inventory and reporting. EEM excels at local survivability when the path to the controller shares fate with the failure being handled. A branch applet that reacts to uplink loss continues working during a WAN outage that isolates the branch from Catalyst Center or SD-WAN Manager. Central systems can still collect the resulting syslog evidence afterward and report applet execution across the estate. Exam stems signal EEM with device local timing needs, link event triggers and action sequences written on the device. Controller stems signal templates, inventory and assurance resources. Naming the execution location resolves the choice. Production design also limits applet authority: prepared actions should be narrow, reviewed and tested because a faulty local automation can repeat a mistake at every matching event without a controller approval gate. That limit is the final professional note in the applet record

## How it works in practice

The branch applet watches the primary uplink, logs the event and prefers the prepared backup path for the outage period. The IOS XE fragments show the event detector, ordered actions and verification commands.

```text
BR1(config)# event manager applet PRIMARY-UPLINK-DOWN
BR1(config-applet)# event interface GigabitEthernet0/0/0 link-state down
BR1(config-applet)# action 1.0 syslog msg "Primary uplink down, backup preferred"
BR1(config-applet)# action 2.0 cli command "enable"
BR1(config-applet)# action 3.0 cli command "configure terminal"
BR1(config-applet)# action 4.0 cli command "ip route 0.0.0.0 0.0.0.0 198.51.100.1 20"
BR1(config-applet)# action 5.0 syslog msg "Backup route preference applied"
BR1# show event manager history | include PRIMARY
```

The structure is verified before the controlled trigger. The applet name states its purpose, the event clause narrows detection to one interface link state transition and the action sequence logs before and after the prepared route change. During the test window the engineer shuts GigabitEthernet0/0/0, watches the syslog messages appear in order and confirms that the backup route preference enters the running configuration with the intended administrative distance. Restoring the primary interface proves the paired recovery path, and the applet history shows one execution for one trigger rather than a firing loop.

The deployment record then scopes the applet to branch routers with the same dual uplink template. Core devices receive no copy because their failure semantics and controller reachability differ. Persistence expectations are stated explicitly: the applet lives in startup configuration for the branch role so a reload during an outage does not remove the local reaction the design promised. That scoped, tested and documented applet satisfies the construction objective with operational safeguards attached.

### Comparison

| Applet element | Job | Construction fault |
| --- | --- | --- |
| Event detector | Names the exact trigger and arguments | No event clause, applet never runs |
| Ordered actions | Execute log, CLI and delay steps in sequence | Route change before enabling context prepared |
| Safety limits | Bound run time and recursive triggering | Applet actions retrigger the same event in a loop |
| Verification | History, counters and resulting device state | Trigger tested without rollback commands written |

:::warning Common pitfalls
- Writing actions with no event detector and expecting the applet to run on a schedule by default.
- Matching every interface link event when the design only concerns one primary uplink.
- Applying broad configuration actions without a tested rollback path for the recovery state.
- Letting applet actions retrigger the same event without run limits or state guards.
- Deploying a branch survivability applet to core devices where central control should own the reaction.
:::

:::exam-lens Exam focus
- Construct event clause, ordered actions and applet name as one structural unit.
- Narrow triggers by interface, state or syslog pattern from the scenario sentence.
- Test with a controlled trigger, history output and written rollback commands.
- Place EEM where local reaction must survive controller unreachability.
:::

:::predict A branch EEM history shows one run for the primary uplink down event and the backup route appears in running configuration. The applet is scoped to branch routers, but a core router has a similar interface name. What does the evidence support and what should deployment scope remain?
The evidence supports one intended branch trigger and route action. Keep the applet scoped to the tested branch role; the similar core interface name does not establish matching failure behavior.
:::

```oca-lab
{
  "id": "encor-l-6.6-branch",
  "type": "branch",
  "title": "Test a bounded local response",
  "prompt": "Choose the response supported by the operational evidence, then reassess after the follow-up fact.",
  "start": "decision",
  "nodes": {
    "decision": {
      "prompt": "During an approved window, the primary branch uplink goes down. EEM history records one applet run and the backup route appears. What should the operator confirm next?",
      "choices": [
        {
          "label": "Deploy the applet to core routers because their interface names are similar.",
          "verdict": "avoid",
          "outcome": "Role scope ignored",
          "explain": "Similar names do not prove the same trigger semantics or recovery design on core devices."
        },
        {
          "label": "Confirm the prepared route and recovery behavior on the branch, then retain branch-only scope.",
          "verdict": "best",
          "outcome": "Controlled branch result",
          "explain": "History and route state support the intended local action; role scope matches the tested design.",
          "next": "followup"
        }
      ]
    },
    "followup": {
      "prompt": "The primary link returns, but the backup route remains configured. What is the next operational step?",
      "choices": [
        {
          "label": "Follow the documented recovery procedure, verify the intended route state, and record the result.",
          "verdict": "best",
          "outcome": "Recovery verified",
          "explain": "A read back after the paired recovery step confirms the device returned to the planned state."
        },
        {
          "label": "Assume the route will disappear automatically and close the change.",
          "verdict": "avoid",
          "outcome": "Recovery unverified",
          "explain": "The evidence shows the route remains. The recovery action must be confirmed or applied according to the approved plan."
        }
      ]
    }
  }
}
```

## Summary

- EEM applets bind device local events to ordered actions on IOS XE.
- Event arguments narrow triggers to the exact interface or pattern intended.
- Action order and safety limits prevent loops and unintended state changes.
- Controlled trigger tests prove history, counters and resulting configuration.
- Local applets complement central controllers during shared fate outages.
