---
id: kcn-l-orch-4
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-orch-4
lang: zh-hans
title: 持久卷和持久卷声明
summary: 追踪 Kubernetes 中持久化存储如何被请求、匹配、挂载和释放。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes
  expect:
  - PersistentVolumeClaim
  - StorageClass
  - volume binding
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/storage/storage-classes/
  title: Storage Classes
  expect:
  - provisioner
  - allowVolumeExpansion
  - volumeBindingMode
  checked: '2026-12-12'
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
一个地区卫生分析团队正将报表服务从单节点测试集群迁移到共享 Kubernetes 集群。Pod 能正确重启，但当替代 Pod 被调度到另一节点时，本地文件就会消失。变更请求要求提供能够随工作负载生命周期持续存在的存储，同时不在应用清单中嵌入特定于提供商的磁盘名称。
:::

## 您需要了解的内容

### 存储对象各自承担不同职责

PersistentVolume (PV) 表示集群可用的存储。它是一个集群级资源，具有容量、访问模式、回收策略，以及存储来源或与 provisioner 的关系。PersistentVolumeClaim (PVC) 是工作负载所有者在命名空间中提出的请求。它声明所需容量和访问特性，也可以请求一个 StorageClass。Pod 在其卷声明中按名称引用该 PVC。这种职责分离使平台团队能够管理存储供给，同时让应用团队请求存储，而无需选择基础设施标识符。

声明本身不是磁盘，Pod 的卷声明也不会创建持久容量。控制平面会将 PVC 与合适的 PV 匹配，或者请求 StorageClass provisioner 创建一个卷。绑定后，声明与卷之间的关系是排他的。挂载该声明的 Pod 会根据卷来源和模式获得文件系统或块设备。Kubernetes 会在考虑存储约束的情况下调度 Pod，但实际的持久性、复制、快照和故障特性取决于存储实现。

### 绑定和供给

静态供给是指管理员或外部进程预先创建 PV 对象。PVC 可以根据存储类、请求容量、访问模式以及任何选择器，与匹配的可用 PV 绑定。PV 容量必须满足请求。较大的 PV 可以满足较小的请求，因此运维人员应考虑如何管理未匹配的容量。如果没有兼容的卷可用，PVC 可能会一直处于 Pending 状态。

动态供给使用 StorageClass。该类标识一个 provisioner，并可以携带该 provisioner 能够识别的参数。当 PVC 请求此类时，provisioner 可以创建后端卷及对应的 PV。集群可能有默认 StorageClass；未填写 `storageClassName` 的 PVC 可以使用该默认类。显式设置为空字符串则含义不同：它表示不采用默认类分配，适用于希望匹配无存储类静态 PV 的声明。依赖省略该字段之前，请先确认集群的默认类。

StorageClass 还控制绑定和供给的时机。使用 `Immediate` 时，声明创建后即可进行供给或绑定。使用 `WaitForFirstConsumer` 时，Kubernetes 会延迟决策，直到有 Pod 使用该声明，从而允许区域和节点放置等拓扑约束参与其中。这可以避免在与使用者不兼容的位置创建区域性磁盘。但这并不保证每种调度器与 provisioner 组合都支持所有拓扑；请确认已安装的实现。

### 访问模式和卷模式

访问模式描述卷如何由节点挂载。`ReadWriteOnce` 允许同一时间由单个节点以读写方式挂载。这并不表示只能有一个 Pod 使用该卷：同一节点上的多个 Pod 可能都能挂载它，具体取决于卷的实现。受支持时，`ReadOnlyMany` 允许多个节点以只读方式挂载。受支持时，`ReadWriteMany` 允许多个节点以读写方式挂载。`ReadWriteOncePod` 将卷限制为由单个 Pod 以读写方式使用，具体取决于 Kubernetes 和 CSI 驱动程序的支持情况。

这些模式表示匹配和挂载能力，不是分布式锁定系统。它们不会协调应用副本之间的写入，也不会让数据库能够安全地并发访问。应用仍需具备适当的一致性和锁定行为。卷来源或驱动程序以及集群实现都必须支持所请求的模式。

`volumeMode` 可以是 `Filesystem` 或 `Block`。Filesystem 是默认模式，会提供一个已挂载的文件系统。Block 会通过设备路径向容器提供原始设备，因此应用必须了解块存储，并以适当方式对其进行格式化或管理。不要仅仅因为提供商将其产品称为磁盘就选择 Block。大多数普通应用数据目录都需要文件系统。

