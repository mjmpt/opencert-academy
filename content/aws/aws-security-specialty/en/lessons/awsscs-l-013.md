---
id: awsscs-l-013
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-incident-2.2
lang: en
title: Contain and investigate a potentially compromised EC2 instance
summary: Triage an EC2 finding, isolate the workload while preserving evidence, and
  decide when to rebuild it.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/guardduty/latest/ug/compromised-ec2.html
  title: Remediating a potentially compromised Amazon EC2 instance
  checked: '2026-12-13'
  expect:
  - Isolate the potentially compromised Amazon EC2 instance
  - existing tracked connections won't be terminated
- url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/operations.html
  title: Operations, Security Pillar
  checked: '2026-12-13'
  expect:
  - Minimize and limit the scope of the security event
  - Restore systems to known safe state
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
A regional payments service receives a high-severity GuardDuty finding that an EC2 application host is communicating with a known malicious address. The instance handles customer requests, so stopping it may disrupt transactions, but leaving its network access unchanged risks further damage. The incident lead must contain the host, preserve investigation options, and choose a trustworthy recovery path.
:::

## What you need to know

### Treat a finding as an investigation lead

A GuardDuty finding identifies suspicious behavior and includes resource and activity details. It is not, by itself, a complete incident timeline or proof of the attacker’s entry point. Start by recording the finding ID, type, severity, first and last observed times, affected account and Region, instance ID, network details, and any associated principals. Keep the original finding details with the case record so later responders can compare the initial signal with what they learn.

Read the finding in the context of the workload. Check the owner, business function, deployment history, maintenance windows, and expected outbound destinations. Compare the suspicious activity with CloudTrail events, VPC Flow Logs, application logs, and host telemetry that your team already retains. These sources answer different questions. CloudTrail records supported AWS API activity. Flow Logs describe IP traffic metadata. Application and host records can explain process behavior and requests. A missing record does not establish that an action did not happen, especially if logging was not enabled or retained for the relevant period.

GuardDuty severity helps prioritize response, but the team still needs to assess impact and scope. A high-severity finding calls for urgent remediation. A medium finding may be suspicious and needs investigation. Do not lower urgency merely because the application owner recognizes the instance name. Confirm whether the observed process, destination, and time are expected. If no owner can validate the behavior, treat the resource as potentially compromised while collecting facts.

### Isolate without destroying the evidence

Containment limits an attacker’s ability to affect other resources. For an EC2 instance, a dedicated isolation security group can restrict inbound and outbound traffic to approved investigation paths. Review every attached security group and remove the ordinary groups after attaching the isolation group. A broad rule such as all protocols to `0.0.0.0/0` defeats isolation. Define the allowed investigator addresses and any required management route before applying the change.

Changing security groups affects new traffic, but it does not terminate existing tracked connections. That detail matters when the suspected activity uses an already established connection. AWS documentation describes network ACLs as a possible additional control for blocking suspicious existing connections, but network ACL changes affect subnets and can disrupt unrelated workloads. Select them only after mapping the subnet impact and the relevant indicators. Keep a record of the original network controls so that recovery is deliberate rather than guessed.

Isolation is not the same as eradication. Avoid immediately terminating an instance when the response team may need volatile evidence or when the host’s role is unclear. Preserve the instance and its attached storage according to the incident plan. Capture relevant snapshots or forensic data using approved procedures, record who performed each action, and protect the copies from modification. Do not browse or execute unknown files on an ordinary administrator workstation.

### Decide whether to repair or replace

After containment, determine what the finding represents. Identify the suspicious process or connection, the initial access path, affected software, credentials available to the workload, and any additional resources contacted. Malware scanning can add evidence, but a clean scan does not prove that the system is safe. Validate the image, startup configuration, instance role, user data, and deployment artifacts. Search for related findings in other instances and accounts, because a shared vulnerable image or stolen credential can affect a fleet.

If the team can identify and remove the cause with confidence, it may remediate the workload and validate it before restoring service. If unauthorized activity cannot be identified and stopped, AWS recommends terminating the compromised instance and replacing it as needed. A replacement should come from a known-good image and approved infrastructure definition. Rotate credentials that the instance could access, and review role permissions for unnecessary access. Reattaching the old instance to production because a health check passes does not demonstrate that persistence has been removed.

### Keep service continuity in the response plan

