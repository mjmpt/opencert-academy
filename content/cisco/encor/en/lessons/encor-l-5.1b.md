---
id: encor-l-5.1b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.1]
lang: en
title: "AAA authorization, accounting and remote method selection"
summary: "Authentication proves identity and authorization grants capabilities after login. Command authorization can restrict privileged operators below full level 15 rights. Accounting exec and commands records build the central audit trail. TACACS+ separation suits granular device administration requirements. Fallback authorization policy must be chosen deliberately per site role."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2865.txt
    title: "RFC 2865, Remote Authentication Dial In User Service (IETF)"
    checked: 2026-12-10
    expect: ["Remote Authentication Dial In User Service"]
  - url: https://www.rfc-editor.org/rfc/rfc8907.txt
    title: "RFC 8907, TACACS+ Protocol (IETF)"
    checked: 2026-12-10
    expect: ["TACACS+"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
After centralized login is working, the operations manager asks for finer control: junior operators may run show commands and read state but must not change routing configuration, while senior engineers retain full access with every command recorded. The AAA design must add authorization after authentication and accounting for privileged execution. The engineer separates login identity from allowed commands and ensures that accounting records reach the server even when a session ends abruptly.
:::

## What you need to know

### Authentication proves identity, authorization grants capability

Authentication answers who is logging in. Authorization answers what that identity may do after login. On IOS XE the distinction appears as separate method lists for authentication login, authorization exec, authorization commands at privilege levels and accounting services. A user can authenticate successfully through RADIUS and still receive only read only capability if authorization returns a low privilege or a command set restricted to display operations. TACACS+ is frequently chosen for device administration because its authorization exchange can carry per command permit and deny sets for privilege level 15 sessions. RADIUS authorization for device administration traditionally returns service type and privilege attributes with less granular per command control in classic deployments. Exam stems signal the required granularity with phrases such as show commands only, no configuration commands or every command approved individually. The method selection follows that granularity. The structural reading skill is to check that an authorization method list is bound where commands execute, not merely that login authentication exists nearby

### Privilege levels and command authorization interact

Cisco privilege levels range from 0 to 15, with level 1 as ordinary user EXEC, level 15 as full privileged mode and intermediate levels assigned to selected commands in classic local authorization designs. Command authorization through AAA can approve or deny individual commands after authentication. Local command authorization can also exist on the device, which creates precedence questions when both local rules and server responses apply during server outages. The exam trap is to treat privilege 15 login as total authority even when a command authorization list restricts configuration commands. The inverse trap is to assume a restricted TACACS+ command set still permits show running-config secrets exposure; command matching includes arguments and views in granular implementations. Verification therefore tests three operator profiles: read only operator can view state and is denied configuration mode, senior operator can execute recorded commands, and a server outage profile follows the written fallback authorization rule. Each test maps to one method list in the design. Students who read only the login list cannot predict those outcomes

### Accounting records session and command activity

Accounting sends records to the AAA server for login events, exec sessions and privileged commands depending on method list bindings. A connection accounting record tracks session start and stop. Command accounting tracks executed privileged commands with user, time and terminal context. Those records support audit reconstruction after an incident: which identity changed routing configuration, from which terminal and at what time. Delivery during abrupt session termination depends on server reachability and record generation behavior at disconnect, which is why accounting design includes server groups with tested paths. Exam stems signal accounting by asking for an audit trail, command history on the server or proof of who issued a change. The correct mechanism is an accounting method list applied to commands or exec contexts, not a stronger password. Local syslog also records commands when configured, yet server accounting centralizes records across the estate where auditors collect them. Naming the record destination distinguishes a local evidence copy from the central audit system the stem describes

### Selecting RADIUS or TACACS+ from requirements

Method selection becomes predictable when requirements are listed in order. Requirement one: granular per command authorization for device administrators. TACACS+ fits because authorization is a separate function with command sets. Requirement two: 802.1X network access for users and devices with RADIUS attributes. RADIUS fits because network access designs standardize on it in most campus deployments. Requirement three: simple centralized login with privilege return. Either protocol can serve, and platform support plus server estate decides. Requirement four: accounting of every privileged command centrally. TACACS+ command accounting is a common textbook pairing, while RADIUS accounting records session events in classic models. Exam options often present one protocol as universally superior. The technically correct answer matches protocol function separation to the stated requirement. Fallback design then repeats the login lesson: server groups need dead time behavior and a deliberate local or secondary server path. Authorization fallback during server outage is especially sensitive because granting full privilege locally preserves availability while weakening central control. The stem availability statement decides whether that tradeoff is acceptable

## How it works in practice

The design keeps RADIUS for network access admissions and adds TACACS+ for device administration command control. The IOS XE fragments bind authorization and accounting method lists after the login method from the previous lesson.

```text
CORE1(config)# aaa authorization exec TACACS-EXEC group TACACSGROUP local
CORE1(config)# aaa authorization commands 15 TACACS-CMD group TACACSGROUP local
CORE1(config)# aaa accounting commands 15 ACCT-CMD start-stop group TACACSGROUP
CORE1(config)# aaa accounting exec ACCT-EXEC start-stop group TACACSGROUP
CORE1(config-line)# authorization exec TACACS-EXEC
CORE1(config-line)# authorization commands 15 TACACS-CMD
CORE1(config-line)# accounting commands 15 ACCT-CMD
CORE1(config-line)# accounting exec ACCT-EXEC
```

The binding pattern is the lesson in miniature. Login authentication from the previous configuration proves identity at session start. The exec authorization list then grants the shell profile for that identity, the commands list governs level 15 execution and the accounting lists send session and command records to the server group. A junior operator test confirms the split: login succeeds, show state commands execute and accounting records appear, while configuration mode commands return authorization denial at the server. A senior operator test shows full command execution with each privileged command recorded centrally, which is the audit result management requested.

The fallback test is deliberately cautious. With TACACS+ servers made unreachable in a window, the local keyword in the authorization lists defines the outage behavior the security office approved for branch survivability. That result is recorded as a risk acceptance rather than discovered accidentally during a later outage. The estate template therefore distinguishes headquarters devices with strict server only authorization from branch devices with local fallback. Authorization design is revealed as policy expressed in method order, which is the precise concept this objective pair expects students to articulate

### Comparison

| AAA function | Question answered | Typical binding |
| --- | --- | --- |
| Authentication | Who is this operator | Login method list on VTY or console lines |
| Exec authorization | What shell profile does this identity receive | Authorization exec list bound to lines |
| Command authorization | Which privileged commands may execute | Authorization commands list by privilege level |
| Accounting | What records prove who did what and when | Accounting exec and commands lists to server group |

```oca-lab
{
  "id": "encor-5-1b-5-1b-branch",
  "type": "branch",
  "title": "Review TACACS+ authorization",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "TACACS+ authenticates an operator, permits show commands, and records an explicit denial for one configuration command. What should be reviewed?",
      "choices": [
        {
          "label": "Inspect the exact command set and role mapping, then confirm the denied string in the accounting record.",
          "verdict": "best",
          "outcome": "The denied action is linked to a role rule.",
          "explain": "Login and read access already work. The explicit denial identifies command authorization as the layer to investigate.",
          "next": "resolution"
        },
        {
          "label": "Reset the operator password and retry the same command.",
          "verdict": "avoid",
          "outcome": "Login succeeds again but the command remains denied.",
          "explain": "A new password changes the login credential without changing the role's command permissions."
        }
      ]
    },
    "resolution": {
      "prompt": "The role lacks only the required interface description command. What is the safe authorization change?",
      "choices": [
        {
          "label": "Grant the operator all configuration commands for this task.",
          "verdict": "avoid",
          "outcome": "The operator can change unrelated settings.",
          "explain": "A broad grant exceeds the approved need to edit interface descriptions."
        },
        {
          "label": "Add the narrow command permission to the approved role and verify both the needed action and continued denial of unrelated changes.",
          "verdict": "best",
          "outcome": "The permitted change and its limits are both tested.",
          "explain": "A specific capability is justified by the task. Testing an unrelated denied command confirms that the correction did not grant broad privilege."
        }
      ]
    }
  },
  "trademark": "Illustrative Cisco network operations exercise. Cisco is a trademark of Cisco Systems, Inc. OpenCert Academy is not affiliated with Cisco."
}
```

:::warning Common pitfalls
- Deploying login authentication only and expecting show only restriction for junior operators.
- Choosing RADIUS classic attributes for a requirement that explicitly needs per command sets.
- Binding authorization lists globally but never to the VTY lines where commands execute.
- Accepting local fallback authorization during server outage without a written risk decision.
- Crediting local syslog as central accounting when auditors collect records from AAA servers.
:::

:::exam-lens Exam focus
- Separate authentication identity from exec and command authorization capability.
- Select TACACS+ for granular device command sets and RADIUS for network access admissions.
- Bind accounting exec and commands lists and verify server records per profile.
- State fallback authorization behavior as an explicit availability and risk choice.
:::

:::predict TACACS+ accepts login and show commands but records an explicit denial for one configuration command. Which control should be reviewed?
Review the role mapping and exact command set against the denied command in accounting.
:::

## Case review and decision evidence

An operator authenticated successfully through TACACS+, but a requested interface configuration command is rejected. The accounting record shows the user, command, device, and denial. A competing explanation is an authorization server outage; however, the same session can run permitted show commands and the server records an explicit command denial. Authentication established identity, while authorization withheld that capability. Check the user role, command set, privilege level, and the exact command string evaluated by policy. Do not respond by assigning privilege 15 to every network operator. If a necessary command is missing from the role, request the narrow addition and test it with the affected operational task. Verify that accounting records both the successful read and denied change. RADIUS may fit centralized network access and AAA designs, while TACACS+ is commonly selected where granular device command authorization and accounting are required; actual capabilities and platform support must be checked. Maintain a documented break-glass process with review and logs. A policy correction should preserve least privilege and make the previously denied action auditable.

A successful login and a denied configuration command are compatible outcomes. The session evidence separates identity verification from command authorization and provides the exact policy decision to review.

## Summary

- Authentication proves identity and authorization grants capabilities after login.
- Command authorization can restrict privileged operators below full level 15 rights.
- Accounting exec and commands records build the central audit trail.
- TACACS+ separation suits granular device administration requirements.
- Fallback authorization policy must be chosen deliberately per site role.