### 扩容和回收

当 StorageClass 和 provisioner 支持扩容时，PVC 可以在之后请求更多容量。该类可以声明支持扩容，但修改声明并不意味着每种后端都能在线扩容，也无法消除文件系统方面的限制。请遵循存储驱动程序的文档流程，并在请求后检查 PVC 和 Pod 事件。扩容只会改变容量，不是备份，也不能保证避免数据丢失。

删除声明时，PV 的回收策略决定后端卷会发生什么。`Retain` 会保留卷和数据，供人工恢复或重新使用。`Delete` 会请求 provisioner 删除后端存储。在清理命名空间和自动化释放资源时，该策略会产生影响。删除生产环境中的声明前请先检查策略。保留的 PV 通常需要经过有意的清理和数据擦除后，才能供其他工作负载使用。

### 存储不等于备份

持久卷可以在 Pod 结束后继续存在，但它不会自动提供应用一致性备份、灾难恢复或跨区域持久性。这些属性取决于后端及其保护流程。团队应定义恢复目标、测试恢复流程，并了解快照是崩溃一致还是应用一致。Kubernetes 存储对象提供的是可移植的请求接口，而不是具有统一保证的通用存储服务。

## 实际工作方式

平台团队发布名为 `fast-zonal` 的类，由其 CSI 驱动程序提供支持。该类使用延迟绑定，让使用者的调度约束参与放置决策。应用团队请求一个适度容量的文件系统声明，并将其挂载到报表目录。以下示例展示了 Kubernetes 对象之间的关系；在真实集群中，provisioner 名称和类参数必须与已安装的驱动程序相匹配。

```yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: fast-zonal
provisioner: csi.example.invalid/driver
volumeBindingMode: WaitForFirstConsumer
allowVolumeExpansion: true
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-data
  namespace: analytics
spec:
  accessModes:
    - ReadWriteOnce
  storageClassName: fast-zonal
  resources:
    requests:
      storage: 8Gi
---
apiVersion: v1
kind: Pod
metadata:
  name: report-worker
  namespace: analytics
spec:
  containers:
    - name: worker
      image: example.invalid/report-worker:v2
      volumeMounts:
        - name: data
          mountPath: /var/lib/reports
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: report-data
```

`.invalid` 端点有意用作占位符，并非真实的 provisioner 或镜像名称。请将其替换为集群 CSI 文档中的值。通过平台流程应用该类，并通过应用部署应用声明。然后检查 `kubectl get storageclass`、`kubectl get pvc -n analytics` 和 `kubectl describe pvc report-data -n analytics`。在创建使用该声明的 Pod 之前，采用延迟绑定的声明可能会保持 Pending。创建 Pod 后，请检查 Pod 事件，并确认声明变为 Bound、Pod 成功调度，且预期的文件系统已挂载。

如果 PVC 一直处于 Pending 状态，请先读取其事件，再更改请求。消息可能表示没有匹配的 PV、访问模式不受支持、缺少 provisioner，或存在拓扑约束。如果 Pod 处于 Pending 状态，请检查调度事件和节点拓扑。如果 Pod 正在运行但写入失败，请检查文件系统权限和容器身份；声明处于 Bound 状态只能证明已分配卷，不能证明进程可以写入挂载路径。

进行扩容变更时，先确认该类支持扩容，并且后端允许请求的容量。编辑 PVC 请求，然后观察声明状态、事件以及工作负载中的文件系统容量。准备备份和回滚计划。不要仅为强制更改容量而删除并重新创建声明，因为删除可能触发回收操作并导致数据丢失。

## 对比

| 选择 | 控制内容 | 适用情况 | 主要检查项 |
|---|---|---|---|
| 静态 PV | 预先创建的集群存储供给 | 容量由人工或特殊流程管理 | 声明是否匹配存储类、容量、模式和选择器？ |
| 动态 StorageClass | 声明的供给策略 | 团队需要在平台规则内自助使用存储 | provisioner 是否已安装且配置正确？ |
| Immediate 绑定 | 在创建声明时绑定或供给 | 放置位置不取决于使用者 | 所选卷能否连接到最终所在的节点？ |
| WaitForFirstConsumer | 与调度关联的延迟绑定 | 存储受拓扑约束 | provisioner 是否支持调度器使用的拓扑？ |
| Filesystem 模式 | 已挂载的目录树 | 应用读取和写入文件 | 挂载路径和进程权限是否正确？ |
| Block 模式 | 原始设备访问 | 软件直接管理块设备 | 应用能否安全地初始化和使用该设备？ |

