---
id: linux-l-3.2b
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-3.2]
lang: en
title: "Advanced firewalls: change windows, zones, and verification"
summary: "Run a safe firewall change window with firewalld zones, rich rules, runtime and permanent separation, and neighbour verification."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/iptables.8.html
    title: "iptables manual page (man7.org)"
    checked: 2026-12-09
    expect: ["iptables"]
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html
    title: "firewall-cmd manual (firewalld)"
    checked: 2026-12-12
    expect: ["--permanent"]
  - url: https://firewalld.org/documentation/man-pages/firewall-cmd.html#options-to-adapt-and-query-zones
    title: "Firewalld runtime and permanent command reference"
    checked: 2026-12-23
    expect:
      - "list-rich-rules"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Find permanent and runtime firewall drift before reload
The quarterly firewall change window allows only thirty minutes, and the last window caused an outage when a runtime rule was applied but never saved, then lost at the following reload. This ticket is the rehearsed plan: identify the host zone bindings, add a source restricted permanent rule for the new monitoring port, reload, prove the rule in firewall-cmd and nft output, and test from both an allowed and a denied network. The plan also covers rollback by listing the exact delete commands and the runtime to permanent decision point, so a second administrator can execute or revert the change without guessing.
:::

## Active zones, reload impact and change rollback

### Zones and firewall ownership

**Zone binding**: firewalld binds interfaces and source subnets to zones, and the most specific match wins for incoming traffic. The public zone in this ticket serves the production interface, while a trusted or internal zone must never be assigned to that interface by mistake. Print zone bindings with get-active-zones first.

**Default target**: Zone targets decide the fate of unmatched traffic, commonly reject for incoming interfaces, and rich rule targets override per rule. Knowing the default target predicts whether denied sources see a refusal or a silent drop timeout. State the zone target in the change plan.

**Change sequencing**: The safe sequence is inspect, add permanent, reload, list, test from allowed and denied sources, then document. Adding runtime first and testing creates confidence that evaporates at reload if the permanent copy was forgotten. Permanent first, reload second, test third.

| Step | Check | Evidence |
|---|---|---|
| Inspect | get-active-zones | Interface in correct zone |
| Apply | permanent rich rule plus reload | Rule listed in zone |
| Prove optimistically | Test from allowed source | Connection succeeds |
| Prove negatively | Test from denied source | Refused or timeout per target |

### Runtime and permanent views

**Rollback commands**: Removing a rich rule uses the same identifying text with --remove-rich-rule and --permanent, followed by reload and a repeat listing. Rehearsing rollback text in the ticket prevents a hurried operator inventing a broader delete during an incident. Write the remove command before applying.

**Backend verification**: nft list ruleset shows the kernel ruleset created through firewalld, proving the front end translated correctly. A mismatch between firewall-cmd output and nft output means another tool also manages tables on the host, which must be resolved before proceeding. Cross check firewalld with nft output.

**Logging denied traffic**: Rich rules can log rejected packets at a chosen level, which helps prove denied tests in the journal without flooding logs. Logging decisions belong in the change plan because rate limited logging is a production consideration, not an afterthought. Log denies sparingly and review counts.

## Review both rule views before the scheduled reload

Inspect active zones, apply the permanent source restricted rule, reload, list rich rules, and test the service port. The test runs from the allowed monitoring network in the real window.

```bash
firewall-cmd --get-active-zones
sudo firewall-cmd --permanent --zone=public --add-rich-rule='rule family="ipv4" source address="198.51.100.0/24" port protocol="tcp" port="9100" accept'
sudo firewall-cmd --reload
firewall-cmd --zone=public --list-rich-rules
curl -sS -m 5 -o /dev/null -w '%{http_code}\n' http://192.0.2.20:9100/metrics
```

get-active-zones proves the production interface sits in the intended zone before any rule is written, because a perfect rule in the wrong zone protects nothing. The permanent rich rule accepts TCP 9100 only from the monitoring source network, and reload moves permanent rules into the runtime set in one controlled step. Listing rich rules then confirms the source restriction survived translation, and nft output in the full procedure cross checks the kernel result. The curl test from the allowed network proves both the service listener and the path, while a parallel test from a denied network must fail according to the zone target, giving negative evidence that the restriction works. Rollback is the mirror image: remove the identical rich rule permanently, reload, list again, and retest from the allowed source to prove the opening is gone. Writing both directions into the ticket before the window starts is the habit this lesson teaches. Exam scenarios in this area reward source restricted permanent rules over broad runtime openings, and they punish selecting the trusted zone for a production interface or testing only from localhost, where loopback traffic never traverses the input rules being changed.

