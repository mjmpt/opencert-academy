---
id: soa-l-1.2
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.2]
lang: en
title: "Diagnosing instance health with status checks"
summary: "System and instance status checks, what each one means, and the remediation that fits each failure."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/monitoring-system-instance-status-check.html
    title: "Status checks for Amazon EC2 instances"
    checked: 2026-12-08
    expect: ["system status", "instance status", "impaired", "stop and start"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-status.html
    title: "AWS CLI reference: describe-instance-status"
    checked: 2026-12-08
    expect: ["instance-status", "impaired"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/alarm-evaluation.html
    title: "Amazon CloudWatch alarm evaluation"
    checked: 2026-12-08
    expect: ["alarm actions", "in alarm"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

At 06:40 a web server in the production fleet stops answering health checks from the load balancer. The EC2 console still shows the instance as **running**, and the application team says the process list looks normal. The change window opens at 22:00, and customers see errors now. You must find out whether the problem is in AWS infrastructure or inside the instance, choose the right recovery step, and make sure the next failure is caught before customers call.

## What you need to know

### Why "running" does not mean healthy

The instance state in the console tracks the lifecycle of the virtual machine: pending, running, stopping, stopped and so on. It does not tell you whether the operating system boots correctly, whether the network stack works, or whether the attached disks respond. For that, EC2 runs **status checks**. Status checks are the first place to look when an instance is running but unreachable.

Status checks run automatically, once per minute, and report **passed** or **impaired**. The result is visible in the console and through the EC2 API. The CLI command `describe-instance-status` returns both checks for each instance.

### System status checks and instance status checks

The two checks that matter most for remediation are these:

- **System status check**: monitors the AWS infrastructure that the instance runs on. A failure usually means a problem with the underlying host, the network or the power. AWS is responsible for repairing the host, but you can move the instance to healthy hardware yourself.
- **Instance status check**: monitors the software and network configuration inside the instance. Examples are a wrong network setting, a kernel that does not start, exhausted memory or a corrupt file system. You must fix these yourself, usually by rebooting or by correcting the configuration.

EC2 also documents attached EBS status checks, application status checks and performance status checks. Application and performance checks use an optional monitoring tool, so they are not present on every instance.

### Choosing the right recovery

The status check that failed tells you the fix:

| Failed check | Likely cause | Recovery step |
|---|---|---|
| System status | Problem with the AWS host | Stop and start the instance. For EBS-backed instances this usually moves it to a new host. |
| Instance status | Problem inside the instance | Reboot, or fix the OS or network configuration. |
| Both | Host and guest both affected | Stop and start first, then investigate the guest. |

The documentation says that for an instance backed by Amazon EBS, you can stop and start the instance yourself, and that this usually migrates it to a new host. A reboot keeps the same host. That is why a reboot does not fix a system status failure. Note also that an instance status check can report a failure during a reboot, until the instance is available again.

Stop and start has one side effect that matters in production. The public IP address changes unless you use an Elastic IP address, and any instance store data is lost. Check both before you act.

### Alarms on status checks

Status checks are useful only if someone sees them. Create a CloudWatch alarm on the `StatusCheckFailed` metric for each critical instance, with the same care you would give any other alarm. When the alarm enters the ALARM state, the alarm actions can notify the on-call engineer or run an automatic recovery action. Some instance types support automatic recovery, which restarts an instance on new hardware after a system failure. Check the instance type and the recovery settings before you rely on it.

## How it works in practice

At 06:40 the load balancer reports the instance as unhealthy. The investigation runs in four steps.

1. Check the status checks from the CLI. This shows which family of failure you are dealing with.

```bash
aws ec2 describe-instance-status \
  --instance-ids i-0abc1234def567890 \
  --include-all-instances \
  --query 'InstanceStatuses[].{State:InstanceState.Name,System:SystemStatus.Status,Instance:InstanceStatus.Status}' \
  --output table
```

The output shows `System: impaired` and `Instance: ok`. The host is the problem, so a reboot will not help.

2. Check the console for the system status event, and capture the instance's public IP address and the attached volume IDs in the change record.

3. Stop and start the instance during the emergency window, because customers are already affected. Confirm that a new public IP was assigned if you do not use an Elastic IP.

```bash
aws ec2 stop-instances --instance-ids i-0abc1234def567890
aws ec2 wait instance-stopped --instance-ids i-0abc1234def567890
aws ec2 start-instances --instance-ids i-0abc1234def567890
aws ec2 wait instance-status-ok --instance-ids i-0abc1234def567890
```

4. Confirm the load balancer marks the target healthy again. Then open a ticket with the hardware problem, and schedule a review of the application's own health checks so that a failed host is replaced by the Auto Scaling group if the instance belongs to one.

If the checks had shown `Instance: impaired` instead, the sequence would change. You would read the system log from the console, reboot, and check the operating system configuration. The fix follows the failed check, not the symptom the application team describes.

## Common pitfalls

1. **Rebooting for a system status failure.** A reboot keeps the same host. Stop and start the instance instead.
2. **Assuming "running" means healthy.** Read both status checks before deciding.
3. **Forgetting the public IP change.** Stop and start can change the public address. Use an Elastic IP for endpoints that must stay fixed.
4. **No alarm on StatusCheckFailed.** An outage found by customers means the monitoring failed, not the instance alone.
5. **Assuming the Auto Scaling group replaces the instance.** It replaces an instance only when its health check reports unhealthy and the group uses that check. Confirm the group's health check settings.

## Exam focus

- Read the EC2 status checks and decide whether a failure is in the AWS infrastructure or in the instance.
- Choose stop and start, reboot or configuration repair for a given failed check.
- Explain the side effects of stop and start, including public IP addresses and instance store data.
- Create a CloudWatch alarm for status check failures and decide what actions it should run.
- Use the CLI to read instance status in a repeatable way.

## Summary

- EC2 runs system status checks and instance status checks every minute.
- A system status failure points to the AWS host. Stop and start the instance to move it.
- An instance status failure points to the guest. Reboot or fix the configuration.
- Stop and start can change the public IP address and clears instance store data.
- Alarm on `StatusCheckFailed` so that failures are seen before customers report them.