:::warning 常见问题
- **把 PVC 当成存储本身。** 检查已绑定的 PV 和提供商行为，以了解实际的持久性和故障域。
- **认为 `ReadWriteOnce` 表示只能由一个 Pod 使用。** 它描述的是节点级挂载，同一节点上的 Pod 可能共享该卷。请使用正确的模式和应用协调机制。
- **认为省略类名就表示不使用类。** 集群可能会分配默认 StorageClass。请指定预期的类，或者在需要静态匹配时显式选择退出默认类。
- **把 Pending 当作一般性的容量错误。** 事件通常会指出存储类、模式、provisioner 或拓扑不匹配。修改清单前先利用这些信息排查。
- **通过删除声明来解决供给问题。** 回收策略可能会删除后端数据。请先检查策略和恢复要求。
- **把持久化存储等同于备份。** 请测试恢复流程，并分别记录后端和应用一致性保证。
:::

:::exam-lens 考试重点
- 区分 PV 供给、PVC 请求、StorageClass 策略和 Pod 使用。
- 根据声明和存储类判断涉及静态绑定还是动态供给。
- 了解 `WaitForFirstConsumer` 为什么能够解决具备拓扑感知能力的放置问题。
- 准确理解访问模式以及 Filesystem 和 Block 卷模式。
- 识别回收策略和扩容支持属于生命周期管理事项。
:::

:::predict 一次部署后 PVC 处于 Pending。其 StorageClass 使用 `WaitForFirstConsumer`，尚无 Pod 引用该声明，事件也没有显示配置失败。同事认为 Pending 就是存储故障，建议删除并重建声明。执行可能造成破坏的生命周期操作前，运维人员应先确认什么？
确认是否已有使用者 Pod，并查看声明事件和 StorageClass 绑定模式。使用 `WaitForFirstConsumer` 时，在消费者提供调度上下文前等待绑定是预期行为。现有证据没有显示配置器故障，删除声明可能触发回收行为，却无法解决缺少消费者的问题。
:::

```oca-lab
{
  "id": "kcna-orch-4-delayed-binding-claim",
  "type": "branch",
  "title": "处理延迟绑定的存储声明",
  "start": "consumer",
  "nodes": {
    "consumer": {
      "prompt": "PVC `archive-data` 处于 Pending，使用 `WaitForFirstConsumer` 类，且没有 Pod 引用。事件没有错误。下一项有用的检查是什么？",
      "choices": [
        {
          "label": "删除声明，再用相同的类重新创建",
          "verdict": "avoid",
          "outcome": "重建后的声明仍会处于相同的延迟绑定条件，并可能引入回收风险。",
          "explain": "事件没有指出配置器失败，重建也不会提供消费者。"
        },
        {
          "label": "检查工作负载清单，并通过正常变更流程调度预期的消费者",
          "verdict": "best",
          "next": "placement",
          "outcome": "调度器可以先评估消费者的放置位置，再绑定声明。",
          "explain": "此类会有意延迟绑定，直到消费者提供调度上下文。"
        }
      ]
    },
    "placement": {
      "prompt": "创建消费者 Pod 后，它仍处于 Pending。PVC 事件现在报告没有符合卷拓扑要求的节点。下一步应依据什么证据？",
      "choices": [
        {
          "label": "比较节点调度约束、StorageClass 和配置器拓扑事件",
          "verdict": "best",
          "outcome": "团队可以判断是工作负载约束还是可用存储拓扑阻止了放置。",
          "explain": "新事件指出消费者创建后的拓扑与调度不匹配。"
        },
        {
          "label": "因为 Pod 尚未调度而增加请求容量",
          "verdict": "avoid",
          "outcome": "更大的请求可能进一步减少匹配卷，却无法解决节点拓扑问题。",
          "explain": "观察到的故障指向节点适配性，而非容量不足。"
        }
      ]
    }
  }
}
```

## 总结

- PV 表示集群存储供给，PVC 是命名空间中的请求。
- StorageClass 将声明与动态 provisioner 连接起来，并可控制绑定行为。
- 延迟绑定让调度拓扑参与卷放置。
- 访问模式描述挂载能力，不能替代应用级协调。
- 回收策略决定声明释放后的存储操作。
- 持久化存储不能替代备份、恢复测试或后端保证。