### Identify existing drift before activating a rule

The firewalld manual distinguishes the active configuration from the configuration read with `--permanent`. In a firewall change window, first list the exact zone bindings and the two rich-rule sets. Save both outputs along with the time and firewall manager version before editing either. The simulation shows a staged IPv4 allow rule that is absent from the current runtime view.

```console
$ firewall-cmd --zone=public --list-rich-rules
$ firewall-cmd --permanent --zone=public --list-rich-rules
```

An unrelated runtime-only rich rule can also be present before reload. Identify its owner before deciding whether it belongs in the durable rules or should expire. A reload will reconstruct the runtime rules from permanent configuration. Saving the entire runtime configuration blindly could preserve an expired incident exception. Reconcile only the differences that are part of the approved change, and confirm the permanent configuration before triggering a reload.

After the reload, initiate new test connections. A connection created before the rule change can be retained by stateful filtering and does not reliably demonstrate the new admission behavior. Use the same application request for the allowed and denied clients, and compare what the endpoint received with the expected policy. Record DNS and IP-family choices so the probes exercise the intended address and rule. Verify the actual response code from the metrics endpoint, and distinguish a refused or timed-out connection from an HTTP denial by the service itself.

The rollback should name the existing rule precisely and remove only that authorized change. If the original configuration had an unrelated temporary exception, rehearse whether it must be restored separately. Finish by comparing both configured views to the approved pre-change baseline and by retesting the management connection through its alternate access path. In the evidence, distinguish an empty runtime rich-rule list from an inactive firewall. Other rules or default policy can still apply when the list is empty.

```oca-lab
{
  "id": "linuxplus-3-2b-policy-check",
  "type": "terminal",
  "cwd": "/home/learner",
  "title": "Compare the rich rules before reload",
  "prompt": "Read-only terminal simulation. The permanent declaration is staged and has not been loaded.",
  "promptText": "[learner@policy-check ~]$",
  "hostTitle": "learner@policy-check:~",
  "envBadge": "Simulation",
  "welcome": "Read-only terminal simulation. The permanent declaration is staged and has not been loaded.",
  "commands": {
    "firewall-cmd --zone=public --list-rich-rules": "",
    "firewall-cmd --permanent --zone=public --list-rich-rules": "rule family=\"ipv4\" source address=\"198.51.100.0/24\" port port=\"9100\" protocol=\"tcp\" accept"
  },
  "tasks": [
    {
      "id": "check-1",
      "prompt": "Read the live public zone rich rules.",
      "hint": "Run the first command above.",
      "accept": [
        "^firewall\\-cmd\\s+\\-\\-zone=public\\s+\\-\\-list\\-rich\\-rules$"
      ]
    },
    {
      "id": "check-2",
      "prompt": "Read the saved public zone rich rules.",
      "hint": "Use the same query with --permanent.",
      "accept": [
        "^firewall\\-cmd\\s+\\-\\-permanent\\s+\\-\\-zone=public\\s+\\-\\-list\\-rich\\-rules$"
      ]
    }
  ]
}
```

## Stale connections and incomplete rollback checks

- **Applying rules to the wrong zone.** Check get-active-zones and the interface binding first.
- **Testing only from allowed sources.** Denied source tests prove the restriction actually works.
- **Runtime only changes in a change window.** Permanent plus reload is the auditable sequence.
- **No written rollback.** Mirror commands belong in the plan before execution.
- **Testing from localhost.** Loopback does not prove input firewall behaviour for network clients.

:::exam-lens Interpret zone bindings and rich rule differences
Reconcile active and saved firewall state before a reload. Verify policy with new connections and a rollback scoped to the specific change.
:::

## Record what reload will remove

- Zone binding: Print zone bindings with get-active-zones first.
- Default target: State the zone target in the change plan.
- Change sequencing: Permanent first, reload second, test third.
- Rollback commands: Write the remove command before applying.
- Backend verification: Cross check firewalld with nft output.
