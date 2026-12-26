---
id: cks-l-036
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.1
lang: en
title: Detecting behavioral change with runtime rules
summary: Establish workload behavior baselines and use event context to investigate alerts without treating a match
  as proof of compromise.
origin: ai-draft
sources:
- url: https://falco.org/docs/
  title: The Falco Project
  checked: '2026-12-13'
  expect:
  - observes events
  - delivers real-time alerts
- url: https://falco.org/docs/concepts/rules/conditions/
  title: Condition Syntax (Falco)
  checked: '2026-12-13'
  expect:
  - condition defines the filter
  - proc.name
- url: https://falco.org/docs/concepts/rules/basic-elements/
  title: Basic Elements of Falco Rules
  checked: '2026-12-13'
  expect:
  - condition
  - output
  - priority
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
A managed health network sees an interactive shell start inside a billing API container at 02:14. The image is approved, and its deployment manifest passed admission, but the process event differs from the service's expected behavior. The on-call analyst must decide whether the activity is a maintenance action, a misconfiguration, or a security incident, then preserve enough context for the service owner to respond.
:::

## What you need to know

### Behavior is a signal with context

Behavioral analytics looks for activity that differs from an expected pattern or matches a detection rule. In a Kubernetes environment, useful signals can include process creation, writes to sensitive paths, unexpected network connections, privilege changes, and API activity. A signal is not a verdict. A shell may be part of a documented diagnostic procedure, while a normally quiet process may have been started by an intruder. The analyst must correlate the event with identity, workload, time, change records, and surrounding activity.

A baseline is a practical description of normal behavior for a particular workload and operating window. It should include expected executables, parent processes, destinations, file writes, service accounts, and maintenance activity where those details are observable. Baselines should be narrow enough to find meaningful changes, but they must account for legitimate variation such as rolling deployments, scheduled jobs, and node replacement. A cluster-wide rule that treats every shell as malicious will create noise and train operators to ignore alerts.

Runtime tools such as Falco observe event streams and evaluate rules. Falco can use Linux system calls and other sources supplied through plugins. A rule has a condition and descriptive output, with a priority that communicates operational significance. Alerts can be sent to a log or downstream system for investigation. Rule coverage depends on the event source, driver, runtime integration, and fields available in the deployed version. Verify those prerequisites instead of assuming every cluster event is visible to every agent.

### Build detections around observable facts

A useful detection describes an event and enough context to validate it. For example, an execution event can be combined with a container identity and process name. Output fields can include the user, container, process, and parent process. The analyst can then compare the event with deployment ownership and the approved change window. A message that says only "suspicious activity" provides little value during an incident.

Falco conditions are boolean filters evaluated against events. Process context can provide the name and ancestry of the process that generated a system call. Event fields are not all available for every event type, so rules should use documented fields and be validated against the deployed Falco version. Conditions that depend on a field not available in a particular source may fail to work as intended.

For an initial shell signal, a rule can match process execution in a container and attach useful context. Such a signal should be tuned in a staging environment before it is treated as high urgency. Exclusions should be narrowly scoped to a known workload and event, with review, because broad exclusions can erase visibility for unrelated workloads.

### Prioritize investigation, not just alert volume

Alert severity is useful only when response teams share its meaning. A rarely expected process in a payment container may deserve prompt review. A recurring diagnostic command in an approved maintenance window may be lower priority, but it should remain observable. Suppression can reduce noise, yet hiding events entirely removes evidence that could explain a later incident.

Compare detection approaches by the evidence they provide:

| Method | Observes | Strength | Limitation |
|---|---|---|---|
| Static manifest scan | Declared workload settings | Finds risky configuration before rollout | Does not see process behavior |
| Runtime event rule | Process and system activity | Can identify unexpected actions after startup | Depends on event collection and rule quality |
| Kubernetes audit policy | API requests and responses selected by policy | Shows control-plane access patterns | Does not describe all in-container system calls |
| Application log alert | Application-defined events | Captures domain-specific failures and actions | Depends on application instrumentation |

Behavioral analytics works best when these sources are correlated. An unexpected shell may align with an API exec request, a privileged identity, and a recent deployment. Or it may be a maintenance task approved in the change system. Consistent timestamps and workload identifiers make that comparison possible. Keep clock synchronization and log retention responsibilities clear across nodes and central systems.

