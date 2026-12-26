---
id: sap-l-1.3b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.3
lang: zh-hans
title: 混合数据与工作负载放置：存储网关、DataSync 与边缘运行
summary: File Gateway 通过缓存兼顾本地速度与 S3 持久性。 DataSync 调度和限流使受限链路段能用于大批量搬运。 处理应移到数据处，而不是数据移到处理处。 边缘放置以弹性换取延迟和自主性。 缓存大小和上传滞后是网关设计的用户体验指标。
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/storagegateway/latest/userguide/Welcome.html
  title: AWS Storage Gateway (AWS)
  checked: 2026-12-10
  expect:
  - storage gateway
- url: https://docs.aws.amazon.com/datasync/latest/userguide/what-is-datasync.html
  title: What is AWS DataSync (AWS)
  checked: 2026-12-10
  expect:
  - datasync
- url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/Welcome.html
  title: Amazon FSx for Windows File Server (AWS)
  checked: 2026-12-10
  expect:
  - fsx for windows
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
- url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
  title: What is AWS Outposts (AWS)
  checked: 2026-12-10
  expect:
  - outposts
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief 场景
一家媒体档案馆在本地持有 400 TB 视频，本地团队很小。工作室剪辑人员需要快速访问近期文件，财务希望档案在异地受保护，制作人希望用云转码处理新素材。网络链路白天繁忙、夜里安静。您需要为现有数据、新数据和处理做放置选择，同时尊重访问速度和链路容量。
:::

## 核心知识

### 用 Storage Gateway 实现本地访问与云持久性兼得

AWS Storage Gateway 通过标准文件、卷和磁带接口把本地应用连接到 AWS 存储。File Gateway 提供以 Amazon S3 为后备的 NFS 或 SMB 共享，本地缓存频繁读取文件，异步上传新数据，适合需要本地低延迟又要云持久性的剪辑人员。Volume Gateway 提供以 S3 快照为后备的块存储：缓存模式面向频繁访问数据，存储模式下主副本留在本地、快照在云中保护它。Tape Gateway 提供以 Amazon S3 Glacier 存储类为后备的虚拟磁带库，面向预期磁带式处理的归档保留策略。

网关是缓存和复制决策，不是魔力容量。本地缓存大小决定多少工作集数据保持本地速度。上传带宽和调度决定新数据多快到达 S3，异步上传意味着云副本滞后于本地写入。应用必须针对缓存未命中的延迟行为测试。当工作负载是需要 SMB 和 Active Directory 集成的 Windows 文件服务器时，Amazon FSx 提供托管文件路径，并与 AWS 服务集成，可备份到 S3 并使用 FSx 快照。考试考查的设计技能，就是按协议、身份集成和数据持久性要求三者中做出选择。

### 用 DataSync 做计划和持续的数据搬运

AWS DataSync 在本地、互联网或 Direct Connect 上，于本地存储、Amazon S3、Amazon EFS 和 Amazon FSx 之间搬运数据。它处理调度、带宽限流、完整性校验和传输加密，并可按计划或为活跃数据集持续同步。对媒体档案馆而言，夜晚是转移窗口：DataSync 可在链路安静时把当日素材搬到 S3，限流以保护白天流量，并校验已复制对象，使部分转移被发现，而不是在恢复时才发现。

DataSync 放置要配上一条明确的事实来源规则。若剪辑人员在同步运行时继续本地写入，DataSync 会在下次运行调和变更文件，但需要立即跨站点一致性的应用需要共享文件系统设计，不是同步任务。数据引力同样重要：档案一旦进入 S3，转码和 AI 标注等云处理便在 AWS 内本地读取，避免为处理把 PB 级数据反复推下链路。昂贵的错误是为本可在云中数据旁完成的处理，反复把大数据跨过受限链路搬运。

### 本地处理必须持续时的边缘运行

某些工作负载属于边缘，因为它们必须在无 WAN 时运行，因为延迟预算受物理规律限制，或因为数据生成速度快于发送速度。AWS Outposts 把 AWS 基础设施和托管服务放进您的设施，由 AWS 运行，面向需要本地运行加云控制面的工作负载。AWS Local Zones 和 Wavelength 把 AWS 的存在推近大都市和运营商边缘用户，这是延迟敏感应用的放置决策，不是存储决策。条件允许时，Snow 设备可物理运送大数据集，当网络传输不切实际时适用；现行 AWS 指引建议新客户在线传输用 DataSync、安全物理转移用 Data Transfer Terminal，因此设计依赖设备前必须确认可用性。

