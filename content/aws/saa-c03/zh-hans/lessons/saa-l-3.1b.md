---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: zh-hans
title: "S3 性能、混合存储与数据迁移: Storage Gateway、DataSync 与 Transfer Family"
summary: "区分持续混合访问、合作伙伴传输和大规模迁移，并验证 Amazon S3 性能与传输吞吐量。"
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

:::brief 一个工作室面临四项数据移动难题
一家电影工作室仍在本地文件共享上剪辑素材。远程团队从其他大洲上传片段，合作伙伴每天发送 SFTP 数据包，归档团队需要迁移 10 PB 数据。运维工单要求每条路径都有完成证据。最新素材必须在完整归档复制完成前可供渲染作业使用。
:::

## 明确每个客户端要完成的任务

| 工作负载 | 候选方案 | 工作室需验证的内容 |
|---|---|---|
| 剪辑人员继续使用云端支撑的本地共享 | S3 File Gateway | 缓存行为、上传完成与本地访问 |
| 远程团队向受支持通用存储桶上传大对象 | S3 Transfer Acceleration 与分段上传 | 相对标准路径的耗时、完成率与成本 |
| 合作伙伴使用现有客户端发送 SFTP 包 | AWS Transfer Family | 端点可达性、身份映射与落盘路径 |
| 通过可用网络复制大型归档 | AWS DataSync | 有效吞吐量、文件数、权限与校验结果 |
| 网络容量不足以满足期限 | 更高带宽连接或符合条件的物理传输选项 | 可用性、实测摄取速率、搬运时间与校验 |

S3 File Gateway 通过 NFS 或 SMB 暴露共享并配合本地缓存使用 S3。需规划谁修改文件以及云端消费者何时读取完整对象。Gateway 共享不会使直接写入 S3 与本地文件服务器并发编辑完全等价。其他接口包括 iSCSI 的 Volume Gateway 和虚拟磁带库的 Tape Gateway。

AWS Transfer Family 处理合作伙伴的 SFTP 连接。确认协议、端点类型、身份提供商和存储服务兼容。例如 AS2 服务器使用 S3 和 VPC 托管端点。上线前用临时身份测试被拒绝的目标路径。

## 调整 S3 性能以匹配请求模式

设计键前缀以便工作进程并行读取不同对象组。文档给出每个分区前缀至少 3,500 次写入/秒或 11,000 次 GET/HEAD/秒的基准速率。新流量可能快于初始扩缩容并返回 HTTP 503 Slow Down。请逐步增加并发并使用带抖动的退避重试。

分段上传（multipart upload）允许大对象各分片独立并行上传，中断时仅重传失败分片。当前 AWS 文档列出单次 PUT 上限 5 GB、分段上传最大对象 48.8 TiB。配置生命周期规则以中止未完成的分段上传。

字节范围 GET 可只取所需字节。对于结构化分析数据可评估 Athena 等查询引擎。Amazon S3 Select 仍可供现有客户使用，但不再面向新客户开放。需要共享 POSIX 或 SMB 文件系统时请测试对应服务。

## 对比标准与加速上传路径

[AWS S3 Transfer Acceleration 指南](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) 展示了如何使用 `use_accelerate_endpoint` 选择加速端点。在已启用加速的沙盒中用独立配置文件对比，替换示例桶并提供相同区域内的测试样本。

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

从报告缓慢的远程站点执行，保持文件、存储桶、客户端和链路不变并多次交替顺序。核实两个对象的大小和完整性，保留实测时间与费用估算。

## 按有效吞吐量估算归档迁移

DataSync 可在受支持位置间按计划移动数据。确认是否需要代理并选择任务模式。Enhanced mode 可重叠列出、准备、传输与校验；Basic mode 顺序执行且存在条目配额。先用代表性样本测速并预留最终增量同步时间。

十进制 10 PB 在有效 800 Mbps 链路下约需一亿秒（连续 3.17 年），在有效 25 Gbps 下仅有效载荷也约需 37 天。另加列出、小文件开销、校验和期间新增增量时间，并优先迁移未渲染素材。

按 AWS 可用性变更，AWS Snowball Edge 仅限现有客户使用。新客户可评估更高吞吐链路、合作伙伴方案或可用的 AWS Data Transfer Terminal。文档将直接可用性限于 AWS Enterprise Support 客户，其他客户需联系 AWS Support。计划中应计入运输与暂存时间。

:::exam-lens 匹配接口、传输模式与期限
Storage Gateway 解决持续混合访问，DataSync 负责受支持位置间的数据集迁移，Transfer Family 处理合作伙伴传输协议。分段上传与 Transfer Acceleration 改善单个上传性能。根据有效传输速率与产品当前可用性选择迁移路径。
:::
