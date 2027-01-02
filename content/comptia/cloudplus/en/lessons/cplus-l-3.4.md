---
id: cplus-l-3.4
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-3.4]
lang: en
title: "Patching, updates and the end of a resource's life"
summary: "Covers patch and update management by severity and version change, the data and billing consequences of each instance state, and the decommissioning steps that separate end of support from end of life."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/serverupgrade.html
    title: "Upgrade an EC2 Windows instance (AWS)"
    checked: 2027-01-02
    expect: ["an in-place upgrade operates on an existing instance"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "EC2 instance state changes (AWS)"
    checked: 2027-01-02
    expect:
      - "an instance enters the pending state when it is launched or when it is started after being in the stopped state."
      - "instance state description instance usage billing pending the instance is preparing to enter the running state."
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/patch-manager.html
    title: "AWS Systems Manager Patch Manager (AWS)"
    checked: 2027-01-02
    expect:
      - "aws doesn't test patches before making them available in patch manager."
      - "patch manager provides predefined patch baselines that you can use for your patching operations; however, these predefined configurations are provided as examples and not as recommended best practices."
  - url: https://learn.microsoft.com/en-us/azure/update-manager/overview
    title: "Azure Update Manager overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "flexible patching options : schedule updates within customer-defined maintenance for both azure virtual machines (vms) and azure arc-connected machines."
      - "use automatic guest patching to automatically apply updates to azure vms without requiring manual intervention."
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "Guide for Enterprise Patch Management Planning (NIST SP 800-40 Rev. 4)"
    checked: 2027-01-02
    expect:
      - "enterprise patch management is the process of identifying, prioritizing, acquiring, installing, and verifying the installation of patches, updates, and upgrades throughout an organization."
      - "preventive maintenance through enterprise patch management helps prevent compromises, data breaches, operational disruptions, and other adverse events."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Pinehurst Credit Union audit finding

An auditor at Pinehurst Credit Union samples the member services tier and records two findings in one afternoon. Six servers run an operating system release whose vendor support ended in the previous quarter, and one of them has been stopped since March with a note saying it was kept for a report. The stopped server is still generating a storage charge every month, and nobody can say whether its data is needed. The board wants the tier compliant before the next examination. The team's first decision is smaller than it looks: for each of those six machines, patch, upgrade, or retire.

:::

## A patch is a change with a deadline

NIST SP 800-40 describes enterprise patch management as a cycle of five steps: identify, prioritize, acquire, install, and then verify what was installed. Five verbs, and the last one is the one teams skip. Verification is where you find out that a patch landed on 214 of 220 nodes and the remaining six sit behind a load balancer the report never reached.

The same publication frames patching as preventive maintenance, a cost of doing business rather than an exception. That framing matters in a budget conversation: a patch window is not a project with a finish date, it is a recurring operating cost, and it competes with feature work every month.

Prioritization needs a source of truth for severity. Patch Manager reads the severity level that the software publisher reports for an update notice or a patch, and its documentation states that it does not derive severity from outside ratings such as the Common Vulnerability Scoring System or the National Vulnerability Database. If your prioritization model uses CVSS, map it yourself rather than assuming the tool did it.

One warning belongs in every plan. The Patch Manager page states that AWS does not test a patch before offering it in the service. The fix is published by the operating system vendor and not validated by the cloud provider, so the test ring described below is not optional overhead.

## Minor updates, service packs and major upgrades

A minor update stays inside the same major version: a security fix, a service pack, a point release. Patch Manager installs service packs on Windows and minor version upgrades on Linux. A major upgrade moves to a new release with a different support timeline, and Patch Manager does not do it at all. Its documentation names the boundary: Windows Server 2016 to 2019, or Red Hat Enterprise Linux 7 to 8, are outside its scope.

A major version change needs its own test and rollback plan. For Windows Server on EC2, check whether the source and target versions, roles and applications support an in-place upgrade. If they do, test that path on a copy. For a side-by-side migration, deploy a new image, transfer settings and data, verify the application and switch traffic. Keep the old fleet until the rollback window closes.

Testing works as a sequence of rings. The canary ring is small and runs first, the second ring covers a representative slice, and the last ring is everything else. The window has to fit the slowest ring, not the average one. Here is the arithmetic for a 220 node fleet, 12 minutes per node, 8 nodes in parallel:

```text
batches = nodes / parallel
        = 220 / 8
        = 27.5, rounded up to 28 batches

window  = batches x minutes_per_node
        = 28 x 12
        = 336 minutes
        = 5 hours 36 minutes
```

```yaml
# maintenance window for the member services ring
window:
  ring: 1
  name: memberservices-canary
  start: "2027-01-10T01:00:00Z"
  duration_hours: 2
  targets: 6
  reboot: automatic
  rollback: restore-from-snapshot
```

A five hour 36 minute window is honest arithmetic and an unreasonable ask for a member facing service. The usual answers are to patch a larger fraction of the fleet in parallel, or to split the fleet into rings on different nights. Both change the plan; neither changes the fact that the window is measured rather than guessed.

Azure Update Manager covers the same ground with a different vocabulary. It schedules updates inside maintenance windows that the customer defines, for Azure virtual machines and for Arc connected machines in other environments, and it offers automatic guest patching so that updates apply to Azure virtual machines without manual intervention. It also supports hotpatching for critical updates without a restart, periodic assessments every 24 hours, and updates published through Windows Server Update Services or Linux package repositories.

## What a stopped or terminated instance still costs

Life cycle management is where cost and data loss meet. An EC2 instance moves through states, and the billing column is not intuitive. A running instance is billed. An instance that is stopping, stopped or shutting down is not billed for instance usage, and one that has been terminated cannot be started again. The documentation also notes that some resources keep charging whatever the instance state, and names EBS volumes and Elastic IP addresses as examples.

| State | What it means | Instance usage billed | Data consequence |
|---|---|---|---|
| Pending | Preparing to enter the running state after launch or start | No | None |
| Running | Ready for use | Yes | None |
| Stopping | Preparing to stop | No | Instance store data is not preserved across a stop and start |
| Stopped | Shut down and not usable, can be started again | No | EBS volumes persist and still bill |
| Shutting down | Preparing to terminate | No | None |
| Terminated | Permanently deleted, cannot be started | No | Root and attached volumes depend on the delete setting |

The Pinehurst server that has been stopped since March is the classic case. Its compute charge is zero, which is why nobody noticed it, and its EBS volumes have been billing every month since. The same page notes that reserved instances that applied to a terminated instance continue to be billed until the end of their term, so terminating a resource does not always end the commitment behind it.

## Ephemeral and persistent data decide what a rebuild costs

The distinction that drives most patching decisions is whether the data survives the operation. Ephemeral storage is tied to the instance: instance store volumes are lost when an instance is stopped and started, because the instance may land on different hardware. Persistent storage outlives the instance: an EBS volume, an Azure managed disk, a shared file system or an object bucket.

That has two consequences. First, a rebuild is cheap for a stateless tier and expensive for anything holding state in the wrong place. A server that writes uploads to EC2 instance store will lose them on the next stop, so the upgrade plan has to move that data first or accept the loss. Second, a stopped instance is not a data protection strategy. The volume is still there and still costs money, but it is also still exposed to the same account, the same region and the same deletion risk as the production data.

Containers sharpen the same point. A container image is rebuilt from a definition, and its writable layer disappears with the container. Anything that must survive belongs in a mounted persistent volume, which is also the reason a container platform can patch by replacing containers rather than by patching inside them. For a fleet built that way, the patch is a new image tag and a rolling replacement, and the window is measured in minutes rather than in hours.

## End of support is a date, end of life is a decision

End of support is a published date: after it, the vendor stops shipping fixes, and a vulnerability found later stays unfixed. End of life is the point where the organization stops running the thing, which is a decision with a date attached. Between the two sits a risk that grows with every month of delay, and an audit finding that grows with it.

Decommissioning is a sequence, not a delete button. Inventory the resource and its dependencies, including the DNS records, the load balancer targets and the backup jobs that still point at it. Decide what happens to the data: export it, archive it, or delete it under the retention rule that applies. Remove access by disabling the identity, the keys and the service accounts that reached it. Then delete the resource and its volumes, and confirm that the recurring charges stop. Finally, keep the evidence: the date, the approver, the data disposition and the cost line that disappeared.

That last step is what turns a clean-up into an auditable retirement. It also catches the commitments that outlive the resource. A reserved instance bought for a server that no longer exists is a line item that a finance review will find six months later, and the answer to "why are we still paying for this" is easier to write at decommissioning time than at renewal time.

:::exam-lens Version change, state change, life cycle

Three things here look like maintenance and are not. The first is the size of the change: a minor update or service pack stays inside a release and can be automated, while a major upgrade crosses a support boundary and requires a supported upgrade or migration path. The second is the resource state: a stopped instance costs nothing for compute, still costs for its volumes, and has lost any instance store data. The third is the life cycle decision: end of support is a vendor date, end of life is yours, and decommissioning needs a data disposition and evidence record. The common wrong turn is assuming a patch tool performs a major upgrade, or that a stopped instance protects its local disks.

:::

:::warning The stopped server that is still paying rent

A team stops a development server before a holiday, intending to start it again in January. Nobody starts it. The compute charge disappears from the report, so the resource drops off the cost review, while the attached volumes and any reserved instance commitment keep billing. Months later a cleanup finds stale credentials, unpatched software and data nobody can identify. Set an owner and an expiry date on any instance you stop.

:::

## Back to the audit finding

Pinehurst accounts for all six servers. After the owner confirms the retention policy, the team archives the stopped server’s records, verifies the archive and deletes the old volumes. Two workloads move to a managed platform, freeing two more servers for retirement. The remaining three servers get a new image. The team tests it on one server on Tuesday night and schedules the last two after checking the canary results.

The examination report records the dates, the approvers and the cost lines that stopped. The next finding is already predictable: the fleet will need another upgrade before the next audit cycle, and the calendar entry exists now, which is the difference between a maintenance program and a scramble.
