---
id: linux-l-4.1
exam: linuxplus
exam_version: "exam objectives document version 5.0 (an earlier copy on the same file host is version 3.0); exam launched July 15, 2025"
objective_ids: [lx-4.1]
lang: en
title: "Automation and orchestration concepts"
summary: "Explain automation versus orchestration, configuration management, idempotency, and scheduled execution with cron and timers."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man1/crontab.1.html
    title: "crontab manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crontab", "install"]
  - url: https://man7.org/linux/man-pages/man5/crontab.5.html
    title: "crontab file manual page (man7.org)"
    checked: 2026-12-09
    expect: ["crontab", "command"]
  - url: https://man7.org/linux/man-pages/man1/systemctl.1.html
    title: "systemctl manual page (man7.org)"
    checked: 2026-12-09
    expect: ["systemctl", "unit"]
  - url: https://docs.ansible.com/projects/ansible-core/2.19/collections/ansible/builtin/dnf_module.html
    title: "Ansible Core 2.19 DNF module reference"
    checked: 2026-12-23
    expect:
      - "Can run in check_mode and return changed status prediction"
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Forty patch targets need consistent outcomes
The operations team spends Monday mornings manually patching forty servers with slightly different command sequences, and two hosts were missed last week while one received a half applied change. The automation ticket asks for the concepts behind fixing this properly: repeatable playbooks or scripts, idempotent operations that are safe to rerun, orchestration across a fleet, and scheduling with cron or systemd timers where appropriate. The team lead wants the vocabulary straight before anyone buys tooling, including when a simple script is enough and when a configuration management system earns its place.
:::

## Idempotence, inventory and orchestration

### Automation, tooling and scheduling

**Automation versus orchestration**: Automation performs a defined task without human steps, such as a script that rotates logs, while orchestration coordinates many automated tasks across systems in order and with dependencies. Patching one host is automation, sequencing patch, reboot, and verification across forty hosts is orchestration. Automation does one task, orchestration coordinates many.

**Idempotency**: An idempotent operation produces the same desired end state whether it runs once or many times, such as ensuring a package is present rather than appending duplicate lines. Non idempotent scripts break on rerun after partial failure, which is exactly what manual Mondays produced. Design steps that are safe to rerun.

**Configuration management**: Tools such as Ansible, Puppet, and Chef encode desired state for packages, files, users, and services, then converge hosts toward it. The model is declarative: state the desired end condition and let the tool choose operations and report drift. Declarative desired state beats imperative repeats.

| Pattern | Example | Failure prevented |
|---|---|---|
| Idempotent script | Ensure package present | Duplicate lines on rerun |
| Cron job | Nightly log rotation | Forgotten manual task |
| Systemd timer | Weekly report generation | Minimal environment guessing |
| Fleet playbook | Patch and verify forty hosts | Missed or partial hosts |

### Repeatable fleet execution

**Scheduling**: Cron runs commands on a time schedule with five fields in user crontabs, while systemd timers offer calendar schedules, dependencies, and journal logging for service style jobs. The environment of a scheduled job is minimal, so absolute paths and explicit settings are required. Use absolute paths in scheduled jobs.

**Infrastructure as code**: Treating server definitions as version controlled code makes changes reviewable, testable, and reproducible across environments. The same pull request discipline used for applications then protects fleet changes from one off shell history edits. Review automation changes like code.

**Drift and reporting**: Automation systems report hosts that diverge from desired state, turning silent manual fixes into visible drift tickets. Reporting is the organisational benefit that justifies configuration management beyond saving keystrokes on one host. Report drift instead of hiding fixes.

## Preview change on a canary inventory group

Show a declarative style package ensure on a RHEL family host, list the invoking users crontab, inspect a system cron drop in, and list systemd timers for the scheduled alternatives.

```bash
sudo dnf install -y httpd
crontab -l
cat /etc/cron.d/reporting
systemctl list-timers --all | head -n 20
```

dnf install of an already present package reports nothing to do and exits successfully, which is the safe rerun behaviour idempotency requires, while a command that appends a line on every run grows a file with duplicates. crontab -l shows only the current users entries, a common confusion when a job seems missing because it lives in /etc/cron.d or another users crontab. System cron drop ins carry the user field that user crontabs omit, and systemd timers appear in list-timers with their next trigger times. Choosing between them depends on logging and dependency needs: timers integrate with services and the journal, cron remains simple and universal for small tasks. Both run with a minimal environment, so PATH assumptions from an interactive shell fail in scheduled jobs. The orchestration layer then sequences fleet actions, handles failures per host, and records which servers converged. Exam options test this vocabulary directly, contrasting automation with orchestration, idempotent reruns with duplicate side effects, and declarative desired state with imperative step lists. Scenario questions also hide the minimal environment trap in cron answers that rely on relative paths or interactive aliases. Naming absolute paths, logging output, and a safe rerun property in the answer usually identifies the intended option.

### Represent one desired outcome explicitly

The Ansible Core 2.19 documentation for `ansible.builtin.dnf` describes package state and full check mode support. The following example expresses that an RPM-family staging host should have the approved `httpd` package installed. `state: present` concerns whether the package is installed, while `state: latest` also asks the manager to choose the latest eligible version. Pin a reviewed version where change control requires the same build across the batch.

```yaml
- name: Ensure the approved web package is installed
  hosts: web_canary
  serial: 1
  become: true
  tasks:
    - name: Record installed package state
      ansible.builtin.dnf:
        name: httpd
        state: present
```

The example targets only a named canary inventory group. Validate that the approved inventory actually resolves to the intended staging machines. Ansible checks a playbook's format with syntax check and can predict changes for supported modules with `--check`. Check mode does not cover every module equally and does not validate the service's future client response. Do not copy a canary result to the entire fleet before checking the next batch inventory, repository and operational constraints.

```console
$ ansible-playbook -i staging.ini web-package.yml --syntax-check
$ ansible-playbook -i staging.ini web-package.yml --check
```

The scheduling mechanism runs the play or script at the intended time. The orchestrator is responsible for controlling inventory, batches and failures. Consider one host that is unreachable and another that returns a package signature error. Those hosts need separate dispositions. Reachability can be restored or retried after investigation. A trust failure requires resolution of the approved repository or signing state. Keep the two failure outcomes on the run record instead of calling both hosts converged because other machines reported success.

Run the service's acceptance check on the canary, collect target versions and report unattempted or failed hosts by inventory name. Retain the approved playbook revision and rerun only where the state or failure requires it. Keep the run inventory as a separate versioned input so a play can be reproduced without guessing what its target pattern resolved to during the window. This keeps convergence measurable even when the rollout pauses after one batch.

## Duplicated side effects and partial fleet runs

- **Calling any script orchestration.** Orchestration coordinates across systems and steps with dependencies.
- **Writing non idempotent appends.** Reruns after partial failure duplicate lines and entries.
- **Assuming interactive shell environment in cron.** Scheduled jobs need absolute paths and explicit settings.
- **Checking only your own crontab.** Jobs also live in /etc/cron.d, other users crontabs, and systemd timers.
- **Automating without logs.** Silent scheduled failures repeat the manual Monday problem unattended.

:::exam-lens Choose desired state and scheduling controls
Separate a single automated task from orchestration across an inventory. Check convergence per host and account for unreachable, failed and unattempted targets.
:::

## Record which hosts converged

- Automation versus orchestration: Automation does one task, orchestration coordinates many.
- Idempotency: Design steps that are safe to rerun.
- Configuration management: Declarative desired state beats imperative repeats.
- Scheduling: Use absolute paths in scheduled jobs.
- Infrastructure as code: Review automation changes like code.
