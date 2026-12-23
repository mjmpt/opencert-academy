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

Never put cleartext SSH passwords in `inventory.ini`; encrypt secrets in **Ansible Vault** or pull from an enterprise secrets manager.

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
- **`changed`**: device running-config was updated (`changed=0` on a second run proves idempotency).
- **`unreachable`**: SSH/network/auth failure connecting to the switch (check IP, firewall TCP 22, credentials).
- **`failed`**: SSH connected, yet the switch rejected a command or task syntax failed.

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
