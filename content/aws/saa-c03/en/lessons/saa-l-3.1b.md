---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: en
title: "S3 performance, hybrid storage and data movement: Storage Gateway, DataSync and Transfer Family"
summary: "Separate ongoing hybrid access, partner transfers and bulk migration, and validate Amazon S3 performance and transfer throughput."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief One studio has four data movement problems
A film studio still edits footage from an on-premises file share. Remote crews upload clips from other continents, a partner sends a daily SFTP package, and the archive team needs to transfer ten petabytes. The operations ticket calls for evidence of completion on each path. The most recent footage must be available to render jobs before the full archive finishes copying.
:::

## Identify what each client is trying to do

| Workload | Candidate | What the studio must verify |
|---|---|---|
| Editors keep using a local share with cloud-backed objects | S3 File Gateway | Cache behavior, upload completion and file access from the local clients |
| Remote crews upload large objects to one supported general purpose bucket | S3 Transfer Acceleration and multipart upload | Elapsed time, completion rate and cost compared with the standard route |
| Partner sends an SFTP package using its existing client | AWS Transfer Family | Endpoint reachability, identity mapping and arrival under the assigned location |
| Copy a large archive over the available network | AWS DataSync | Effective throughput, file count, permissions and verification results |
| Network capacity is insufficient for the planned deadline | Increased connectivity or an eligible physical transfer option | Availability, measured ingest rate, handling time and verification |

S3 File Gateway exposes a share through NFS or SMB and uses S3 object storage with a local cache. Plan who changes the files on that path and when cloud consumers should expect a completed object. A Gateway share does not make object writes made directly in S3 identical to concurrent edits on a local file server. For other storage interfaces, Volume Gateway presents iSCSI block volumes and Tape Gateway presents a virtual tape library. Select the interface the existing system actually uses, then rehearse access to a sample of restored content.

AWS Transfer Family handles the partner's SFTP connection. Confirm which protocol, endpoint type, identity provider and storage service are compatible. For example, an AS2 server uses S3 storage and a VPC-hosted endpoint. The studio's SFTP server can use an S3 destination with an identity and mapped directory for the partner. Check that the partner can upload to its assigned path and that the ingestion team can find the complete expected files. Test a rejected destination path with a disposable training identity and resolve its permissions before onboarding production users.

## Tune S3 performance to match the request pattern

Use key prefixes that let workers read different groups of objects in parallel. S3 provisions throughput as request demand grows. The service documentation gives baseline request rates per partitioned prefix, including at least 3,500 write-related requests per second or 11,000 GET or HEAD requests per second. New traffic can outpace initial scaling and return HTTP 503 Slow Down responses. Gradually increase concurrency in a representative exercise and monitor data volume, response time and retries. Use retries with backoff and jitter so several clients do not surge again together.

Multipart upload permits different parts of a large object to upload independently and in parallel. Retry the failed part if an upload interrupts. Current AWS documentation gives a 5 GB limit for a single PUT and a 48.8 TiB maximum multipart object size in its multipart limits table. Check the supported part size and total number of parts for the transfer client, and keep enough disk or memory capacity to handle concurrent parts. Consider a bucket lifecycle rule to abort incomplete multipart uploads after an appropriate retention period. Valid throughput results should distinguish one completed object from partial parts that are still in flight.

Byte-range GET requests can fetch only the bytes the reader needs. If data is structured for analytics, evaluate a query engine that can read the relevant dataset, such as Athena. Amazon S3 Select remains available for customers already using it. AWS no longer offers the feature to new customers. When consumers need a shared POSIX or SMB file system instead of object reads, test a service that supports their file semantics.

## Compare the standard and accelerated upload paths

The [AWS S3 Transfer Acceleration guide](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) shows how the AWS CLI S3 setting `use_accelerate_endpoint` selects the accelerate endpoint. Adapt the separate-profile approach for a sandbox where Transfer Acceleration is already enabled. Replace the illustrative bucket and provide a disposable sample. The profiles must have sandbox credentials and should select the same bucket Region. The configuration commands change only the two named local profiles. The copy commands write two training objects.

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

Run the test from the remote location where crews report slow uploads. Hold the source file, bucket, client, link and CLI settings other than acceleration constant. Alternate the order over several runs since background traffic can change the observed speed. Verify that both destination objects have the expected size and integrity. Transfer Acceleration has a cost and varies in benefit by path. Retain the measured upload times and the charge estimate before adopting the accelerated profile.

## Size the archive migration from effective throughput

DataSync can move data on a schedule between supported locations. Verify whether the task needs an agent and choose a compatible task mode. Enhanced mode can overlap listing, preparation, transfer and verification. Basic mode runs the stages sequentially and has item-count quotas. On-premises NFS, SMB, or HDFS sources need the appropriate agent for Enhanced mode. Start with a production-like directory sample that includes nested paths and many small files. Record transfer and verification results, estimate the object count, and budget for the final incremental run after the primary copy.

Suppose the archive contains ten decimal petabytes and the studio's link delivers an effective 800 megabits per second to the migration service. Divide the total bytes times eight by bits per second. The transfer would take about one hundred million seconds, or 3.17 years of continuous use. At an effective 25 gigabits per second, the payload alone would take about 37 days. Allow additional time for listings, small file overhead, source reads, failed jobs, data verification and the deltas created while production continues. Prioritize unrendered footage so the next delivery does not wait for older archives.

AWS Snowball Edge is limited to existing customers under AWS's availability change. A new customer can evaluate a higher-throughput connection, a partner migration offering, or an available AWS Data Transfer Terminal facility. A terminal is a reservable site where the customer brings their own data storage devices and uses high-speed access to AWS. Check the current access requirements. AWS documentation limits direct availability to AWS Enterprise Support customers and directs others to AWS Support. For a terminal move, include transport and data staging time as well as upload time.

:::exam-lens Match the interface, transfer pattern and deadline
Storage Gateway serves ongoing hybrid access. DataSync transfers a dataset between supported locations. Transfer Family serves a partner's transfer protocol. Multipart upload and Transfer Acceleration address individual upload performance. Use the application's effective transfer rate and current product availability to choose a migration path.
:::
