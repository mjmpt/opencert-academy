---
id: soa-l-1.3
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-1.3]
lang: en
title: "Tuning Amazon EBS volumes for performance"
summary: "EBS volume types, the IOPS and throughput that each type provides, and how to find and fix a storage bottleneck on an EC2 instance."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-08
    expect: ["gp3", "throughput", "iops"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/viewing_metrics_with_cloudwatch.html
    title: "View CloudWatch metrics for your instances"
    checked: 2026-12-08
    expect: ["CPUUtilization", "AWS/EC2"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Statistics-definitions.html
    title: "CloudWatch statistics definitions"
    checked: 2026-12-08
    expect: ["average", "percentile"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A nightly reporting job on an EC2 instance now takes five hours instead of two. The application team says the instance is "too small" and asks for a bigger type. Before the change window, you check the metrics. CPU is at 25 percent on average. The disk queue is long, and the volume that holds the report data is a general purpose volume that was sized for a much smaller dataset. Your ticket is to find the real bottleneck, decide whether a bigger instance or a different volume is the right fix, and prove the result after the change.
:::

## What you need to know

### Storage is often the real bottleneck

Performance has four common limits: CPU, memory, network and storage. A low CPU average does not mean the instance is fast enough. A job that reads and writes many small blocks can wait on the disk for most of its runtime while the CPU sits idle. The first step is to measure, not to guess. Look at the storage metrics next to the CPU metrics, and find out which limit the job actually reaches.

Amazon EBS volumes are network-attached block storage. Their performance depends on the volume type, the size you chose, the provisioned values and the instance the volume is attached to. A bigger instance does not fix a slow volume. A faster volume does not fix a CPU-bound application.

### EBS volume types

The EBS documentation groups volumes into SSD-backed types and HDD-backed types. SSD types suit workloads where the number of input and output operations per second (IOPS) matters, such as databases and boot volumes. HDD types suit large sequential reads and writes, such as log processing and big data.

The main SSD types are:

- **General Purpose SSD (gp3)**: a balance of price and performance. You can set IOPS and throughput separately from the volume size, which makes gp3 the usual starting point for new workloads.
- **General Purpose SSD (gp2)**: an older generation where IOPS grows with size. Many teams migrate gp2 volumes to gp3 because gp3 gives more control at a lower price per unit.
- **Provisioned IOPS SSD (io2)**: for workloads that need a high, steady number of IOPS and consistent latency. You pay for the IOPS you provision.

The documentation lists these as SSD-backed volume types, and it describes gp3 and io2 as the types that let you set IOPS and throughput directly. Read the current table on the page before you choose a type, because the limits change by Region and by size.

Throughput is the amount of data per second, usually in MiB/s. IOPS counts the operations per second. A workload with large sequential reads needs throughput. A workload with many small random reads needs IOPS. The same disk can be the limit in one case and not in the other, so match the setting to the pattern.

### The instance limit

An EBS volume is attached to an instance, and the instance has its own limit on how much EBS traffic it can carry. The EBS documentation says that to use the IOPS provisioned on a volume fully, you should use EBS-optimised instances. An instance can be the limit even when the volume is fast. Check the instance type's EBS limits before you increase the volume settings, or you will pay for performance the instance cannot use.

### Reading the right metrics

The volume metrics in CloudWatch show the operations, the bytes read and written, and the queue length. The most useful signals are these: a high queue length with low IOPS means the volume is saturated; a high IOPS value at the volume limit means you need more provisioned IOPS or a different type; a low value with a slow job points to the application or to a lock. Use the Average statistic for typical load, and a Maximum or a percentile when you care about spikes, because an average hides short stalls.

For the instance, the `CPUUtilization` metric in the `AWS/EC2` namespace shows the processor load. Compare it with the storage metrics in the same time window. The comparison answers the question the application team asked: is the instance too small, or is the storage too slow?

### Comparing fixes

| Symptom | Likely limit | Fix to try first |
|---|---|---|
| Low CPU, long disk queue | Volume IOPS or throughput | Raise provisioned IOPS or throughput on gp3, or change to io2 |
| High CPU, disk idle | Application or processor | Larger instance or code change |
| Volume at the limit, instance fine | Volume settings | Change volume type or settings |
| Instance EBS limit reached | Instance type | Choose an instance with more EBS bandwidth |

## How it works in practice

The team measures before changing anything.

1. Check CPU and the volume metrics for the job's window, on the Friday before the change. Note the average, the peak and the queue length.
2. Compare the numbers with the volume type and its provisioned values, and with the instance's EBS limit.
3. Change only the setting that is the limit. In this case the volume is saturated, so raise the throughput of the gp3 volume.
4. Measure again on the next run, and compare the job time with the baseline.

With the AWS CLI v2:

```bash
aws ec2 describe-volumes \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,Size:Size,Iops:Iops,Throughput:Throughput}'

aws ec2 modify-volume \
  --volume-id vol-0123456789abcdef0 \
  --throughput 500
```

The `describe-volumes` output shows the current type and values. The `modify-volume` command changes the provisioned throughput of a gp3 volume without detaching it. After a modification, the volume goes through an optimisation state. Check its progress with `aws ec2 describe-volumes-modifications --volume-ids vol-0123456789abcdef0`, and wait until it reports completed before you read the new performance numbers.

Verify the change with the metrics, not with the setting alone. Look at the volume's queue length and throughput during the next nightly run. If the queue is still long and the throughput is at the new limit, the next step is a higher setting, or io2 for steady, high IOPS. If the throughput is well below the limit, the bottleneck has moved, perhaps to the application.

### Pitfalls of the bigger instance

The application team asked for a bigger instance. A bigger instance costs more, and it does not raise the limit of a saturated gp3 volume. Show the team the storage numbers first. If CPU and memory are both low, the instance size is not the problem.

:::warning Common pitfalls
1. **Resizing the instance without measuring storage.** The job may stay slow because the volume is the limit. Measure both.
2. **Using an average to judge a stall.** Short stalls disappear in an average. Look at the maximum or a percentile too.
3. **Raising the volume setting above what the instance can use.** The instance's EBS limit caps the result. Check the instance type first.
4. **Choosing gp2 for new work.** gp3 gives separate control of IOPS and throughput. Choose gp3 unless the workload needs io2.
5. **Changing several settings at once.** You cannot tell which change helped. Change one setting, measure, then decide.
:::

:::exam-lens Exam focus
- Identify whether a workload is limited by IOPS, throughput, instance EBS bandwidth or CPU, using the metrics.
- Choose an EBS volume type for a workload with random small I/O or large sequential I/O.
- Explain why an EBS-optimised instance matters when the volume has provisioned IOPS.
- Modify a gp3 volume's performance settings and verify the result with metrics.
- Explain why an average can hide a performance problem.
:::

### Use wait evidence to test the resize proposal

An order API slows after a release. At peak, response time rises from 180 ms to 2.4 seconds, database load rises from 3 to 14 average active sessions, and CPU remains around 35 percent. The application team argues for a larger database class because load increased. The database team sees a large lock wait category and one update statement appearing at the top of the SQL load view. A competing explanation is that storage reads became slow, while another is that a connection pool opened too many sessions. CPU alone does not settle the question. Filter the incident window by wait event and compare the same weekday before the release. A dominant lock wait coupled with a new update statement supports transaction contention. If instead I/O waits dominate and the query list shows broad scans, investigate query behavior and storage. If the instance is mostly idle but application latency remains high, inspect connection and network evidence outside the database.

Database load is an average count of active sessions, including sessions running and sessions waiting. It is not a percentage utilization measure and it does not identify a cause by itself. A value above the number of vCPUs can indicate queued work, but the wait breakdown explains whether sessions are waiting for CPU, locks, or another resource. Read the timeline and grouped dimensions together. The top SQL statement can be a symptom or a contributor; a frequently executed cheap query may rank highly by total load, while one blocked update may be more operationally important. Compare its behavior before and after the release.

A sound finding names the interval, baseline, dominant wait category, and statement identifier or normalized statement shown by the tool. Include the number of active sessions and CPU context, but do not claim that a wait category proves the exact code defect. For example, lock waits establish contention, not which transaction should be redesigned. Coordinate with the application owner to map the statement to the release change and inspect transaction boundaries using approved diagnostics. Avoid copying sensitive SQL literals into a broad incident channel. Use the query identifier and approved access controls for detailed investigation.

Retention and window selection matter. If the incident began outside retained history, do not imply that a missing graph means no database load. Choose a window that captures the onset and recovery, then compare it with a normal period of similar traffic. A low traffic baseline can make a routine peak appear exceptional. If the issue is intermittent, inspect narrower windows around customer reports and retain enough context to see what happened before and after. Keep timezone and period resolution consistent between the incident and baseline.

Resizing can help when evidence shows CPU saturation or another capacity limit. It does not remove a lock held by a long transaction, and it may simply allow more sessions to contend at once. Make the resize decision after the wait evidence and workload context are written down. If an immediate capacity change is needed for service restoration, treat it as a mitigation, record the uncertainty, and schedule a follow-up to verify whether the underlying wait pattern changed. This separates service recovery from root-cause claims.

:::predict After a release, database load rises to 14 sessions while CPU is 35 percent; Performance Insights shows dominant lock waits and a new update statement. What is the supported first finding?
Report lock contention associated with the new update statement as the leading evidence, then map it to the release and inspect transaction behavior. The observations do not support CPU saturation as the reason to resize.
:::

## Summary

- Measure CPU and storage together before choosing a fix.
- gp3 lets you set IOPS and throughput separately, and it is the usual starting point.
- io2 suits steady, high IOPS workloads.
- Throughput suits large sequential I/O. IOPS suits many small operations.
- The instance has its own EBS limit, which can cap a fast volume.
- Change one setting, measure the next run, and then decide.