边缘设计仍需云端纪律。本地系统需要补丁，链路恢复时发送日志，复制前本地备份，身份在中断期间能验证运维人员，无需每次动作都往返云。边缘容量有限且需预订，不同于云弹性，因此设计应写明本地需求超出本地容量时先降级什么。考试期待这种诚实：边缘放置以容量管理和运维覆盖为代价，换取低延迟和自主性。

## 实践运作方式

把剪辑共享放在 File Gateway 上，缓存按活跃项目定尺寸，并为档案转移窗口安排 DataSync。命令块列出 DataSync 任务，以便审计转移计划。

```bash
aws datasync list-tasks --region us-east-1
aws datasync describe-task --task-arn arn:aws:datasync:us-east-1:111122223333:task/task-0123456789abcdef0 --region us-east-1
```

步骤 1：按访问模式给数据分类。活跃剪辑经文件网关缓存留在本地。已完成项目经计划 DataSync 运行移到 S3。冷母带在保留窗口后经 S3 生命周期规则转入低频存储类。

步骤 2：按实测工作集调整网关缓存尺寸，不按档案总大小。对缓存未命中率和上传滞后告警，因为剪辑人员把这两个数字体验为应用速度。

步骤 3：在 AWS 中、S3 副本旁运行转码。成品衍生件才跨链路回送，从而保护白天带宽，避免为中间数据付转移成本。

步骤 4：测试故障行为。剪辑期间断开 WAN，确认本地剪辑继续。从 S3 副本恢复已删项目文件夹并计时。确认团队在中断期间运维什么，什么等链路恢复。

### 对比

| 模式 | 使用时机 | 要规划的关键限制 |
| --- | --- | --- |
| File Gateway 缓存 | 本地文件访问，其后有 S3 持久性 | 缓存大小和上传滞后塑造用户体验 |
| Volume Gateway | 块存储语义须留在本地 | 快照保护到云是异步的 |
| 计划 DataSync | 大批量搬运能塞进安静窗口 | 无立即跨站一致性 |
| S3 旁的云处理 | 大数据否则需反复跨链路 | 出口和衍生件回送流量仍有成本 |
| Outposts 或边缘放置 | 本地运行须承受 WAN 丢失 | 需预订的有限本地容量 |

### 复盘示例：按照编辑人员的工作集安排数据迁移

400 TB 的归档并非只有一种访问模式。编辑人员会反复打开相对较小的活跃文件集，已完成的项目需要可靠的异地保护，新素材则需要大量计算资源进行转码。确定 File Gateway 缓存大小前，应测量活跃工作集和当前缓存未命中情况；按整个归档大小选择缓存会造成浪费，缓存过小则会让编辑人员等待文件调取。在夜间低峰时段安排 DataSync 批量传输，并在将副本标记为完成前检查任务完成情况和传输错误。将 S3 副本及其生命周期策略作为可靠的归档路径，并在 AWS 中靠近该副本处理新素材，避免中间媒体占用白天繁忙的链路。只将获准的衍生文件传回工作室，并把这部分出站流量计入估算。验证时，受控预演断开 WAN，观察哪些缓存文件仍可用，然后从云端副本恢复一个已删除的完工项目。只有本地访问、异地保护和处理吞吐量各自都有证据，工单要求才算满足。

:::predict 工作室编辑人员报告当前项目文件未命中缓存，而白天链路已饱和；财务部门还要求为 400 TB 归档保存异地副本。哪种存放和传输方案合适？
将测得的活跃工作集放入大小合适的 File Gateway 缓存，在夜间低峰时段安排 DataSync 批量传输到 S3，并在 AWS 中靠近 S3 副本进行转码。核验缓存未命中和上传延迟情况、任务完成状态、恢复证据，以及传回完工衍生文件的成本。
:::

:::warning 常见误区
- 假定文件网关使云副本同步，而事实上上传和缓存行为是异步的。
- 在繁忙链路的业务时段安排大批量转移且无限流。
- 把原始数据搬到云处理，再把中间件搬回，而不是在数据旁处理。
- 设计边缘运行却没有本地身份验证、补丁或中断期间的日志行为。
- 未确认新客户当前可用性就订购物理转移设备。
:::

:::exam-lens 考试重点
- 按协议和持久性需求匹配网关类型，并按工作集定缓存尺寸。
- 用 DataSync 调度和限流尊重受限链路并校验转移。
- 把处理放在最大数据副本旁，避免反复广域搬运。
- 明确写出边缘容量、降级顺序和中断行为。
- 依赖物理转移设备前确认当前可用性。
:::

## 总结

- File Gateway 通过缓存兼顾本地速度与 S3 持久性。
- DataSync 调度和限流使受限链路段能用于大批量搬运。
- 处理应移到数据处，而不是数据移到处理处。
- 边缘放置以弹性换取延迟和自主性。
- 缓存大小和上传滞后是网关设计的用户体验指标。
