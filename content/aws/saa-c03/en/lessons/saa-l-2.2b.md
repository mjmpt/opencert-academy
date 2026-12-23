---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: en
title: "Disaster recovery strategies: RPO, RTO and the four DR patterns"
summary: "Choose a recovery strategy and verify its recovery point and service restoration time during a Regional exercise."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief The scheduling service has one hour to recover
A hospital group runs appointment scheduling in Frankfurt. The business sets a recovery point objective of five minutes and a recovery time objective of one hour for a Regional outage. The current backup runs nightly and remains in Frankfurt. The recovery owner must select a strategy, measure one restored appointment from end to end and tell reception staff when accepting new bookings is safe.
:::

## Define the two clocks before designing the recovery site

The recovery point objective (RPO) is the amount of data loss the business can tolerate, expressed as time before the disruption. If the simulated outage begins at 14:00 UTC, the five-minute target calls for recovering changes through at least 13:55. A record created at 13:57 in the recovery database is useful evidence only if earlier transactions are intact too. Put ordered markers in the training data, then check the latest recoverable point and look for gaps. Include both appointment details and any related events needed to finish an appointment.

The recovery time objective (RTO) is the allowable elapsed time from interruption to restoration of an agreed level of service. Start its clock at 14:00 in the same example, even if an operator only notices the alarm at 14:06. The recovery time includes detection, decision, resource preparation, application checks and the client's return to service. Record the first time that an agreed booking workflow completes from the recovery Region under the required load. A database marked available is one step on that timeline.

Write down the scope of each objective. A booking service may be allowed to defer reminder emails for half a day, while it has only an hour to restore appointments. The reminder queue then has its own recovery requirement and replay procedure. For a Regional outage, the recovery team also needs a copy of the infrastructure definition, application image, identity configuration and runbook that is available from the recovery environment.

## Decide how much must already be running

Use the [AWS disaster recovery whitepaper](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) to compare four arrangements. Actual RTO and RPO depend on the workload. Use measurements from exercises to decide whether the implementation meets the targets.

| Strategy | What is present before the incident | Work required to serve users |
|---|---|---|
| Backup and restore | Recoverable data and a way to recreate the stack | Restore data, deploy the environment and test the application before directing users to it |
| Pilot light | Replicated data and the core infrastructure needed to receive it | Deploy or start the application components, make the recovered data available, and scale |
| Warm standby | A complete environment running at reduced capacity | Adapt data access for the recovery scenario and scale capacity for production demand |
| Multi-site active/active | Multiple sites already handle production traffic | Redirect capacity and traffic as required, using the established write and consistency design |

A pilot light leaves application components that must be activated before the site can process requests. A warm standby can already handle requests at reduced capacity. In a single-writer database design, the standby may be able to run reads and health checks with the normal writer still in the primary Region. When classifying the complete standby, check how the workload's required write path will be available. A replica that must be promoted before any booking can be accepted is still a recovery dependency worth timing. Multi-site active/active requires explicit ownership of writes or a data layer that supports the application's concurrency model. Sending traffic to two Regions by itself does not solve concurrent changes to the same appointment.

For the hospital, compare the cost of the standby fleet with the timing evidence from pilot light. If the team has already replicated data and can deploy capacity in 20 minutes during a practice run, time the rest of the workflow as well. A ten-minute decision, a ten-minute data recovery and twenty minutes of client checks leave the exercise at exactly one hour. Flow those timings into a runbook with an owner for each decision. Keep a reduced-capacity standby if the pilot light activation behaves too slowly or inconsistently in repeated rehearsals.

AWS Elastic Disaster Recovery continuously replicates source server data into a staging area and can launch recovery instances when needed. It helps when the recovery unit is a server. Measure the dependencies of the recovered server stack, including its access to shared services and how traffic reaches it. AWS Backup can automate scheduled backup and supported copy or restore operations. Replication keeps copies current, which can also propagate a mistaken deletion. Recovery points provide a historical state for the team to inspect and restore.

## Read the restore test record and check the application

AWS Backup [restore testing](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) can schedule restores from recovery points for supported resources. It records the jobs and their completion times. Separate optional validation can report whether the restored data passed your checks. If you have an existing restore testing job in a sandbox, use the same Region as the job to inspect it. The command below uses the [AWS CLI reference](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html) and projects selected fields. Replace the illustrative job ID. This is a read-only operation.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

Record the job creation and completion timestamps. Then inspect the validation result, when one was submitted, alongside the actual data checks. Run those checks against the isolated restored resource before the validation window ends and the test resources become eligible for cleanup. Use synthetic appointment data. Confirm that known marker records are present, that the scheduling application can open them, and that a disposable booking can be created and read back if the test resource supports that operation. Keep the recovered record timestamp and the time of the successful booking in the exercise record.

If the job succeeds and validation fails, use the validation evidence to decide whether the problem is data selection, a missing dependency or application configuration. A test job can also fail before any application check runs. In that case, gather the restore job error and compare the required resource configuration and recovery point with the next attempt.

## Calculate the result of a Regional exercise

This simulated exercise applies the AWS disaster recovery patterns to the hospital ticket. The timestamps represent observations from one fictional rehearsal. They do not predict AWS service recovery times.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "Measure the two recovery objectives",
  "caption": "Simulated hospital rehearsal based on the AWS disaster recovery whitepaper.",
  "trademark": "AWS is a trademark of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {"id": "outage", "label": "Outage", "sub": "14:00 UTC"},
    {"id": "data", "label": "Verify recovery point", "sub": "13:56 UTC"},
    {"id": "ready", "label": "Open recovery endpoint", "sub": "14:46 UTC"},
    {"id": "client", "label": "Complete client booking", "sub": "14:52 UTC"}
  ],
  "steps": [
    {"label": "Start the RTO clock", "note": "The interruption begins at 14:00 UTC. Keep detection and approval time in the measurement.", "activeNodes": ["outage"]},
    {"label": "Measure the recovered data", "note": "The verified recovery point is 13:56 UTC. The four-minute gap meets the five-minute RPO.", "activeNodes": ["data"]},
    {"label": "Check the recovery endpoint", "note": "At 14:46 UTC the team verifies a write in the recovery Region and enables traffic cutover.", "activeNodes": ["ready"]},
    {"label": "Measure restoration", "note": "At 14:52 UTC the external probe completes a booking at the agreed service level. The 52-minute RTO meets the one-hour objective.", "activeNodes": ["client"]}
  ]
}
```

Before routing users, check the selected point in time, the writable endpoint and the surviving dependencies. Rehearse the Route 53 change from a client that uses its normal DNS resolver. Some clients can have their previous DNS answer cached. Also review how operators will prevent appointment writes to the former primary after the outage and reconcile any already accepted writes before routing traffic back. Site readiness includes application capacity, relevant Regional service quotas and any partner access controls on the recovery path.

If a later exercise restores service in 43 minutes with a recovered point at 13:52, the result meets the one-hour RTO and misses the five-minute RPO by three minutes. The team should investigate the gap between the latest available copy and the outage. Buying more web capacity could improve the time to serve traffic, while the stale recovery point calls for work on data capture and recovery instead.

:::exam-lens Match cost and recovery work to the requirements
When the question permits hours to recreate a stack, identify whether scheduled recovery points meet the data loss target. For a tighter service target, ask which components already run at the recovery site and which must start or scale. Measure the recovered data and a completed client workflow against their separate objectives.
:::
