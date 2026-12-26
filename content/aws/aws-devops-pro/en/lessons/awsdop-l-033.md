---
id: awsdop-l-033
exam: aws-devops-pro
exam_version: DOP-C02
objective_ids:
- awsdop-5-3
lang: en
title: Diagnose EC2 reachability by failure layer
summary: Separate host, instance, and application symptoms, then collect evidence before changing the instance.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/devops-engineer-professional-02/devops-engineer-professional-02-domain5.html
  title: DOP-C02 Domain 5 task statements
  checked: '2026-12-13'
  expect:
  - Troubleshoot system and application failures
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/monitoring-system-instance-status-check.html
  title: Status checks for Amazon EC2 instances
  checked: '2026-12-13'
  expect:
  - system status checks
  - instance status checks
- url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-console.html
  title: EC2 instance console
  checked: '2026-12-13'
  expect:
  - serial console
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
A logistics company reports that a Linux application host stopped accepting requests shortly after a release. The EC2 console shows the instance still running, while a health dashboard reports failures. The operations engineer must determine whether the fault is in the AWS host, guest operating system, network path, or application before rebooting and losing diagnostic evidence.
:::

## What you need to know

### Start with the layers
A running EC2 state only describes the instance lifecycle state. It does not prove that the operating system is reachable or that the application is healthy. EC2 status checks provide separate signals. System status checks concern the AWS infrastructure supporting the instance. Instance status checks evaluate software and network reachability from the instance. Attached EBS status checks, where reported, concern the volume path. Application health checks add another layer owned by the service team.

Use the failed signal to set the first investigation branch. A system check failure points toward underlying host or AWS infrastructure conditions. An instance check failure directs attention to guest boot, kernel, network configuration, or resource exhaustion. If both EC2 checks pass but the service endpoint fails, inspect the process, listener, dependencies, security groups, routing, and load balancer target health. These are starting hypotheses, not a diagnosis by themselves.

### Preserve evidence before intervention
A reboot can restore service, but it can also erase volatile state and alter the symptoms. Capture the time of failure, recent deployment and configuration changes, instance status, scheduled events, system logs, application logs, and relevant metrics first when the outage allows. Record which checks failed and when they changed. If the system is actively causing customer impact, follow the incident policy for rapid recovery while preserving whatever evidence is practical.

Console output can help when the guest is unreachable, especially during boot or shutdown. It is not a full substitute for application and operating system logs. Use the supported access methods for the operating system and instance configuration. Do not assume that console access is enabled or that every log line is present. If serial console access is available for the instance type and account configuration, it can provide an additional path for supported troubleshooting.

| Observation | First investigation area | Evidence to collect |
|---|---|---|
| System status check fails | AWS host or underlying system | Status details, scheduled events, AWS Health events |
| Instance status check fails | Guest OS, boot, or reachability | Console output, system logs, recent changes |
| EC2 checks pass, endpoint fails | Application or network path | Process health, target health, dependency metrics |
| Volume status signal degrades | Storage path or volume | Volume status, I/O metrics, application errors |

### Make troubleshooting hypothesis driven
Write down one hypothesis and one observation that would support or reject it. For example, if the process is healthy locally but the load balancer reports an unhealthy target, inspect the health check path, listener, subnet route, and security group path. If the console output stops during boot, correlate it with the most recent image or kernel change. This prevents random restarts from becoming the only troubleshooting technique.

Check the change record and deployment timeline. Compare the affected host with a healthy peer in the same group. Look for differences in AMI, launch template version, user data, instance type, security group, subnet, and configuration management run. Use read-only queries before modifying production. A comparison is useful only when the peer has the same intended role and traffic path.

## How it works in practice

The engineer identifies the instance and inspects its status before taking action:

```bash
aws ec2 describe-instance-status \
  --instance-ids i-0123456789abcdef0 \
  --include-all-instances
```

The returned status and event information helps establish whether the guest is running and which checks have failed. Confirm the command output fields in the current AWS CLI reference and use the exact Region and account. A missing result can also reflect an incorrect identifier or Region, so verify the context before concluding that AWS has no status information.

Next, the engineer compares the failing host with a healthy peer and checks the deployment record. If the system check fails, review relevant service events and determine whether an AWS infrastructure issue is affecting the host. If the instance check fails, collect console output and available operating system logs. If both are green, check the application process, its health endpoint, the target group, and downstream dependencies. Each branch has a different owner and remediation path.

When a reboot is chosen, record why the evidence supports it and what data may be lost. After the instance returns to running, repeat the status inspection and verify the service endpoint from the same path that reported failure. A successful instance state transition does not establish that the application has recovered. If the fault recurs, stop repeating the same action and compare new evidence with the earlier incident.

### Report a useful handoff
A good handoff gives the next team the instance ID, account and Region, timestamps, status check history, recent change identifiers, logs collected, and actions already taken. Include the exact command or console path used and the result, while removing credentials or sensitive payloads. State whether the symptom was reproduced and which hypothesis remains open. This avoids duplicate investigation and helps distinguish a service issue from an AWS infrastructure event.

Automated remediation can help when the diagnosis is unambiguous. For ambiguous failures, use automation to gather evidence, open an incident, or notify the owner rather than restarting or replacing the instance immediately. The safe level of automation depends on the confidence of the signal, the impact of the action, and whether the workload can tolerate interruption.


### Distinguish symptom from cause
A health check can fail because the check itself is misconfigured. Confirm its protocol, port, path, expected response, and timeout against the application contract. Check whether a security group allows the source used by the checker, whether network ACL rules allow return traffic, and whether the target listens on the expected interface. Compare the configured probe with a direct request from an authorized location. A failure from one probe location and success from the host can reveal a path or policy problem rather than a process failure. Keep the probe meaningful: a shallow endpoint may return success while the application cannot reach its database.

After changing a health check, observe enough requests to determine whether the target is stable. Avoid repeatedly deregistering and registering a target to hide a persistent fault. If traffic is shifted, confirm the remaining capacity can carry the load. Record the affected availability zone and target state so the incident review can identify a localized network or deployment pattern.

:::predict Latency rises after deployment in one service while its dependency is healthy. What should guide rollback?
Correlate deployment time with request latency and errors, then confirm the changed version caused the regression.
:::

:::warning Common pitfalls
- **Equating running with healthy.** Check instance reachability and application behavior separately.
- **Treating all status failures alike.** Match the investigation to the failed layer.
- **Rebooting before collecting evidence.** Capture logs, status, and change context where feasible.
- **Assuming console output is complete.** Use it as one evidence source alongside other logs.
- **Comparing unlike hosts.** Choose a healthy peer with the same role and traffic path.
- **Stopping at EC2 recovery.** Verify the application and its dependencies after the action.
:::

:::exam-lens Exam focus
- Separate AWS host, guest, storage, network, and application symptoms.
- Choose evidence sources that fit the failed layer.
- Evaluate recent changes and compare equivalent resources.
- Verify service recovery after an instance-level action.
:::

## Summary

- EC2 running state is not the same as guest or application health.
- System and instance status checks point to different investigation paths.
- Capture evidence before disruptive actions when time allows.
- Compare a failed resource with a truly equivalent healthy peer.
- Confirm application behavior after any infrastructure remediation.