## How it works in practice

The health network deploys a runtime rule set through its configuration management process. The rule focuses on shell execution inside containers, and its output includes the process and workload identity. A simplified rule shape is:

```yaml
- rule: Interactive shell in application container
  desc: Detect a shell process inside a container for triage
  condition: evt.type in (execve, execveat) and container.id != host and proc.name in (sh, bash)
  output: shell process user=%user.name container=%container.name process=%proc.name parent=%proc.pname
  priority: NOTICE
```

Before enabling it broadly, the security engineer validates the syntax and confirms that the selected event source provides the fields. They deploy to a representative staging node, run an approved diagnostic, and confirm the alert includes the expected process and container context. They also verify that ordinary application startup does not create a flood of matching alerts.

When the 02:14 event arrives, the analyst preserves the alert record and checks the container name, namespace, node, process, parent process, user, and event time. The analyst compares those fields with the deployment revision and maintenance schedule. They query the Kubernetes audit trail for an exec request around the same time and compare the source identity with the service's normal release automation. A matching API action narrows the source of the process, but still does not determine whether that action was authorized.

The analyst then contacts the service owner through the incident process and checks whether the action matches a ticket. If no approved work explains it, the response team follows its containment procedure. They retain relevant runtime and audit evidence before restarting or replacing the workload, since replacement can remove volatile context. The lesson here is disciplined investigation, not executing disruptive response commands from an alert alone.

After the event, the team reviews whether the detection was useful. If an approved backup agent caused the match, the rule can include a narrow condition for that exact executable and workload label, with an owner and review date. The team should not exempt every process from the namespace. If the event was malicious, the rule may need a higher response priority, but the change should be based on the incident's evidence and operational impact.

The team periodically tests rules with safe simulations in a nonproduction cluster. It checks that updates preserve required fields, that alert delivery reaches the incident system, and that responders can retrieve the underlying event. A rule that loads but never receives events is not effective monitoring. A functioning rule with no assigned responder is also incomplete. Detection design includes collection, alert routing, triage ownership, and evidence retention.

Runtime detections depend on the event source and the fields a rule evaluates. Confirm that the sensor is healthy on the node hosting the workload and that event timestamps, container identity, namespace, and executable path are present. A missing field can change a condition's behavior or make the output less useful. Compare the event to the approved image and deployment revision, then inspect nearby process and file events for context. A scheduled maintenance task, health wrapper, or package update can explain an unusual process, but the explanation should be supported by a recorded schedule and expected executable. If the behavior is legitimate, narrow the rule to the known workload or process context and retain a regression case. If the behavior is unexplained, preserve the event and escalate through the incident process rather than suppressing it globally.

:::predict Falco reports bash in appointment-api, parent health-wrapper, executable /opt/health/check, at the scheduled probe time; no interactive session or unexpected write appears. What is the next administrative action?

Validate the wrapper schedule and executable against the approved revision, then tune rule scope only if the process is confirmed expected. Preserve the event because a shell match alone does not establish compromise.
:::

:::warning Common pitfalls
- **Treating a rule match as confirmation of an attack.** Correlate with identity, change records, and adjacent events.
- **Writing alerts without useful fields.** Include workload and process context needed for triage.
- **Using broad allowlists.** Scope exceptions to a specific event and workload, then review them.
- **Assuming all fields exist on all sources.** Validate event-source support and the running version.
- **Ignoring alert delivery and retention.** Test the full path from event collection to responder access.
- **Suppressing recurring benign events permanently.** Track ownership and revisit the rule after workload changes.
:::

:::exam-lens Exam focus
- Explain how behavioral detections differ from configuration checks and API audit events.
- Select event context that helps determine whether activity is expected.
- Describe why rule matches need investigation and correlation.
- Identify collection, routing, and tuning issues that weaken runtime monitoring.
:::

## Summary

- Behavioral rules detect patterns in observed activity, not intent by themselves.
- Baselines must reflect workload purpose and legitimate operational windows.
- Rules need valid event fields and meaningful output for responders.
- Correlate runtime signals with audit records, workload changes, and owners.
- Test alert collection and routing, then tune exceptions narrowly.
