---
id: cks-l-021
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-3.2
lang: en
title: Reduce standing privilege on Kubernetes nodes
summary: Separate routine node administration from privileged host access by using named accounts, narrow
  groups, controlled elevation, and auditable procedures.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man5/passwd.5.html
  title: passwd file format (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - Each line of the file describes a single user
- url: https://man7.org/linux/man-pages/man5/sudoers.5.html
  title: sudoers file format (Linux man-pages)
  checked: '2026-12-13'
  expect:
  - The sudoers policy plugin determines a user's sudo privileges
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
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
A regional hospital runs Kubernetes control-plane and worker nodes on Linux virtual machines. An audit finds that several operators share a `root` password for emergency maintenance, while a monitoring agent runs as root even though it only reads a small set of host metrics. The platform lead must preserve the approved maintenance workflow and remove unnecessary standing access before the next change window.
:::


:::predict On node worker-7, the deployment record shows a named operator account, a sudoers entry granting unrestricted commands, and a separate request to let the monitoring agent restart one service; which change best reduces standing privilege while preserving the approved operational task?
Remove unrestricted elevation from the operator path, use a named account with only the required service-specific command authorization, and keep the monitoring agent on its own narrowly scoped identity. The evidence supports a least-privilege correction, not shared root credentials or broader group membership.
:::

## What you need to know

### Identity starts with an accountable principal

Linux represents local accounts in records with separate fields for a user name, numeric user ID, group ID, home directory, and login shell. A user name helps a person recognize an account. The numeric IDs determine ownership and process credentials on the host. A shared login hides which operator performed an action, weakens review, and makes offboarding difficult. Named accounts allow authentication and logs to identify the person responsible. A service identity should also have a distinct name and purpose rather than borrowing a human operator's account.

The host account database is not a complete authorization system. Group membership, file permissions, access control lists, and privileged programs also affect access. When reviewing a ticket, trace the process identity and the exact resource permission. A name such as `kube-maintainer` does not prove a narrow grant.

Root is the superuser identity, with broad authority over the local operating system. A root process can ordinarily change system files, inspect many processes, and alter host configuration. Routine work performed as root expands the consequences of a typo, compromised terminal, or malicious script. A safer pattern is to sign in as an individual account and use `sudo` only for the specific administrative action that requires it. This creates a useful separation between ordinary shell work and privileged operations.

### Groups and elevation are different controls

Groups provide shared access to defined files or devices. Membership should reflect a work requirement, have an owner, and be reviewed. Adding someone to a broad group such as `wheel` or `sudo` can grant much more than access to one file. Group names are conventions; host policy determines effective rights.

`sudo` can authorize a user to run commands as another identity, commonly root. Its policy file supports rules that match users, hosts, run-as identities, and commands. An authorization that allows an operator to execute every command as root is effectively broad root access, even if the user never receives the root password. Narrow rules can reduce this exposure, but command allowlists need careful review. Many interpreters, editors, package managers, and shells can launch other commands or modify executable content. A rule for one binary can therefore confer more power than its path suggests.

`sudo` does not replace identity lifecycle management. A departed employee who remains in an allowed group can still obtain privileged access. Remove obsolete access through the host-management process and verify effective group membership and policy. Keep a tested recovery path so a node outage does not force a shared-password exception.

### Workload identities must not inherit operator rights

Nodes run the operating system, container runtime, node agents, and workload containers. Each process needs an identity suited to its work. A monitoring daemon should not run as root by default, and a deployment process should not reuse an administrator's personal kubeconfig. A compromised low-privilege process should not inherit host or cluster administration.

This is a boundary problem. Linux user IDs and groups govern host processes and files. Kubernetes authentication identifies API clients, while Kubernetes authorization determines which API operations those clients may perform. A Pod's service account is an API identity, not a Linux user. A container's `runAsUser` setting controls its process identity in the container security context, not its Kubernetes RBAC permissions. These mechanisms interact operationally but solve different authorization questions. Review both when a workload needs host resources or API access.

For host agents, list required files, sockets, and devices. Use a dedicated non-root account when supported, with read-only access to needed paths. Avoid mounting the runtime socket or host root filesystem for convenience. If a capability is necessary, record why and test after removing unrelated privileges. Investigate a service that appears to require root instead of accepting an undocumented dependency.

### Separate authentication from authorization

Authentication establishes who or what is making a request. Authorization decides whether that principal may perform a requested action on a resource. On a Linux host, an SSH key or identity provider can authenticate an operator, while local policy and file permissions determine what the resulting account can do. For a Kubernetes API request, a certificate, token, or other configured credential may authenticate a user or workload. RBAC rules then authorize operations such as reading Pods in a namespace.

This distinction helps diagnose failures without broadening permissions. A failed login points toward credentials or authentication configuration. An authenticated API request that receives `Forbidden` has reached authorization. Granting `cluster-admin` cannot fix a failed credential. Confirm the principal, then inspect applicable rules and scope.

| Access pattern | Typical scope | Review question |
|---|---|---|
| Named human account with interactive login | Individual host work | Can actions be tied to a person and promptly revoked? |
| Dedicated non-root service account | One daemon or agent | Which files and sockets does the process actually need? |
| Shared administrative account | Broad host control | Why is attribution unavailable, and what recovery process depends on it? |
| Narrow elevation rule | Approved maintenance command | Can the allowed command escape into a general shell or modify policy? |
| Kubernetes service account | API calls made by a workload | Which RoleBindings grant it access, and in which namespaces? |

## How it works in practice

The hospital platform team must reduce metrics collector access. Before changing policy, the administrator records the process identity, file needs, and group memberships. These commands inspect the host. Use the approved account system for changes and preserve a tested recovery path.

```sh
ps -eo user,group,pid,comm | grep -E 'node-exporter|metrics-agent'
id metrics-agent
getent passwd metrics-agent
getent group node-observers
sudo -l -U metrics-agent
```

The agent runs as `root`, but needs only a read-only metrics directory and a local listener. The team selects a dedicated non-login identity in configuration management, assigns only a necessary group, and updates the service unit. Service-manager directives vary, so test the change on a non-production node first.

For operators, the team replaces shared root access with named accounts and approved SSH authentication. Each gets only the group or elevation policy required by documented duties. Review command rules for writable files, plugins, and shell escapes. Test permitted and prohibited actions as the intended user, without copying credentials into the change record.

Verify the change is active: inspect the process owner after restart, effective groups, and relevant logs. Confirm metrics remain healthy. Test required maintenance and verify an ordinary workload cannot read protected files or use privileged sockets. Rollback should restore the known-good service configuration without restoring shared credentials.

Review access periodically against the authorized roster, check dormant service identities, and ask owners to justify retained privileges. Encode the baseline in host images or configuration management so replacement nodes do not restore broad access. Document which system owns account creation, group mapping, disablement, and recovery.

:::warning Common pitfalls
- **Sharing root credentials for convenience.** Use individual identities and a documented elevation route so maintenance actions remain attributable.
- **Assuming a descriptive account name proves least privilege.** Inspect numeric IDs, groups, file access, service settings, and effective policy.
- **Granting a broad administrator group to solve one access failure.** Identify the specific denied operation and grant only the needed resource access.
- **Allowing a service to run as root because it already works.** Test the smallest practical identity and investigate dependencies revealed by the change.
- **Treating a command allowlist as automatically safe.** Check whether the executable, arguments, plugins, or writable configuration permit broader command execution.
- **Confusing host identity with Kubernetes identity.** Review OS process permissions and API authorization separately, especially for Pods with mounted host paths or API credentials.
:::

:::exam-lens Exam focus
- Explain why individual accounts improve accountability over shared privileged logins.
- Choose a dedicated non-root identity for a service that does not need host-wide authority.
- Distinguish authentication, host file permissions, group membership, and command elevation.
- Recognize that broad sudo or administrator-group membership can equal standing root access.
- Evaluate whether a workload's host access and Kubernetes API permissions are independently constrained.
:::

## Summary

- A Linux account identifies a process principal; groups and policy contribute to its effective access.
- Named operator identities support attribution, access review, and timely revocation.
- Root elevation should be limited to approved operations and tested for escape paths.
- Services should use dedicated identities and only the files, sockets, and devices they require.
- Host permissions and Kubernetes API RBAC answer separate authorization questions.
- Verify effective state after a change, including the running process identity and denied actions.
