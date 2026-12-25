---
id: ccna-l-5.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-5.5]
lang: en
title: "Configuration management with Ansible: inventory, playbooks and running commands"
summary: "How Ansible connects to network devices without agents, how the inventory, playbooks, modules and collections fit together, and how to run show and configuration commands safely at scale."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://docs.ansible.com/ansible/latest/network/getting_started/index.html
    title: "Network Getting Started (Ansible documentation)"
    checked: 2026-11-25
    expect: ["network"]
  - url: https://docs.ansible.com/ansible/latest/collections/cisco/ios/ios_command_module.html
    title: "cisco.ios.ios_command module (Ansible documentation)"
    checked: 2026-11-25
    expect: ["ios_command"]
  - url: https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html
    title: "How to build your inventory (Ansible documentation)"
    checked: 2026-11-25
    expect: ["inventory"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fleet-Wide Advisory Ticket: Auditing IOS XE Versions and Updating NTP Across 150 Switches
A security advisory requires checking software versions on 150 access switches and pushing a new NTP server (`10.0.0.10`) to every switch in the same week. Manual SSH would take days and invite typos. **Ansible** connects **agentlessly** over SSH from a single control node, executes idempotent YAML playbooks against a version-controlled inventory, and prints an auditable per-host recap for the change ticket.
:::

## Core Ansible architecture and Cisco IOS building blocks

- **Agentless & Push-based**: runs from a Linux/macOS **control node** and pushes tasks over **SSH** (`ansible.netcommon.network_cli`) or RESTCONF/NETCONF with **zero software installed on routers or switches**.
- **YAML & Idempotency**: human-readable YAML playbooks check live device state before changing anything; running a compliant playbook twice yields `changed=0`.

| Component | Exact Role | Cisco IOS XE Example |
|---|---|---|
| **Inventory** | Lists target hosts, groups, and connection vars (`ansible_host`, `ansible_network_os=cisco.ios.ios`, `ansible_connection=ansible.netcommon.network_cli`) | `inventory.ini` / `inventory.yml` (verify with `ansible-inventory --graph`) |
| **Playbook** | YAML file containing one or more **plays** mapping `hosts:` to ordered `tasks:` | `ntp.yml` |
| **Collection** | Namespaced bundle of vendor modules & plugins | `cisco.ios`, `ansible.netcommon` |
| **`cisco.ios.ios_command`** | Runs read-only **EXEC (`show`) commands** and captures `stdout_lines` via `register:` | `commands: show version \| include Version` |
| **`cisco.ios.ios_config`** | Applies **configuration lines idempotently** (only pushes missing lines; `save_when: modified` writes to NVRAM) | `lines: [ntp server 10.0.0.10]` |
| **`cisco.ios.ios_facts`** | Gathers structured JSON facts (OS version, serial, interfaces) | Software compliance audit |
| **Variables & Jinja2** | Per-host/group values (`group_vars`, `host_vars`, `{{ ntp_server }}`) and config templates | Regional NTP/VLAN templates |

Never put cleartext SSH passwords in `inventory.ini`; encrypt secrets in **Ansible Vault** (`ansible-vault encrypt group_vars/access_switches/vault.yml`) or pull from an enterprise secrets manager, and supply `--ask-vault-pass` or `--vault-password-file` at runtime.

### Inventory hierarchy, connection variables, and resource modules

In multi-site deployments, organize targets cleanly with hierarchical groups (`[access_switches]`, `[core_switches]`, `[campus:children]`) and separate shared settings into **`group_vars/`** (for example `ansible_network_os=cisco.ios.ios`, `ansible_connection=ansible.netcommon.network_cli`, `ansible_become=yes`, `ansible_become_method=enable`) while placing per-device management IPs (`ansible_host`) in **`host_vars/`**. Variable precedence ensures a specific `host_vars` setting overrides broader `group_vars` defaults cleanly.

Notice also how modern **`cisco.ios` resource modules** (such as `cisco.ios.ios_vlans` or `cisco.ios.ios_ntp_global`) complement line-based `ios_config`:
- **`cisco.ios.ios_command`**: read-only EXEC verification (`show version`, `show ntp status`), ideal for pre-checks and post-checks (`register: precheck`).
- **`cisco.ios.ios_config`**: pushes raw CLI blocks (`parents: interface Gi1/0/1`, `lines: ...`, `save_when: modified`) when no dedicated resource module exists.
- **`cisco.ios.ios_facts`**: pulls structured JSON (`gather_subset: min`) so tasks can branch with **`when: "'17.12' not in ansible_net_version"`** without fragile regex parsing.
- **Resource modules (`ios_vlans`, `ios_interfaces`)**: accept structured YAML dictionaries with declarative states (`merged`, `replaced`, `overridden`, `deleted`) for strict drift remediation.

## Interactive YAML code lab: fix `ntp.yml` so NTP is configured idempotently and saved

A teammate accidentally tried to push `ntp server 10.0.0.10` using `cisco.ios.ios_command` (which only runs EXEC `show` commands!). Fix `ntp.yml` below to use **`cisco.ios.ios_config`** with `lines:` and **`save_when: modified`**:

```oca-lab
{
  "id": "ccna-l-5-5-ansible-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "ntp.yml",
  "title": "Fix an Ansible Cisco IOS Playbook to Configure and Save NTP Safely",
  "prompt": "Update the second task in ntp.yml to use the cisco.ios.ios_config module with lines: and save_when: modified so NTP is configured idempotently and saved to startup-config.",
  "trademark": "Simulated Ansible YAML playbook exercise. Cisco and CCNA are registered trademarks of Cisco Systems, Inc. Ansible is a registered trademark of Red Hat, Inc. OpenCert Academy is not affiliated with either company.",
  "starter": "- name: Check version and set NTP\n  hosts: access_switches\n  gather_facts: false\n  tasks:\n    - name: Show version\n      cisco.ios.ios_command:\n        commands: show version | include Version\n      register: ver\n\n    - name: Set NTP server\n      cisco.ios.ios_command:\n        commands:\n          - ntp server 10.0.0.10",
  "hint": "Change the second task's module to cisco.ios.ios_config, change 'commands:' to 'lines:', and add 'save_when: modified' at the same indentation as 'lines:'.",
  "diagnostics": [
    { "match": "Set NTP server[\\s\\S]*cisco\\.ios\\.ios_command", "why": "ios_command only executes operational EXEC commands (like show version). Use cisco.ios.ios_config to push configuration lines idempotently." },
    { "match": "ios_config[\\s\\S]*commands:", "why": "cisco.ios.ios_config expects 'lines:' (not 'commands:') for configuration statements." }
  ],
  "tests": [
    {
      "name": "Uses cisco.ios.ios_config with lines and save_when: modified",
      "mustMatch": "cisco\\.ios\\.ios_config[\\s\\S]*lines:[\\s\\S]*ntp server 10\\.0\\.0\\.10[\\s\\S]*save_when:\\s*modified",
      "okMsg": "Playbook cleanly uses cisco.ios.ios_config with idempotent lines and save_when: modified to persist changes to NVRAM.",
      "failMsg": "Switch the Set NTP server task to cisco.ios.ios_config with lines: and save_when: modified."
    }
  ]
}
```

## Safe rollout workflow: `--limit`, `--check --diff`, and reading the recap

```text
# 1. Dry-run preview on ONE pilot switch first (no live changes)
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001 --check --diff

# 2. Apply to ONE pilot switch and verify via SSH
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001

# 3. Roll out to all 150 switches
ansible-playbook -i inventory.ini ntp.yml

# Quick one-off ad-hoc read check without writing a playbook
ansible access_switches -i inventory.ini -m cisco.ios.ios_command -a "commands='show clock'"
```

Read the final Ansible **PLAY RECAP** carefully for change-ticket evidence:
- **`ok`**: tasks ran cleanly.
- **`changed`**: device running-config was updated (`changed=0` on a second run proves **idempotency**).
- **`unreachable`**: SSH/network/auth failure connecting to the switch (check `ansible_host` IP, firewall TCP 22, DNS, or Vault credentials).
- **`failed`**: SSH connected, yet the switch rejected a command or task syntax failed (for instance, invalid IOS command or missing `enable` privilege escalation).

### Change-window canary rollout (`--limit`, `--check --diff`, and `serial`)

Never fire an untested configuration playbook simultaneously across all 150 switches. Combine three safety controls in production:
1. Run **`--limit sw-store-001 --check --diff`** first to inspect the exact proposed configuration diff on one canary switch without altering live state.
2. Execute live on that single canary (`--limit sw-store-001`), verify `show ntp status` and `show running-config` via SSH, and inspect `changed` vs `ok`.
3. Add **`serial: 10`** (or `serial: ["1", "10", "50"]`) inside the play header so Ansible rolls out in rolling waves and stops automatically on the first failure (`any_errors_fatal: true`) before touching the remaining fleet.

### Exam-option differentiation: Ansible architecture and module choice

- **Agentless vs agent-based**: Ansible requires **zero client agents** on Catalyst switches; it pushes tasks over SSH (`network_cli`) or RESTCONF/NETCONF from a control node.
- **Run `show` command vs push config lines**: **`cisco.ios.ios_command`** (`commands:`) for EXEC `show` output; **`cisco.ios.ios_config`** (`lines:` + `save_when: modified`) for configuration changes.
- **Recap diagnosis**: **`unreachable`** = transport/SSH/auth failure before running tasks; **`failed`** = SSH succeeded, task execution or IOS syntax failed.

## Operational safeguards: timeouts, post-change assertions, and Git workflow

Scaling Ansible from a 3-switch lab to 150 production switches requires tuning connection timers and embedding automated post-checks inside the playbook itself:
- **Preventing false timeouts on slow EXEC outputs**: set `ansible_connect_timeout: 30` and `ansible_command_timeout: 60` inside `group_vars/access_switches.yml` so large `show running-config` diffs or NVRAM `write memory` saves on busy switches never abort prematurely.
- **Built-in post-check verification with `register:` and `assert:`**: instead of assuming `ntp server 10.0.0.10` actually synchronized the switch clock, append a follow-up `cisco.ios.ios_command` task running `show ntp status`, capture its text with `register: ntp_out`, and run `ansible.builtin.assert` (`that: "'Clock is synchronized' in ntp_out.stdout[0]"`) or `wait_for:` conditions so Ansible flags any switch unreachable to the NTP server immediately in `PLAY RECAP`.
- **Controlling blast radius and peer review**: keep `inventory.ini`, `group_vars/`, and `ntp.yml` in a **Git repository** protected by pull-request approvals, require **`ansible-lint`** syntax checks in CI, run `--check --diff` against `--limit sw-store-001` before the change window, and inspect `changed=0` on a follow-up compliance run to verify true fleet convergence. If a batch job must recover gracefully when one task fails mid-play, wrap risky configuration steps inside an Ansible **`block:` / `rescue:`** structure so the `rescue:` section automatically restores the pre-change NTP state and archives the failure output for the change ticket.

:::predict Predict before checking: what does `unreachable=1` vs `failed=1` in an Ansible recap tell you?
**`unreachable=1`** means the control node could not establish an SSH/transport session to the device (wrong `ansible_host`, TCP 22 blocked, DNS failure, or bad SSH key/password). **`failed=1`** means Ansible connected cleanly, yet a task errored on the switch (such as invalid IOS syntax or wrong `ansible_network_os`).
:::

:::warning Common Ansible network automation pitfalls
- **Using `cisco.ios.ios_command` to push config changes**: `ios_command` runs in EXEC mode; always use `cisco.ios.ios_config` (or Cisco resource modules) for configuration changes.
- **Pushing an untested playbook to all 150 switches at once**: always dry-run with **`--limit <one-host> --check --diff`** first.
- **Storing plaintext SSH passwords inside `inventory.ini` in Git**: encrypt with **Ansible Vault** or external secrets management.
- **Forgetting `save_when: modified`**: updates `running-config` only, so all 150 switches lose the new NTP server after the next power outage.
- **Misconfiguring `ansible_network_os` or `ansible_connection`**: omitting `ansible.netcommon.network_cli` makes Ansible try running Python directly on the switch instead of over network CLI.
:::

:::exam-lens CCNA 200-301 v2.0 objective 5.5 Ansible checklist
- Explain Ansible's **agentless**, SSH **push** architecture, YAML syntax, and **idempotency**.
- Identify the roles of inventory (`ansible_network_os`, `ansible_connection`), playbooks, tasks, collections (`cisco.ios`), variables/Jinja2, and Vault.
- Differentiate `cisco.ios.ios_command` (EXEC `show`), `cisco.ios.ios_config` (configuration + `save_when: modified`), and `cisco.ios.ios_facts`, plus safe rollout flags (`--limit`, `--check`, `--diff`) and `ok`/`changed`/`unreachable`/`failed` recaps.
:::
