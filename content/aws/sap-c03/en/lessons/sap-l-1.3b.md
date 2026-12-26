---
id: sap-l-1.3b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-1.3]
lang: en
title: "Hybrid data and workload placement: storage gateway, DataSync and edge operation"
summary: "File Gateway keeps local speed with S3 durability through caching. DataSync scheduling and throttling make constrained links usable for bulk movement. Processing should move to the data, not the data to the processing. Edge placement trades elasticity for latency and autonomy. Cache size and upload lag are the user experience metrics for gateway designs."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/Welcome.html
    title: "AWS Storage Gateway (AWS)"
    checked: 2026-12-10
    expect: ["storage gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
    title: "What is AWS DataSync (AWS)"
    checked: 2026-12-10
    expect: ["datasync"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/Welcome.html
    title: "Amazon FSx for Windows File Server (AWS)"
    checked: 2026-12-10
    expect: ["fsx for windows"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS)"
    checked: 2026-12-10
    expect: ["storage class"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts (AWS)"
    checked: 2026-12-10
    expect: ["outposts"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A media archive holds 400 TB of video on premises with a small local team. Editors in the studio need fast access to recent files, finance wants the archive protected off site, and a producer wants to process new footage with cloud transcoding. The network link is busy during the day and quiet at night. You need placement choices for existing data, new data and processing that respect both access speed and link capacity.
:::

## What you need to know

### Storage Gateway for local access with cloud durability

AWS Storage Gateway connects on premises applications to AWS storage through standard file, volume and tape interfaces. File gateway presents NFS or SMB shares backed by Amazon S3, caches frequently read files locally, and uploads new data asynchronously, which suits editors who need local latency with cloud durability. Volume gateway presents block storage backed by snapshots in S3, in cached mode for frequently accessed data or stored mode where the primary copy stays local and snapshots protect it in the cloud. Tape Gateway presents a virtual tape library backed by Amazon S3 Glacier storage classes for archive retention policies that expect tape style handling.

The gateway is a caching and replication decision, not magic capacity. Local cache size determines how much working data keeps local speed. Upload bandwidth and scheduling determine how quickly new data reaches S3, and asynchronous upload means the cloud copy lags the local write. Applications must be tested against latency behaviour of cache misses. Where the workload is a Windows file server with SMB and Active Directory integration needs, Amazon FSx provides a managed file route that also integrates with AWS services for backup to S3 and FSx snapshots. Choosing among these by protocol, identity integration and data durability requirement is the design skill the exam tests.

### DataSync for scheduled and ongoing data movement

AWS DataSync moves data between on premises storage, Amazon S3, Amazon EFS and Amazon FSx, locally, over the internet or over Direct Connect. It handles scheduling, bandwidth throttling, integrity checking and encryption in transit, and it can sync on a schedule or continuously for active datasets. For the media archive, nights are the transfer window: DataSync can move the day footage to S3 when the link is quiet, throttle to protect daytime traffic, and verify copied objects so a partial transfer is detected rather than discovered during a restore.

DataSync placement pairs with a clear source of truth rule. If editors keep writing locally while a sync runs, DataSync reconciles changed files on the next run, but applications that need immediate cross site consistency need a shared filesystem design, not a sync job. Data gravity also matters: once the archive is in S3, cloud processing such as transcoding and AI tagging reads locally in AWS and avoids moving petabytes back down the link for processing. The expensive mistake is repeatedly moving large data across a constrained link for processing that could happen beside the data in the cloud.

### Edge operation where local processing must continue

Some workloads belong at the edge because they must run without the WAN, because latency budgets are physical, or because data is generated faster than it can be shipped. AWS Outposts places AWS infrastructure and managed services in your facility, operated by AWS, for workloads that need local operation with a cloud control plane. AWS Local Zones and Wavelength move AWS presence closer to metro and carrier edge users, which is a placement decision for latency sensitive applications rather than a storage decision. Snow devices, where available, physically transport large datasets when network transfer is impractical, and current AWS guidance directs new customers toward DataSync for online transfers and Data Transfer Terminal for secure physical transfer, so availability must be confirmed before a design depends on a device.

Edge designs still need cloud discipline. Local systems need patching, logging shipment when the link returns, local backup before replication, and identity that can authenticate operators during an outage without a cloud round trip for every action. Capacity at the edge is finite and ordered in advance, unlike cloud elasticity, so the design states what degrades first when local demand exceeds local capacity. The exam expects this honesty: edge placement buys latency and autonomy at the price of capacity management and operational reach.

## How it works in practice

Put the editing shares on File Gateway with a cache sized for the active projects, and schedule DataSync for the archive transfer window. The command block lists DataSync tasks so the transfer schedule can be audited.

```bash
aws datasync list-tasks --region us-east-1
aws datasync describe-task --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

Step 1: classify the data by access pattern. Active edits stay local through the file gateway cache. Completed projects move to S3 through scheduled DataSync runs. Cold masters transition through S3 lifecycle rules to infrequent access storage classes after the retention window.

Step 2: size the gateway cache from measured working set, not from total archive size. Alert on cache miss rates and upload lag, because editors experience those two numbers as application speed.

Step 3: run transcoding in AWS beside the S3 copy. Send only finished derivatives back across the link, which protects daytime bandwidth and avoids paying transfer cost for intermediate data.

Step 4: test the failure behaviours. Disconnect the WAN during an edit session and confirm local editing continues. Restore a deleted project folder from the S3 copy and time the operation. Confirm what the team operates during an outage and what waits for link recovery.

### Comparison

| Pattern | Use when | Key limit to plan |
| --- | --- | --- |
| File Gateway cache | Local file access with S3 durability behind it | Cache size and upload lag shape user experience |
| Volume Gateway | Block storage semantics must stay on premises | Snapshot protection is asynchronous to cloud |
| Scheduled DataSync | Bulk movement fits a quiet window | No immediate cross site consistency |
| Cloud processing beside S3 | Large data would otherwise cross the link repeatedly | Egress and derivative return traffic still cost |
| Outposts or edge placement | Local operation must survive WAN loss | Finite local capacity ordered in advance |

### Worked review: align the movement schedule with the editor's working set

The 400 TB archive is not one access pattern. Editors repeatedly open a relatively small active set, while completed projects need durable off-site protection and new footage needs compute-heavy transcoding. Measure the active working set and current cache misses before sizing a File Gateway cache; choosing a cache from total archive size would be wasteful, while undersizing it would leave editors waiting on recalls. Schedule bulk DataSync movement for the quiet night window and review task completion and transfer errors before marking the copy complete. Keep the S3 copy and its lifecycle policy as the durable archive path, and process new footage beside that copy in AWS so intermediate media does not cross the busy daytime link. Return only approved derivatives to the studio and include that egress in the estimate. During validation, disconnect the WAN in a controlled rehearsal and observe which cached files remain available, then restore a deleted completed project from the cloud copy. The ticket is met only when local access, off-site protection, and processing throughput each have evidence.

:::predict Studio editors report misses on current projects while the daytime link is saturated, and finance requires an off-site copy of the 400 TB archive; which placement and transfer plan fits?
Keep the measured active working set in a right-sized File Gateway cache, schedule bulk DataSync movement to S3 during the quiet night window, and transcode beside the S3 copy in AWS. Verify cache miss and upload-lag behavior, task completion, restore evidence, and the cost of returning finished derivatives.
:::

:::warning Common pitfalls
- Assuming a file gateway makes the cloud copy synchronous, when uploads and cache behaviour are asynchronous.
- Scheduling bulk transfers during business hours on a busy link without throttling.
- Moving raw data to the cloud for processing and then moving intermediates back, instead of processing beside the data.
- Designing edge operation with no local authentication, patching or logging behaviour for outage periods.
- Ordering physical transfer devices without confirming current availability for new customers.
:::

:::exam-lens Exam focus
- Match the gateway type to protocol and durability needs, and size caches from the working set.
- Use DataSync schedules and throttling to respect constrained links and verify transfers.
- Place processing beside the largest data copy to avoid repeated wide area movement.
- State edge capacity, degradation order and outage behaviour explicitly.
- Confirm current availability before depending on physical transfer devices.
:::

## Summary

- File Gateway keeps local speed with S3 durability through caching.
- DataSync scheduling and throttling make constrained links usable for bulk movement.
- Processing should move to the data, not the data to the processing.
- Edge placement trades elasticity for latency and autonomy.
- Cache size and upload lag are the user experience metrics for gateway designs.