The response owner should coordinate with the service owner before containment when time permits. Identify whether a load balancer can drain the host, whether capacity exists elsewhere, and whether a database or queue depends on it. If an active threat is causing ongoing harm, containment may take priority over normal change approval. Document who accepted the availability impact and which emergency procedure authorized the action.

| Action | Security effect | Operational consideration |
|---|---|---|
| Restrictive security group | Blocks new traffic outside explicit allowances | Existing tracked connections may continue |
| Network ACL rule | Can block subnet traffic, including established flows | Applies at subnet boundary and may affect peers |
| Stop the instance | Halts workload execution | Loses live process state and may interrupt service |
| Replace from trusted image | Restores from a known baseline | Requires validated image, configuration, and data handling |

## How it works in practice

A response team receives an EC2 finding in the production account. The on-call analyst first confirms the account and Region, then records the finding JSON and identifies the instance owner. The team checks the deployment system and confirms that the instance is an application node, not a recently approved malware-analysis host. Flow Logs show repeated outbound connections to an unexpected address. CloudTrail shows no recent instance-role policy change, but this does not rule out application compromise.

The incident lead checks the service pool and asks the service owner to drain the node from the load balancer. A dedicated isolation group has already been prepared with a narrow path from the forensic subnet. The operator attaches that group, removes all other groups, and records the before-and-after configuration. Responders verify that new test connections are blocked. They separately assess whether an existing connection remains and apply a narrowly scoped network ACL block if the incident plan calls for it. They avoid changing the whole subnet’s rules without reviewing other hosts.

The team preserves relevant storage and diagnostic records, then examines the instance through its approved forensic workflow. Investigators find a vulnerable application component and evidence of unauthorized execution. Because they cannot establish that the host is free of persistence, they do not return it to the pool. They rotate the role-accessible secret, patch the application, build a replacement from the maintained image, and deploy it through the normal pipeline. The owner validates application behavior and security telemetry before traffic is restored.

A useful case log records the action, actor, timestamp, target resource, reason, and result. For example:

```text
14:08Z finding recorded: GuardDuty finding ID and instance ID
14:16Z node drained by service owner, pool capacity confirmed
14:21Z isolation security group attached, ordinary groups removed
14:25Z new external connection test denied
14:31Z forensic snapshot request approved under incident procedure
```

Keep the timeline factual. Label hypotheses as hypotheses. If a security group change fails, stop and check the target instance and Region rather than repeating the command against a broader resource set. A mistaken containment action can create a second outage and confuse the evidence.

:::predict The GuardDuty finding names one customer facing host, and the instance may contain evidence needed for investigation. Should the responder terminate it to stop communication?
The responder should first use the approved containment control to limit the host's network access, while recording its instance identity, current controls, finding, and timestamps. Termination would remove a live resource before the team decides what evidence it needs. The incident lead should coordinate service impact and preserve data through the approved procedure. Then investigators can assess activity and choose whether a clean replacement is safer. Verify containment from the resource configuration and relevant telemetry, and keep the replacement deployment separate from the suspected host.
:::

:::warning Common pitfalls
- **Terminating the host before assessing evidence needs.** Preserve data through the approved procedure, then decide whether replacement is safer.
- **Leaving another permissive security group attached.** Verify the complete association list after the isolation group is applied.
- **Assuming the security group closes every live flow.** Existing tracked connections may remain; consider the documented network ACL option when necessary.
- **Treating a successful malware scan as proof of clean state.** Correlate host evidence, image history, credentials, and related resources.
- **Restoring the original host after a basic health check.** Rebuild when persistence or root cause remains uncertain.
- **Forgetting workload dependencies.** Drain capacity and coordinate the service impact while containment proceeds.
:::

:::exam-lens Exam focus
- Use finding context and related telemetry to assess whether activity is expected.
- Select network isolation that limits new traffic while accounting for existing connections.
- Preserve evidence and record response actions before destructive remediation.
- Replace an instance when unauthorized activity cannot be reliably identified and stopped.
- Validate the replacement and service before declaring recovery complete.
:::

## Summary

- A GuardDuty finding is a lead for investigation and containment.
- Restrictive security groups block new traffic, while tracked connections may remain active.
- Isolation, evidence preservation, eradication, and recovery are separate decisions.
- A known-good replacement is safer when the compromised host cannot be trusted.
- Coordinate workload availability and keep a timestamped incident record.
