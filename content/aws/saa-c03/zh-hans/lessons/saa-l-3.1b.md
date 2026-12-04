---
id: saa-l-3.1b
exam: saa-c03
lang: zh-hans
title: "S3 性能、混合存储与数据迁移：Storage Gateway、DataSync 与 Transfer Family"
summary: "从 Amazon S3 获取最佳性能，并使用 AWS Storage Gateway、DataSync 和 Transfer Family 连接本地环境。"
---

## 场景

一家电影制片厂将原始素材保存在本地，并在 AWS 上进行渲染。剪辑师需要从由云存储支撑的本地共享目录打开文件，位于其他大洲的远程摄制组上传速度很慢，且一家合作伙伴每天通过 SFTP 向制片厂不再希望维护打补丁的服务器批量发送文件。此外，未来几个月内还必须将 10 PB 的归档素材迁移至 S3。您必须为每条数据流选择合适的服务。

## 核心知识

### S3 如何扩展

Amazon S3 将对象（单个最高 5 TB）存储在存储桶中。它按**前缀**（即对象键中位于对象名称之前的部分）扩展请求速率。应用程序在每个前缀上每秒可达到数千次请求，并且可以通过分散到多个前缀来提升总速率，因此具有多个前缀的数据湖可达到极高的聚合速率。S3 对写后读取和列表操作具有强一致性。您不再需要为了性能而使用随机键前缀，但合理的分区（按日期或租户）依然有助于并行访问。

性能优化技术：

- **分段上传**将大对象拆分（建议大于 100 MB 时使用，超过 5 GB 时必须使用）并并行上传各个分段，仅重试失败的分段。
- **字节范围获取**并行下载对象的各个部分，或仅下载所需的头部信息。
- **S3 Transfer Acceleration** 通过最近的 CloudFront 边缘站点路由上传流量，然后经由 AWS 骨干网传输，从而加快向存储桶进行的远距离传输。该功能按存储桶启用并收取费用。
- **并行机制与基于 AWS CRT 的客户端**使用多个连接来跑满网络带宽。
- **S3 Select 与 Athena** 仅从对象中检索所需数据。
- **CloudFront** 将对象缓存在靠近读取者的位置。
- **S3 Express One Zone** 是一种面向延迟敏感型工作负载的高性能单 AZ 存储类，使用目录存储桶提供个位数毫秒级访问。
- **Mountpoint for Amazon S3** 将存储桶呈现为本地文件系统，适用于 Linux 上以读取为主的工作负载。

### 使用 AWS Storage Gateway 实现混合存储

Storage Gateway 通过本地设备（虚拟机、硬件设备）或 EC2 上的实例将本地应用程序连接到云存储。网关类型包括：

| 网关 | 呈现方式 | 后端支撑 | 用途 |
|---|---|---|---|
| S3 File Gateway | NFS 或 SMB 共享 | 带本地缓存的 S3 对象 | 文件共享、备份、数据湖摄取 |
| Volume Gateway | iSCSI 卷 | 带 S3 中 EBS 快照的缓存卷或存储卷 | 块存储备份、灾备 |
| Tape Gateway | 虚拟磁带库 | S3 与 Glacier | 替代物理磁带备份 |

本地缓存将最近使用的数据保留在本地以实现低延迟。当应用程序继续在本地运行且需要与 AWS 存储保持持续连接时，请使用 Storage Gateway。

### AWS DataSync

DataSync 是一项托管数据传输服务，用于在本地存储（NFS、SMB、HDFS、对象存储）、其他云与 AWS 存储（S3、EFS、FSx）之间迁移大量数据。源端的软件**代理**负责读取数据，DataSync 则处理调度、并行传输、传输中加密、完整性校验和带宽限流。它比临时复制工具更快，适用于一次性迁移和定期复制，也可在 AWS 存储服务之间传输数据。

### AWS Transfer Family

