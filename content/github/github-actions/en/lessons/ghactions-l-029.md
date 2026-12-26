---
id: ghactions-l-029
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-4
lang: en
title: Runner groups as an access boundary
summary: Scope runner groups to approved repositories and use runner state and logs to isolate scheduling, connectivity,
  and service faults.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/manage-access
  title: Managing access to self-hosted runners using groups
  checked: '2026-12-13'
  expect:
  - You can use policies to limit access to self-hosted runners
  - Assign a policy for repository access
- url: https://docs.github.com/en/actions/how-tos/manage-runners/self-hosted-runners/monitor-and-troubleshoot
  title: Monitoring and troubleshooting self-hosted runners
  checked: '2026-12-13'
  expect:
  - 'Idle: The runner is connected to GitHub and is ready to execute jobs'
  - 'Offline: The runner is not connected to GitHub'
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
A medical software company maintains a self-hosted runner pool that can reach a test network containing synthetic patient records. A new repository's workflow remains queued, while a developer asks to add every repository to the group for convenience. The platform team must grant only the needed access, then distinguish a policy denial from an unavailable runner.
:::

## What you need to know

### Groups combine machines with policy

A self-hosted runner is a machine registered with GitHub Actions. A runner group provides an administrative boundary around registered runners and defines which repositories, and in some configurations which workflows, can use them. A group does not install or repair the runner application. It also does not grant a workflow permission to access arbitrary repository secrets. Treat the runner execution boundary and the workflow's token permissions as separate controls.

Organizations have a default runner group. A runner registered without an explicit group enters that default group, so onboarding procedures should check the group after registration. Administrators can create a custom group, apply a repository access policy, and move runners into it. If an enterprise shares a group with an organization, both levels of access must permit the path. A repository that cannot see the group may be blocked by the enterprise-to-organization policy even if a repository administrator changed local workflow YAML.

The narrow policy is usually a selected-repositories list. Use it when only deployment or integration repositories should reach a specialized runner. An all-repositories policy is easier to maintain but expands the set of workflows that can execute on the machines. Review the trust model before broadening that list. GitHub specifically cautions that workflows from forks of public repositories can run untrusted code on self-hosted infrastructure. A machine with access to internal systems makes that concern operational, not theoretical.

### Diagnose the symptom at the correct layer

A queued job that names a self-hosted label can mean no online runner has all requested labels, the group is inaccessible to the repository, or all matching runners are busy. Labels are matching criteria. The `runs-on` expression must match the runner's operating system and custom labels. Group access is a separate filter. A job that is accepted and starts before failing is a different case from a job that remains queued.

The runner settings page shows registered runner names, labels, and status. Idle means connected and available. Active means running a job. Offline means the runner is not connected to GitHub. For an offline machine, examine whether the host is powered on, the runner service is running, and network communication with GitHub works. For a job that starts and then fails, use the job log to find the failing step. Do not infer a group policy fault from an application test failure.

### Group lifecycle has operational constraints

You can register a runner into a named group with the configuration script's `--runnergroup` parameter, or move an existing runner from settings. A misspelled or nonexistent group causes registration to fail. Before removing a group, move or remove its runners. Renaming a group changes its administrative name; workflows should still be checked for the correct runner targeting and access policy after such a change.

| Symptom | Likely layer to inspect | Useful evidence |
|---|---|---|
| Job waits for a matching runner | Labels, availability, group repository policy | Queued job details and runner list |
| Runner is shown offline | Host service or network path | Runner status, service logs, connectivity check |
| Job starts and a command exits nonzero | Workflow or application step | Job log and command output |
| Runner registration rejects group | Group name or registration scope | Configuration command output and group settings |

## How it works in practice

A platform owner receives a request for a runner that can reach an isolated integration subnet. The repository is `octo-org/payments-deploy`; general build repositories must not reach this runner. First, the owner creates an organization runner group named `integration-network`. In organization Settings, the owner opens Actions, then Runner groups, creates the group, and sets repository access to selected repositories. The owner selects only the deployment repository and saves the policy. If the runner group is enterprise-managed, the enterprise owner also allows the organization to use the group and verifies the repository scope there.

Next, the host administrator registers the machine into that group using a short-lived registration token obtained through the documented process:

```bash
./config.sh --url https://github.com/octo-org --token TOKEN --runnergroup integration-network
```

The token placeholder is not a value to commit or share. The organization owner checks the runner's group and labels in Settings. A workflow can target labels such as `self-hosted` and `linux`; it should not assume that specifying a label bypasses group policy. The team runs a controlled job from the approved repository and confirms that the job is assigned to the intended machine.

A second repository then reports that the same workflow is queued. The owner checks the repository list for `integration-network` before changing YAML. The repository is absent, so the queue is expected. The owner confirms that this repository has an approved business need, adds it to the selected list, and asks the requester to retry. If the request is not approved, the group remains narrow and the job is routed to a general runner pool that has no integration-network access.

On another day, the approved job remains queued even though the repository is listed. The owner checks runner labels and sees that the only machine has the requested custom label but is offline. The response is to inspect the runner host and its service and network path, not add more repositories to the group. If status is idle and the job still waits, compare the complete `runs-on` requirements with the registered labels and verify the group is available at the repository's organization level. Record the observed status and the change made in the incident ticket.

### Evidence before access changes

A runner request should include the repository, workflow, labels, network reach, and business purpose. “The job is queued” does not establish that the group policy is wrong. In the example, the platform owner checks the selected repository list and runner state separately. That keeps a policy edit from becoming a substitute for diagnosing an offline host. The owner also records which level owns the group. Enterprise sharing can add an upstream restriction that the organization cannot override locally.

A useful ticket records the starting state and the intended change. Include the repository slug, group name, current access policy, requested labels, runner status, and job URL. If access is approved, record the approver and the reason this repository needs the isolated network. If access is denied, provide a runner pool with an appropriate boundary so the requester can still complete ordinary builds. After a change, verify both the allowed path and a representative denied path. The second check helps catch an accidental all-repositories setting or a broader enterprise policy than intended.

Runner group access is not a complete isolation design. A workflow on an allowed repository can still run code that has access to the runner's workspace and network. Keep the runner host limited to the required network segments, avoid placing unrelated credentials on it, and treat repository write access as part of the trust review. For public repositories, fork workflows deserve special attention because contributors can propose workflow changes. Administrative access should follow the organization's controls for trusted contributions and self-hosted infrastructure.

When a job is queued, inspect the exact `runs-on` value and compare every requested label with the runner's labels. Then check whether the runner is online and idle, and verify repository authorization for its group. Change one relevant condition at a time and retry with a controlled workflow. This sequence gives the incident record a useful cause and resolution instead of merely noting that the job eventually ran.

:::predict Evidence: `octo-org/payments-deploy` appears in the selected repositories for `integration-network`; the only matching runner is offline and the queued job requests `self-hosted`, `linux`, and `integration`. What should the owner investigate first, and what evidence would justify widening repository access?
Answer: investigate the host service and network path because the repository is already authorized and the matching runner is offline. Widen access only when a separate repository has an approved need and the group policy is the observed blocker.
:::

:::warning Common pitfalls
- **Treating labels as access controls.** Labels select compatible runners, while group policies limit which repositories or workflows may use them. Check both.
- **Leaving sensitive runners in the default group.** Registration can place a runner in the default group when no group is specified. Review placement during onboarding.
- **Granting all repositories to end a queue quickly.** First identify the required repository and review the code trust boundary. Broad access expands who can execute workflow code on the machine.
- **Debugging workflow code while the runner is offline.** Confirm status and service connectivity before interpreting a job that never started.
- **Deleting a group before draining it.** Move or remove the registered runners first, then remove the empty group.
:::

:::exam-lens Exam focus
- Distinguish runner-group repository policy from runner labels and workflow permissions.
- Infer whether a queued job points to group access, label matching, or runner availability.
- Use runner status and the job log to separate connectivity failures from step failures.
- Choose a narrow selected-repositories policy for a sensitive runner pool.
:::

## Summary

- Runner groups package registered machines with an access policy.
- A repository must be allowed by applicable organization and enterprise policies.
- Labels match a job to a runner; they do not grant repository access.
- Idle, active, and offline status help locate the failure layer.
- Review trust before allowing public-repository workflows on self-hosted machines.
