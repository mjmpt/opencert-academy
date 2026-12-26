---
id: encor-l-5.1
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-5.1]
lang: en
title: "Device access control: vty lines, local users and AAA authentication"
summary: "Line blocks gate transport and bind the authentication method for each session type. Named local users provide accountable fallback identity on the device. AAA method lists order server groups and fallback sources explicitly. RADIUS and TACACS+ differ in transport, encryption scope and authorization granularity. Fallback order must match the stated availability requirement of the stem."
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
An audit of core routers finds telnet enabled on VTY lines, three shared local accounts with no owner and one dormant contractor account from a project two years earlier. The security office requires SSH only management, named local accounts during migration and centralized AAA authentication with a survivable fallback. The engineer must configure line security, local user records and AAA method lists in an order that never locks operators out of the estate.
:::

## What you need to know

### Lines decide who may attempt login and how

Console, auxiliary and VTY lines are the device access entry points students configure first. VTY lines carry remote management sessions and must accept SSH transport only in a hardened design. Input transport restrictions, timeout values, access class statements and logging of login events shape each line range. Console access remains the break glass path when network management fails, so console settings receive separate treatment rather than copied VTY values blindly. The exam reading pattern checks three facts per line block: transport input allowed protocols, login method applied and timeout or access class present. A VTY block with transport input all and no access class is an audit finding even if AAA is perfect elsewhere. A console block with a weak timeout process can matter in a locked wiring closet scenario. Line configuration is therefore the outermost gate. AAA methods decide identity verification behind that gate, and local accounts provide the fallback or standalone identity store. Reading the line block first prevents the error of perfecting AAA for sessions that never reach the authentication stage

### Local users provide named fallback identity

Local user records on a device store usernames with hashed secrets for authentication when no AAA server answers or for standalone devices. Named accounts replace shared enable style access because actions can be attributed to a person and dormant accounts can be removed without breaking a team credential. Privilege levels separate read only monitoring from full configuration authority, although modern designs often pair named accounts with role based authorization through AAA. Secret hashing protects stored passwords, and current IOS XE guidance favors strong secret types over reversible forms. The migration pattern is deliberate: create named local accounts, test them, then point lines at AAA with local fallback in the method list. Skipping the test step locks the estate during a WAN outage. Exam stems test fallback order by asking which identity source answers when the AAA server is unreachable. A method list ending in local answers locally. A method list without local denies login when servers fail, which may be correct for a strict vault design and wrong for a survivable branch design. The stem context decides, so students must read the availability requirement before judging the method list

### AAA authentication centralizes identity proof

Authentication, Authorization and Accounting, AAA, coordinates identity services between device and server. Global aaa new-model enables the framework. Login authentication method lists then bind line blocks to ordered server groups and fallbacks. RADIUS is the most common IETF protocol for network device authentication, using UDP based exchanges with shared secrets and attributes. TACACS+ is the Cisco originated protocol standardized later, separating authentication, authorization and accounting functions and commonly carrying granular per command authorization for device administration. Exam contrast points are transport behavior, authorization granularity and typical administration use. RADIUS encrypts only the password field in its classic model and combines authentication with authorization attributes. TACACS+ encrypts the full payload in its traditional design and separates the three functions. Either protocol can front device login through server groups, with dead time and server selection affecting failover behavior. Verification uses test logins, debug output sparingly and server accounting records to prove which method actually answered. A configured server group that lines never reference authenticates nobody, which is the structural error students must catch in configuration reading

### Method lists are ordered policies, not decorations

A login method list reads as an ordered sentence: try these RADIUS servers, then that TACACS+ group, then local accounts if the design allows fallback. The first responsive method that completes its role decides the outcome. Server group dead time removes an unresponsive server from immediate selection so login does not wait through repeated timeouts during an outage. Authorization method lists then decide what the authenticated identity may do. Accounting method lists decide what is recorded. Exam questions often scramble those three list types. The discriminator is the verb in the command and the line or control plane context where the list is applied. Another frequent trap is applying a network access method list intended for 802.1X dot1x work to VTY device administration, or the reverse. Device administration lists and network access lists share the AAA framework but serve different admission decisions. Naming the admission context first, device login versus user network access versus management operations, prevents list type swaps during timed questions

