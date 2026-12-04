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

## Scenario

A security advisory affects a range of switch software versions. The network team must find out which of its 150 access switches run an affected version, and the same week the security team wants a new NTP server set on all of them. By hand, logging in to each switch would take two engineers two days and would almost certainly miss a few. The team lead asks you to do both tasks with Ansible, test on one switch first, and attach the results to the change ticket.

## What you need to know

### How Ansible works

- **Agentless.** Ansible runs on a **control node**, such as a Linux server or an engineer's workstation, and connects to network devices over **SSH** or device APIs. Nothing is installed on the switches.
- **Push model.** The control node pushes commands and configuration when you run a playbook.
- **YAML.** Playbooks and inventories are written in YAML, which is readable and fits in version control.
- **Idempotent where modules support it.** A configuration module checks the current state first and changes only what differs, so running a playbook twice gives the same result.

### Building blocks

| Item | Purpose | Example |
|---|---|---|
| **Inventory** | Which devices exist, in which groups, with which connection settings | `access_switches` group with 150 hosts |
| **Playbook** | A YAML file of plays; each play targets hosts and lists tasks | `ntp.yml` |
| **Task** | One step that calls a module | "Show version" |
| **Module** | The code that does the work | `cisco.ios.ios_command`, `cisco.ios.ios_config` |
| **Collection** | A package of modules and plugins for a platform | `cisco.ios`, `ansible.netcommon` |
| **Variables** | Values that change per host or group | `ansible_host`, NTP server address |

### Connection settings for IOS devices

Network devices usually use the `ansible.netcommon.network_cli` connection, which opens an SSH session and runs CLI commands. The inventory tells Ansible the platform with `ansible_network_os`, so it uses the right prompts and parsing.

### Modules you need for CCNA

| Module | What it does |
|---|---|
| `cisco.ios.ios_command` | Runs EXEC commands, such as show commands, and returns the output |
| `cisco.ios.ios_config` | Applies configuration lines, comparing them with the running configuration |
| `cisco.ios.ios_facts` | Collects structured facts such as version, model and interfaces |

`ios_command` does not change configuration. `ios_config` does, and it only sends lines that are missing.

### Variables and templates

Real networks are not identical. Store sites have different VLAN IDs, management addresses and NTP servers by region. Ansible handles this with variables. A value can be set for a group in the inventory, for one host, or in separate `group_vars` and `host_vars` files, and tasks refer to it with double curly braces, for example `ntp server {{ ntp_server }}`. The same playbook then produces the right configuration for each site. For larger blocks of configuration, teams use templates written in Jinja2, which combine fixed text with variables and simple loops.

### Reading the run summary

At the end of every run Ansible prints a recap line per host with counts such as ok, changed, unreachable and failed. Unreachable usually means an SSH or network problem, such as a wrong address or a blocked port. Failed means Ansible connected but a task did not succeed, for example a command the device rejected. The team keeps the recap in the change ticket as evidence of which devices changed and which need follow-up.

## How it works in practice

### The inventory

```text
[access_switches]
sw-store-001 ansible_host=10.10.1.11
sw-store-002 ansible_host=10.10.2.11

[access_switches:vars]
ansible_network_os=cisco.ios.ios
ansible_connection=ansible.netcommon.network_cli
ansible_user=automation
```

The real file lists all 150 switches. The password is not in the inventory. It comes from Ansible Vault or a secrets manager. `ansible-inventory -i inventory.ini --graph` shows the groups and hosts, which is a quick check before running anything.

### The playbook

```text
- name: Check version and set NTP
  hosts: access_switches
  gather_facts: false
  tasks:
    - name: Show version
      cisco.ios.ios_command:
        commands: show version | include Version
      register: ver

    - name: Print version
      ansible.builtin.debug:
        var: ver.stdout_lines

    - name: Set NTP server
      cisco.ios.ios_config:
        lines:
          - ntp server 10.0.0.10
        save_when: modified
```

- `register` stores the command output in a variable.
- `debug` prints it, so the run log shows every switch's version.
- `save_when: modified` saves the running configuration only when the task changed something.

### Running it safely

```text
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001 --check --diff
ansible-playbook -i inventory.ini ntp.yml --limit sw-store-001
ansible-playbook -i inventory.ini ntp.yml
```

1. **Check mode** with `--check --diff` on one switch shows what would change, without changing it, where the module supports check mode.
2. A real run on one switch confirms the result. The engineer logs in and runs `show running-config | include ntp`.
3. The full run covers all switches. The output summary lists `ok`, `changed` and `failed` per host.

Running the playbook again reports `changed=0` for the NTP task on every switch, which shows idempotency.

### Ad hoc commands

For a quick one-off check, an ad hoc command avoids writing a playbook:

```text
ansible access_switches -i inventory.ini -m cisco.ios.ios_command -a "commands='show clock'"
```

### Good practice

Keep inventories and playbooks in Git, review changes like code, store credentials in Ansible Vault or a secrets manager, use a dedicated automation account with only the privileges it needs, and always test on a lab device or one production device first.

## Common pitfalls

- **Using `ios_command` to change configuration.** Use `ios_config` or a resource module for configuration.
- **Storing passwords in the inventory in plain text.** Use Vault or a secrets manager.
- **Running against all devices first.** Use `--limit` and check mode to test on one device.
- **Wrong `ansible_network_os` or connection type**, which makes tasks fail at login or parsing.
- **Forgetting to save.** Changes applied to running-config are lost at reload unless saved.

## Exam focus

- Explain that Ansible is agentless and uses SSH for network devices.
- Identify the roles of inventory, playbook, task, module and collection.
- Use `ios_command` for show commands and `ios_config` for configuration.
- Read a simple playbook and predict what it does.
- Describe safe practices: check mode, limiting hosts, version control and protected credentials.

## Summary

- Ansible runs from a control node and pushes to devices over SSH, with no agent on the device.
- The inventory lists devices and connection variables; playbooks list tasks that call modules.
- `ios_command` runs EXEC commands; `ios_config` applies configuration idempotently.
- Check mode, `--limit` and one-device tests reduce the risk of mass mistakes.
- Playbooks in version control give review and history for every automated change.
