---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: en
title: "S3 performance, hybrid storage and data movement: Storage Gateway, DataSync and Transfer Family"
summary: "Get the best performance from Amazon S3 and connect on-premises environments with AWS Storage Gateway, DataSync and Transfer Family."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices design patterns: optimizing Amazon S3 performance"
    checked: 2026-11-23
    expect: ["prefix"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration.html
    title: "Configuring fast, secure file transfers using S3 Transfer Acceleration"
    checked: 2026-11-23
    expect: ["transfer acceleration"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-11-23
    expect: ["storage gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
    title: "What is AWS DataSync?"
    checked: 2026-11-23
    expect: ["datasync"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-11-23
    expect: ["sftp"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A film studio keeps raw footage on-premises and renders in AWS. Editors need to open files from a local share that is backed by cloud storage, uploads from remote crews in other continents are slow, and a partner delivers daily batches by SFTP to a server the studio no longer wants to patch. Ten petabytes of archive footage must also move to S3 over the coming months. You must pick the services for each flow.

## What you need to know

### How S3 scales

Amazon S3 stores objects (up to 5 TB each) in buckets. It scales request rates by **prefix**: the part of the key before the object name. An application can achieve thousands of requests per second per prefix, and it can spread across prefixes to raise the total, so a data lake with many prefixes can reach very high aggregate rates. S3 is strongly consistent for reads after writes and listings. You do not need random key prefixes for performance any more, but sensible partitioning (by date or tenant) still helps parallel access.

Performance techniques:

- **Multipart upload** splits large objects (recommended above 100 MB, required above 5 GB) and uploads parts in parallel, with retry of failed parts only.
- **Byte-range fetches** download parts of an object in parallel, or only the needed header.
- **S3 Transfer Acceleration** routes uploads through the nearest CloudFront edge location and then over the AWS backbone, which helps long-distance transfers to a bucket. It has a charge and is enabled per bucket.
- **Parallelism and the AWS CRT-based clients** use multiple connections to saturate the network.
- **S3 Select and Athena** retrieve only the needed data from objects.
- **CloudFront** caches objects close to readers.
- **S3 Express One Zone** is a high performance single-AZ class for latency-sensitive workloads with single-digit millisecond access, using directory buckets.
- **Mountpoint for Amazon S3** presents a bucket as a local file system for read-heavy workloads on Linux.

### Hybrid storage with AWS Storage Gateway

Storage Gateway connects on-premises applications to cloud storage through a local appliance (virtual machine, hardware appliance) or on EC2. Gateway types:

| Gateway | Presents | Backed by | Use |
|---|---|---|---|
| S3 File Gateway | NFS or SMB shares | S3 objects, with a local cache | File shares, backups, data lake ingest |
| Volume Gateway | iSCSI volumes | Cached or stored volumes with EBS snapshots in S3 | Block storage backups, DR |
| Tape Gateway | Virtual tape library | S3 and Glacier | Replace physical tape backup |

Local caching keeps recently used data on-premises for low latency. Use Storage Gateway when applications keep running on-premises and need a continuing connection to AWS storage.

### AWS DataSync

DataSync is a managed data transfer service for moving large amounts of data between on-premises storage (NFS, SMB, HDFS, object stores), other clouds and AWS storage (S3, EFS, FSx). A software **agent** at the source reads data, and DataSync handles scheduling, parallelism, encryption in transit, integrity checking and bandwidth throttling. It is faster than ad hoc copy tools, and fits one-time migrations and recurring replication. It can also transfer between AWS storage services.

### AWS Transfer Family

Transfer Family provides managed **SFTP, FTPS, FTP and AS2** endpoints that store data in S3 or EFS. Partners keep using their existing clients and the studio removes the server. Authentication can use service-managed users, Active Directory or a custom identity provider through API Gateway and Lambda. It supports VPC endpoints and fixed IP addresses with Elastic IPs.

### AWS Snow Family

For very large data sets or poor connectivity, AWS Snowball Edge devices are shipped to you, you load data and ship them back. The decision is a calculation: compare dataset size and available bandwidth. Moving 10 PB over a 1 Gbps link takes years, while Snowball Edge devices or a Direct Connect link can finish in months.

### Choosing

| Need | Service |
|---|---|
| Local share backed by cloud storage with a cache | Storage Gateway (S3 File Gateway) |
| One-off or scheduled bulk copy to S3, EFS or FSx | DataSync |
| Partners using SFTP or FTP | Transfer Family |
| Petabytes with weak network | Snowball Edge |
| Faster long-distance uploads to one bucket | S3 Transfer Acceleration |
| Real-time application access with low latency | S3 Express One Zone or EBS or FSx |

## How it works in practice

For the studio:

1. Deploy an S3 File Gateway VM on-premises with a 2 TB cache disk. Editors mount the SMB share. Files appear as objects in S3 for the render farm.
2. Enable Transfer Acceleration on the upload bucket, and have remote crews use the accelerated endpoint with multipart upload.
3. Create a Transfer Family SFTP server with a VPC endpoint, an Elastic IP and a service-managed user mapped to a folder in S3 for the partner.
4. Order Snowball Edge devices for the first 6 PB and use DataSync over Direct Connect for the remainder and for ongoing deltas.

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

Before ordering devices, calculate: 10 PB at an effective 800 Mbps is about 10 x 10^15 x 8 bits divided by 8 x 10^8 bits per second, roughly 1 x 10^8 seconds or more than three years. That is why a physical transfer is chosen for the bulk.

## Common pitfalls

- **Single-threaded uploads of large files.** Use multipart upload and parallelism.
- **Enabling Transfer Acceleration for same-Region clients.** It only helps over long distances, and costs extra.
- **Using Storage Gateway for a one-time migration.** DataSync or Snowball is the migration tool.
- **Treating S3 as a file system with POSIX locking.** Use EFS or FSx where needed.
- **Running a self-managed SFTP server.** Transfer Family removes patching and scales.
- **Ignoring the network math.** Dataset size divided by real bandwidth determines whether a physical transfer is needed.

## Exam focus

- Choose Storage Gateway, DataSync, Transfer Family, Snowball or Transfer Acceleration for the scenario.
- Apply S3 performance techniques: multipart upload, parallel requests, byte-range fetches, prefixes.
- Pick hybrid storage solutions for file, block and tape use.
- Determine storage that scales for the future with S3.
- Calculate transfer time to decide between network and physical transfer.

## Summary

- S3 scales by prefix and parallelism. Multipart upload and Transfer Acceleration speed up large and distant uploads.
- Storage Gateway keeps on-premises access to cloud storage with a local cache.
- DataSync moves large datasets with parallelism, integrity checks and scheduling.
- Transfer Family provides managed SFTP, FTPS, FTP and AS2 into S3 or EFS.
- Snowball Edge handles bulk data over weak networks.
- Always compute bandwidth against data size.
