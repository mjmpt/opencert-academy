---
id: cnpe-l-023
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.4
lang: en
title: Reusable automation for platform requests
summary: Structure Ansible playbooks and roles so a platform request becomes a bounded, repeatable provisioning
  workflow.
origin: ai-draft
sources:
- url: https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_intro.html
  title: Ansible playbooks
  checked: '2026-12-13'
  expect:
  - repeatable, reusable, simple configuration management
  - Most Ansible modules check whether the desired final state has already been achieved
- url: https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_reuse_roles.html
  title: Roles
  checked: '2026-12-13'
  expect:
  - Roles let you automatically load related vars, files, tasks, handlers
  - Roles
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional software company receives repeated requests for short-lived Kubernetes worker environments. Each request needs the same baseline packages, monitoring agent, and access configuration, but teams currently follow a runbook by hand. The platform group wants an automation entry point that is repeatable, reviewable, and limited to the requested environment.
:::

## What you need to know

### Model the request as desired state

An automation framework converts a request into machine actions. A useful platform workflow defines its inputs, validates them, selects the intended targets, applies a known set of tasks, and reports what changed. The request should describe an outcome such as “ensure the node exporter package is present,” rather than encode an unchecked sequence of shell commands. Declarative modules can inspect current state and avoid work when the target already matches.

Ansible playbooks are YAML documents containing ordered plays and tasks. A play selects managed nodes and executes tasks through modules. The official guide notes that tasks run in order, and a play can target different groups in separate plays. This makes one playbook capable of applying a common baseline to several carefully named groups. Use inventories and patterns that express a bounded target set. A mistaken broad pattern can turn a small self-service request into a fleet-wide change.

Idempotency means that repeating an operation after its desired result is reached does not keep changing the system. Many Ansible modules check whether the desired state already exists. This behavior is valuable when a controller retries after a timeout or when a request is submitted twice. It is not a guarantee for every module or arbitrary command. Review each task’s module behavior and test effects in a safe environment before allowing unattended retries.

### Separate reusable capability from request data

Roles package related tasks and supporting files in a predictable structure. A role can include tasks, handlers, defaults, templates, and metadata. The platform team can maintain one baseline role and expose only a small, approved set of variables to requesters. For example, callers may select an environment name and monitoring profile while the role retains control over package names, access rules, and service configuration.

Defaults are suitable for values a caller may override. Variables in a role’s `vars` directory have higher precedence and are more appropriate for implementation details that should not be casually changed. This does not replace access control. A requester who can modify the playbook, inventory, or credentials may still widen the operation. Keep ownership of the automation repository, execution identity, and target inventory aligned with the platform’s trust boundaries.

Static role use and dynamic inclusion have different execution placement. A role listed under a play’s `roles` key runs before that play’s ordinary tasks. `import_role` is static reuse, while `include_role` loads a role dynamically at task position. Choose the simplest mechanism that fits the workflow. Do not select dynamic inclusion merely because it appears more flexible: conditional execution and runtime selection add behavior that operators must understand during incident review.

### Make the self-service contract explicit

A self-service interface can be a portal, a pull request template, or a pipeline parameter form. The interface should expose bounded choices instead of accepting arbitrary playbook fragments. Validate names, environment tiers, and requested quantities before the automation reaches production. Keep secrets in the approved secret system and pass references or protected variables to the runner. Do not put credentials in ordinary role defaults, source-controlled request files, or verbose output.

The framework is only one part of the service. A reliable workflow also needs an owner, a clear target inventory, an execution identity with minimum necessary permissions, a review route for high-impact changes, and a result record. A successful process exit does not prove that the request was authorized or that the right cluster was targeted. Capture the request identifier, source revision, selected target, task summary, and final status in the platform’s audit system.

### Compare automation forms

| Form | Useful when | Operational concern |
|---|---|---|
| Imperative shell script | A narrow one-off action has simple prerequisites | Retries and partial completion need explicit handling |
| Ansible playbook with modules | Multiple hosts need declared, repeatable configuration | Module behavior and host patterns must be checked |
| Ansible role called by a controlled workflow | A capability must be reused with bounded inputs | Role interfaces and execution permissions need ownership |

## How it works in practice

Suppose service teams request a standard monitoring agent on approved staging workers. The platform team owns the inventory group and role. A request supplies a validated service tag, while the platform pipeline chooses the group and pins the repository revision. A compact playbook can look like this:

```yaml
---
- name: Apply the approved staging worker baseline
  hosts: staging_workers
  become: true
  roles:
    - role: platform.monitoring_agent
      vars:
        monitoring_environment: staging
```

The role contains the package and service tasks. The request workflow does not accept a replacement `hosts` expression or arbitrary `become` setting. That distinction keeps the supported service interface smaller than the full automation language. A pull request can show the requested service tag and source change, while the pipeline supplies protected credentials and fixed inventory selection.

Before enabling self-service, run syntax validation, inspect the target list, and execute check mode against representative hosts. A routine command sequence is:

```sh
ansible-playbook --syntax-check site.yml
ansible-playbook --list-hosts site.yml
ansible-playbook --check --diff site.yml
```

Syntax checking catches parse errors, and listing hosts helps detect a scope mistake. Check mode reports changes for modules that support it without applying those changes. Diff mode can show before and after values for supported modules. These modes are validation aids, not proof that a normal run will succeed. Tasks that depend on registered results may not produce meaningful check-mode output, and unsupported modules may do nothing or report no change. Diff output can also disclose sensitive configuration, so limit access and disable diffs for secret-bearing tasks.

The platform operator reviews the proposed target set and output. If a node is unreachable, the workflow should report partial completion and preserve enough context for a safe retry. Idempotent tasks help make that retry converge, but a non-idempotent shell task can duplicate an action. Replace such tasks with a module where possible, or add explicit state detection and a tested recovery path. After applying, record changed and failed hosts separately rather than returning only “job passed.”

For a new service capability, begin with a small role interface. Write down required inputs, allowed values, target groups, permissions, and expected outputs. The role should own the implementation details and provide useful task names. Handlers can group follow-up actions such as restarting a service when its configuration changes. A platform engineer can then review a role change independently from a requester’s data-only change.

### Worked diagnostic: find where a self-service boundary widened

A monitoring-agent request passes syntax validation, but the resolved host list includes production workers even though the request was approved for staging. The playbook parses correctly; the target scope is still wrong. Compare the inventory group and platform-owned host pattern with the request data, then stop before execution. Do not rely on the role's environment variable to contain the blast radius if the play itself selects production hosts. After the fixed inventory is reviewed, verify the resolved list, source revision, role input, and runner identity as one request record. Keep the role implementation separate from ordinary request data so a requester cannot replace privileged tasks or alter inventory. A successful run should report per-host outcomes and preserve enough detail to distinguish changed, failed, and unreachable hosts.

:::predict `ansible-playbook --syntax-check workers.yml` passes, but `--list-hosts` for an approved staging request includes production workers. Should the operator trust the request's `environment: staging` value and run it?
No. Stop before execution. Correct the platform-owned inventory or host pattern, review the resolved target set, and bind the preview to the same source revision and inventory used for the approved run. A variable does not override an unsafe target selection.
:::

:::warning Common pitfalls
- **Using an unrestricted host pattern.** A self-service job can touch more nodes than expected. Fix inventory groups and display the resolved host list before applying.
- **Assuming every task is idempotent.** Shell and command operations may repeat side effects. Prefer state-aware modules and test a second run.
- **Exposing implementation variables as requester inputs.** Limit the contract to approved values and keep privileged choices in platform-owned code.
- **Treating check mode as a complete rehearsal.** Unsupported modules and registered-variable conditionals can make its report incomplete. Validate normal behavior in a disposable environment.
- **Putting secrets in diffs or logs.** Protect output and suppress diff for sensitive files or values.
- **Retrying a partially failed play without inspecting results.** Identify completed and failed hosts, then retry only when repeated tasks are safe.
:::

:::exam-lens Exam focus
- Distinguish an ordered playbook workflow from reusable role content.
- Explain why state-aware modules make repeated provisioning safer.
- Choose bounded inputs and target patterns for self-service requests.
- Describe what syntax checking, host listing, check mode, and diff mode can reveal.
- Identify execution identity, review, and audit evidence as parts of the platform workflow.
:::

## Summary

- Playbooks organize ordered work across explicitly selected hosts.
- Roles group reusable tasks and supporting artifacts behind a maintainable interface.
- Idempotent modules support safe retries, but not every task has that property.
- Self-service requires validation, fixed scope, controlled credentials, and an audit record.
- Check mode and diff mode help review proposed work while retaining documented limits.
