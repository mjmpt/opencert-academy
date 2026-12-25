---
id: ccna-l-4.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.1]
lang: en
title: "Device management access: local users and AAA with TACACS+ and RADIUS"
summary: "Securing device logins with local accounts and SSH, centralizing them with AAA, choosing TACACS+ or RADIUS, and keeping a working login when the central server is down."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.rfc-editor.org/rfc/rfc8907
    title: "RFC 8907, The TACACS+ Protocol (IETF)"
    checked: 2026-11-25
    expect: ["TACACS+"]
  - url: https://www.rfc-editor.org/rfc/rfc2865
    title: "RFC 2865, Remote Authentication Dial In User Service (RADIUS) (IETF)"
    checked: 2026-11-25
    expect: ["RADIUS"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, The Secure Shell (SSH) Transport Layer Protocol (IETF)"
    checked: 2026-11-25
    expect: ["SSH"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Security Hardening Ticket: Replacing a Shared `admin` Password Across 120 Devices
Six engineers share one local `admin` login across 120 routers and switches; when one leaves, rotating 120 boxes manually is slow and audit logs cannot identify who ran which command. Security mandates individual accounts, **per-command authorization and logging**, SSHv2-only management, and guaranteed local break-glass access if the central AAA server goes down.
:::

## Hardening local fallback accounts and SSHv2 first

Before enabling centralized AAA, configure a resilient local break-glass user and disable cleartext Telnet on every device:

```text
hostname core-sw1
ip domain name corp.example
username netops privilege 15 algorithm-type scrypt secret <strong-secret>
crypto key generate rsa modulus 3072
ip ssh version 2
login block-for 120 attempts 3 within 60
line vty 0 15
 login local
 transport input ssh
 exec-timeout 10 0
```

- Always use **`secret`** (hashed, e.g., Type 9 `scrypt` or Type 8 `pbkdf2`) rather than reversible `password`. Legacy `service password-encryption` applies only weak Vigenere Type 7 obfuscation that can be reversed in milliseconds, so never rely on it for real credentials.
- SSHv2 requires a non-default **hostname**, **IP domain name**, and **RSA key pair** (`>= 2048`/`3072` bits). Generating keys smaller than 2048 bits either fails modern security baselines or leaves IOS XE pinned to deprecated SSHv1.
- **`transport input ssh`** disables cleartext Telnet; **`exec-timeout 10 0`** terminates idle sessions after 10 minutes; privilege levels run `0..15` (`1` = user EXEC, `15` = full privileged EXEC, `0` = minimal `logout`/`enable` only).
- **`login block-for 120 attempts 3 within 60`** activates IOS quiet mode for 120 seconds when 3 failed logins occur inside 60 seconds, slowing brute-force SSH guessing while `login on-failure log` records offending source IPs to syslog.

### Management-plane hardening and VTY access controls

Pair SSHv2 and local fallback accounts with strict VTY perimeter filtering so unauthorized hosts cannot even reach the SSH prompt. Apply a standard or extended ACL via **`access-class <name-or-number> in`** on `line vty 0 15` (never `ip access-group`, which only works on Layer 3 interfaces) and bind **`ip ssh source-interface Loopback0`** if devices initiate outbound SSH or SCP transfers across redundant links. Verify active management sessions and user privilege levels anytime with **`show users`** and **`show privilege`**.

## AAA pillars and TACACS+ vs RADIUS comparison

- **Authentication**: proves *who you are* (identity verification).
- **Authorization**: enforces *what you are permitted to execute* (privilege level, individual CLI commands).
- **Accounting**: records *what you actually did* (audit trail of sessions and commands with user + timestamp).

| Feature | TACACS+ (RFC 8907) | RADIUS (RFC 2865) |
|---|---|---|
| **Transport & Ports** | **TCP port `49`** | **UDP ports `1812` (auth) / `1813` (acct)** (legacy `1645/1646`) |
| **Packet Encryption** | **Entire packet body encrypted** | **Only the password field** inside Access-Request is encrypted |
| **AAA Separation** | **Strict separation** of A, A, and A; supports **per-command authorization & accounting** | **Combines Authentication + Authorization** in one Access-Accept reply |
| **Primary Enterprise Use** | **Network device administration** (SSH CLI logins to routers/switches) | **Network access** (802.1X wired/Wi-Fi, VPN, dial-in) |

Because Security requires **per-command authorization and command accounting**, **TACACS+** is the clear architectural choice. Notice how the two protocols diverge under failure and audit scrutiny: TACACS+ rides on connection-oriented TCP 49 and encrypts every attribute-value pair inside the payload, allowing Cisco ISE or another TACACS+ daemon to approve `show running-config` for a junior operator while rejecting `configure terminal` or `reload`. RADIUS runs over stateless UDP 1812/1813 and returns authorization attributes (such as dynamic VLAN IDs or downloadable ACLs) inside the single `Access-Accept` message, making it ideal for 802.1X switchport authentication, wireless WPA2/WPA3-Enterprise, and remote-access VPN tunnels rather than granular IOS CLI command control.

Always match the shared `key <shared-secret>` character-for-character on both the IOS XE switch and the TACACS+ server, and configure **`ip tacacs source-interface Loopback0`** (or the equivalent dedicated management SVI). If the switch has multiple routed uplinks and sends TACACS+ requests from a rotating physical interface IP instead of a stable loopback, the AAA server rejects the unknown NAS IP immediately even when credentials are valid.

## Method lists and the critical AAA fallback rule

```text
aaa new-model
tacacs server ISE1
 address ipv4 10.0.0.60
 key <shared-secret>
tacacs server ISE2
 address ipv4 10.0.1.60
 key <shared-secret>
aaa group server tacacs+ ADMIN-AAA
 server name ISE1
 server name ISE2
 ip tacacs source-interface Loopback0

aaa authentication login default group ADMIN-AAA local
aaa authorization exec default group ADMIN-AAA local
aaa authorization commands 15 default group ADMIN-AAA local
aaa accounting exec default start-stop group ADMIN-AAA
aaa accounting commands 15 default start-stop group ADMIN-AAA

! Keep physical console on local authentication to prevent AAA lockout
aaa authentication login CONSOLE local
line con 0
 login authentication CONSOLE
```

**High-frequency exam rule for `group ADMIN-AAA local`**:
- IOS tries `ADMIN-AAA` first (`ISE1`, then `ISE2`).
- It falls back to **`local` ONLY IF NO SERVER RESPONDS** (servers unreachable, TCP 49 blocked by an ACL/firewall, or both hosts timed out).
- If `ISE1` **responds with a Rejection** (bad password, locked account, or disabled user), IOS **STOPS and DENIES login immediately** without checking `local`, preventing attackers or terminated staff from bypassing a revoked central account.
- If you misconfigure a shared key mismatch or point `ADMIN-AAA` to the wrong NAS source IP, check **`show aaa servers`**: rising `timeouts` point to network/firewall/port reachability issues on TCP 49, whereas rising `fail` or `unexpected` counters point to invalid credentials or shared-secret mismatches.

## Change-window precautions and lockout recovery

Enabling `aaa new-model` changes login behavior immediately for every VTY and console line, so follow a strict four-step safety sequence during production maintenance:
1. Confirm a working privilege 15 **`username ... algorithm-type scrypt secret ...`** account exists before typing `aaa new-model`.
2. Open **two concurrent SSH sessions** (plus console access if on-site) and keep the second session logged in at `#` EXEC mode as a live rollback safety net.
3. Explicitly bind `line con 0` to a local console method list (`aaa authentication login CONSOLE local`) so a broken TACACS+ policy never locks out physical console recovery.
4. Validate `test aaa group ADMIN-AAA <user> <pass> new-code` and open a **third test SSH window** to verify real interactive login and privilege 15 authorization before closing your backup session.

### Exam-option differentiation: AAA methods, protocols, and fallback triggers

- **Requirement asks for per-command CLI authorization and encrypted protocol body**: choose **TACACS+** (`TCP 49`), not RADIUS (`UDP 1812/1813`).
- **Requirement asks for 802.1X wired/wireless network access control or VPN authentication**: choose **RADIUS** (`UDP 1812/1813`).
- **Method list `group ADMIN-AAA local` with reachable ISE returning Reject**: login **fails** (no local fallback); local fallback triggers **only** when every server in `ADMIN-AAA` is unreachable or times out.
- **Need local console protection after `aaa new-model`**: apply a named method list (`login authentication CONSOLE`) on `line con 0` rather than relying on the `default` group list.

## Interactive Cisco IOS XE CLI console: verify SSHv2 and test TACACS+ AAA on `core-sw1#`

Always keep a second privileged SSH session open while testing AAA changes. Run verification commands directly on `core-sw1#`:

```oca-lab
{
  "id": "ccna-l-4-1-aaa-cli",
  "type": "terminal",
  "title": "Verify SSHv2 Hardening and TACACS+ AAA Reachability on core-sw1",
  "prompt": "core-sw1#",
  "welcome": "Catalyst 9500 IOS XE Switch core-sw1 (lab console)\nTicket: Verify SSHv2 status, TACACS+ server group ADMIN-AAA health, and test authentication.\nTry real IOS XE commands: show ip ssh, show aaa servers, test aaa group ADMIN-AAA netops labpass new-code",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show ip ssh": "SSH Enabled - version 2.0\nAuthentication methods:publickey,keyboard-interactive,password\nAuthentication timeout: 120 secs; Authentication retries: 3\nMinimum expected Diffie Hellman key size : 2048 bits",
    "show aaa servers": "TACACS+: id 1, priority 1, host 10.0.0.60, auth-port 49, acct-port 49\n         State: current UP, duration 4120s, previous duration 0s\n         Authen: request 42, timeouts 0, fail 1, unexpected 0\nTACACS+: id 2, priority 2, host 10.0.1.60, auth-port 49, acct-port 49\n         State: current UP, duration 4120s, previous duration 0s",
    "test aaa group ADMIN-AAA netops labpass new-code": "User was successfully authenticated."
  },
  "tasks": [
    {
      "prompt": "Confirm SSH version 2.0 is active with show ip ssh",
      "accept": ["^show\\s+ip\\s+ssh$"],
      "hint": "Run: show ip ssh",
      "success": "Verified SSH Enabled - version 2.0 with >=2048-bit DH key minimum."
    },
    {
      "prompt": "Check TACACS+ server states and TCP 49 counters with show aaa servers",
      "accept": ["^show\\s+aaa\\s+servers$"],
      "hint": "Run: show aaa servers",
      "success": "Confirmed both ISE1 (10.0.0.60) and ISE2 (10.0.1.60) are UP on TACACS+ port 49 with 0 timeouts."
    },
    {
      "prompt": "Run a live authentication probe against ADMIN-AAA using test aaa group ADMIN-AAA netops labpass new-code",
      "accept": ["^test\\s+aaa\\s+group\\s+ADMIN-AAA\\s+\\S+\\s+\\S+\\s+new-code$"],
      "hint": "Run: test aaa group ADMIN-AAA netops labpass new-code",
      "success": "Received 'User was successfully authenticated.' from ADMIN-AAA before closing your backup SSH session."
    }
  ]
}
```

The switch has `aaa authentication login default group ADMIN-AAA local`. The engineer types username `netops` and the valid local password; `ISE1` is online and does not recognize `netops`, returning an explicit **Reject**.

:::predict Predict before checking: what happens when a fired engineer enters the local emergency `netops` password while `ISE1` is online?
Login **FAILS**. Because `ISE1` answered with a rejection, IOS XE does **not** fall back to `local`. Local fallback triggers **only** when every TACACS+ server in `ADMIN-AAA` times out / is unreachable.
:::

:::warning Common AAA and management access pitfalls on CCNA 200-301 v2.0
- **Confusing TACACS+ and RADIUS ports & encryption**: TACACS+ = **TCP 49**, encrypts **entire body**, best for **device admin** (per-command authorization); RADIUS = **UDP 1812/1813**, encrypts **password only**, best for **network access (802.1X/Wi-Fi/VPN)**.
- **Thinking `group ADMIN-AAA local` falls back on a wrong password**: fallback triggers **only** when the AAA server is unreachable / does not reply.
- **Enabling `aaa new-model` without configuring a local fallback user or named console list**: risks immediate lockout from VTY and console lines.
- **Leaving `transport input telnet ssh` on VTY lines**: permits cleartext credential capture; enforce `transport input ssh` only.
- **Using `username ... password` instead of `secret`**: stores weak obfuscated/cleartext credentials instead of strong cryptographic hashes.
:::

:::exam-lens CCNA 200-301 v2.0 objective 4.1 AAA & SSH checklist
- Configure SSHv2 (`hostname`, `ip domain name`, `crypto key generate rsa`, `ip ssh version 2`, `transport input ssh`, `exec-timeout`, `login block-for`) and hashed `secret` accounts.
- Distinguish Authentication, Authorization, and Accounting, and compare TACACS+ (TCP 49, full-body encryption, separate AAA, per-command control) vs RADIUS (UDP 1812/1813, password-only encryption, combined AuthN+AuthZ).
- Trace AAA method-list fallback (`group NAME local`), configure TACACS+/RADIUS server groups, and verify via `test aaa group` and `show aaa servers`.
:::