## How it works in practice

The hardening pattern creates named local fallback accounts, enables AAA, builds a RADIUS server group and binds VTY lines to the login method list with SSH only transport. The IOS XE fragments below show the migration order.

```text
CORE1(config)# username netops-admin privilege 15 secret 9 exampleStrongSecretValue
CORE1(config)# aaa new-model
CORE1(config)# radius server RAD1
CORE1(config-radius-server)# address ipv4 10.90.0.10 auth-port 1812
CORE1(config-radius-server)# key exampleRadiusKey
CORE1(config)# aaa group server radius RADGROUP
CORE1(config-sg-radius)# server name RAD1
CORE1(config)# aaa authentication login LOGIN-METHOD group RADGROUP local
CORE1(config)# line vty 0 4
CORE1(config-line)# transport input ssh
CORE1(config-line)# login authentication LOGIN-METHOD
CORE1(config-line)# exec-timeout 10 0
```

The fragments must be read in dependency order. Named local accounts exist before the method list references local fallback, so operators retain a survivable login path during AAA outages. The RADIUS server object and group define the primary identity source. The VTY block then applies SSH only transport and binds the login method list to the lines that auditors flagged. Production templates are validated in a lab device before estate rollout because one syntax error in the authentication statement would leave every VTY line referencing a method list that does not exist.

Verification uses three separate logins. A normal login proves RADIUS authentication and accounting records at the server. A simulated server outage in a window proves local fallback answers without a console visit. A wrong secret attempt proves that logging and failure handling behave as designed. The audit closes when telnet transport is absent from every VTY block, dormant accounts are removed and the method list order matches the written availability requirement. Each proof maps to one line the auditors originally flagged.

### Comparison

| Element | Controls | Auditor reading |
| --- | --- | --- |
| VTY line block | Transport allowed and login method bound | SSH only with a named method list |
| Local user record | Named fallback identity and privilege | Owner present, dormant account removed |
| Authentication method list | Ordered identity sources for login | Server group first, local only if fallback intended |
| Server group | Radius or TACACS+ servers with dead time behavior | Reachable servers and tested failover |

:::warning Common pitfalls
- Pointing VTY lines at AAA with no local fallback before testing named local accounts.
- Leaving transport input all on VTY lines while hardening passwords elsewhere.
- Defining a server group that no login method list references.
- Swapping device administration method lists with 802.1X network access lists.
- Keeping shared dormant accounts because removing them feels risky without an owner review.
:::

:::exam-lens Exam focus
- Configure VTY transport, timeout, access class and login binding in line blocks.
- Create named local users and place local fallback deliberately in method order.
- Build RADIUS or TACACS+ server groups and apply login authentication lists.
- Verify with normal login, server outage fallback and failed attempt records.
:::

:::predict SSH through the VTY times out on the remote AAA method, while console login with the named local account succeeds. What should be checked before changing fallback?
Verify server reachability, method-list semantics, and that the intended method list is bound to the VTY lines.
:::

## Case review and decision evidence

During a planned AAA server upgrade, SSH logins from the jump host fail, while console login with the named local account still works. The device log shows the configured remote method timing out, and the method list names local as a later method. A competing explanation is an invalid local password, but the console success disproves that for this account. Check server reachability, shared configuration, and timeout behavior from the device, then confirm the exact method list applied to the VTY lines. Fallback only occurs according to the configured method semantics; a server rejection is not equivalent to an unavailable server in every policy. A broad fallback can also unintentionally accept local credentials when remote authorization is expected. Keep a tested console path and a uniquely named emergency account with controlled custody. Verify login from an approved source, privilege assignment, and accounting records before declaring recovery. Change one AAA dependency at a time and preserve a rollback path. The evidence supports a remote service timeout, not a need to disable AAA globally or grant shared credentials.

The local console success establishes that a named local credential works, while the VTY timeout points to the remote method path. Confirm line binding and failure semantics before changing fallback policy.

## Summary

- Line blocks gate transport and bind the authentication method for each session type.
- Named local users provide accountable fallback identity on the device.
- AAA method lists order server groups and fallback sources explicitly.
- RADIUS and TACACS+ differ in transport, encryption scope and authorization granularity.
- Fallback order must match the stated availability requirement of the stem.