Transfer Family 提供托管的 **SFTP、FTPS、FTP 和 AS2** 终端节点，并将数据存储在 S3 或 EFS 中。合作伙伴可继续使用现有客户端，制片厂则得以淘汰旧服务器。身份验证可通过 API Gateway 和 Lambda 使用服务托管用户、Active Directory 或自定义身份提供商。它支持 VPC 终端节点以及通过 Elastic IP 实现的固定 IP 地址。

### AWS Snow Family

对于超大规模数据集或网络连接较差的环境，AWS 会将 Snowball Edge 设备运送给您，您在加载数据后再将其寄回。决策依据是计算结果：对比数据集大小与可用带宽。通过 1 Gbps 链路传输 10 PB 数据需要数年时间，而使用 Snowball Edge 设备或 Direct Connect 链路则可在数月内完成。

### 选型参考

| 需求 | 服务 |
|---|---|
| 带缓存的云存储支撑本地共享 | Storage Gateway (S3 File Gateway) |
| 向 S3、EFS 或 FSx 进行一次性或定时批量复制 | DataSync |
| 合作伙伴使用 SFTP 或 FTP | Transfer Family |
| 网络薄弱条件下的 PB 级数据迁移 | Snowball Edge |
| 加快向单一存储桶的远距离上传 | S3 Transfer Acceleration |
| 低延迟的实时应用程序访问 | S3 Express One Zone 或 EBS 或 FSx |

## 实践运作方式

针对该电影制片厂：

1. 在本地部署一台配有 2 TB 缓存盘的 S3 File Gateway 虚拟机。剪辑师挂载 SMB 共享。文件在 S3 中显示为对象供渲染农场使用。
2. 在上传存储桶上启用 Transfer Acceleration，并让远程摄制组结合分段上传使用加速终端节点。
3. 为合作伙伴创建一个带 VPC 终端节点、Elastic IP 和映射至 S3 文件夹的服务托管用户的 Transfer Family SFTP 服务器。
4. 订购 Snowball Edge 设备传输前 6 PB 数据，并在 Direct Connect 上使用 DataSync 传输剩余数据及后续增量数据。

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

在订购设备前先进行计算：以 800 Mbps 的有效速率传输 10 PB 数据，大约相当于 10 x 10^15 x 8 比特除以每秒 8 x 10^8 比特，约等于 1 x 10^8 秒，即超过三年时间。因此主体数据选择物理传输方式。

## 常见误区

- **单线程上传大文件。** 请使用分段上传和并行传输。
- **为同 Region 客户端启用 Transfer Acceleration。** 它仅在远距离传输时有效，且会产生额外费用。
- **使用 Storage Gateway 进行一次性迁移。** DataSync 或 Snowball 才是迁移工具。
- **将 S3 当作带 POSIX 锁的文件系统使用。** 需要时请使用 EFS 或 FSx。
- **自行管理 SFTP 服务器。** Transfer Family 免除了打补丁负担并可自动扩展。
- **忽略网络带宽计算。** 数据集大小除以实际带宽决定了是否需要物理传输。

## 考试重点

- 根据场景选择 Storage Gateway、DataSync、Transfer Family、Snowball 或 Transfer Acceleration。
- 应用 S3 性能优化技术：分段上传、并行请求、字节范围获取、前缀设计。
- 为文件、块和磁带场景选择合适的混合存储解决方案。
- 确定能够利用 S3 面向未来进行扩展的存储方案。
- 计算传输时间以在网络传输与物理传输之间做出决策。

## 总结

- S3 按前缀和并行度扩展。分段上传与 Transfer Acceleration 可加快大文件和远距离上传。
- Storage Gateway 通过本地缓存维持本地对云存储的访问。
- DataSync 通过并行传输、完整性校验和调度来迁移大型数据集。
- Transfer Family 将托管的 SFTP、FTPS、FTP 和 AS2 接入 S3 或 EFS。
- Snowball Edge 处理弱网环境下的大批量数据迁移。
- 务必根据数据量计算带宽耗时。
