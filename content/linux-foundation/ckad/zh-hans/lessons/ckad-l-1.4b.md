---
id: ckad-l-1.4b
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.4
lang: zh-hans
title: 持久化应用数据的存储声明
summary: 使用 PVC 将应用 Pod 与存储请求解耦，然后验证绑定和挂载行为。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/persistent-volumes/
  title: Persistent Volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A PersistentVolumeClaim (PVC) is a request for storage by a user
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Kubernetes volumes provide a way for containers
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
一家地区诊所运行一个队列处理器，它将已完成的任务写入容器本地路径。更换节点期间，Pod 在其他位置重新创建，队列数据随之消失。平台工单要求提供能在 Pod 替换后保留数据的持久化存储，同时让应用清单不依赖特定供应商的磁盘名称。本课将创建存储请求、检查绑定、挂载声明，并梳理管理员在关闭变更前必须验证的事项。
:::

## 需要了解的内容

### 声明描述的是请求，而不是磁盘

PersistentVolumeClaim (PVC) 是一个命名空间级别的存储请求。它会请求容量、访问模式，并可选择指定 StorageClass。PersistentVolume (PV) 代表已配置的存储资源。当声明和卷的要求匹配时，它们就会绑定。使用动态配置时，StorageClass 可以触发创建与声明匹配的 PV。使用静态配置时，管理员会先创建 PV，然后由声明选择容量和访问模式兼容的卷。这种分离让应用团队能够说明所需的存储，而无需在 Pod 模板中嵌入云磁盘标识符。

请求的容量并不保证所有后端以后都能扩容。扩容取决于 StorageClass 和驱动程序。应根据工作负载行为和运维保留需求来确定请求容量。访问模式表示卷可以如何挂载，但本身并不保证应用可以安全地并发写入。应用级锁定和文件系统语义仍然很重要。在假设两个写入者可以正确协调之前，请先阅读后端和驱动程序文档。

### 绑定和命名空间边界

PVC 是命名空间级别的对象。Pod 会通过名称引用其所在命名空间中的声明。PV 的作用范围是整个集群。控制平面会将一个声明绑定到适用的卷，而一个声明通常只会绑定到一个卷。声明一直处于 Pending，可能表示没有可用的 PV、所请求的类没有配置程序、容量不兼容，或访问模式不匹配。修改应用之前，请检查声明事件和 StorageClass。创建另一个 Pod 无法修复未满足的存储请求。

StorageClass 描述一类动态配置的存储。如果未设置 storageClassName，且已配置默认类，则可能会选用该默认类。显式指定类名可以更清楚地表达意图，但也会让清单依赖目标集群中必须存在的类名。对于可移植的练习，应先检查可用的类。PVC 清单应反映集群公布的能力，而不是猜测供应商惯例。在考试任务中，应以题目提供的集群状态为准，判断哪些类可用。

### Pod 生命周期和保留的数据

容器通过 Pod 卷和容器挂载来访问卷。对于持久化存储，Pod 卷会引用声明。用另一个使用相同声明的 Pod 替换原 Pod，可能会保留数据，具体取决于后端和访问模式。删除 Pod 与删除声明不是同一项操作。删除声明可能会触发 PV 的回收行为，这由 PV 回收策略和配置程序决定。不要因为使用它的 Pod 可以随时删除，就把 PVC 也当作可随意删除的对象。

Deployment 模板可以按名称引用声明。如果存储后端的能力允许多个副本共享该声明，这种做法就适用。如果每个副本都需要自己的独立卷，这种做法可能不适用。有状态工作负载通常通过 StatefulSet 的 volumeClaimTemplate 为每个副本创建声明，但那需要选择另一种控制器。本节的目标是理解持久化存储与临时存储的区别，以及 Pod 卷的配置关系，而不是假设每个 Deployment 都应共享一个可写目录。

### 挂载路径属于应用约定的一部分

Pod 卷名称是内部引用。容器的 volumeMount 通过该名称指定卷，并提供容器内可见的路径。即使声明正确，挂载路径错误仍可能导致进程看到空目录；如果镜像在该路径中已有文件，挂载还可能将其遮蔽。挂载卷不会把镜像中已有的目录内容复制到存储后端。选择挂载路径前，请检查镜像预期的数据目录和权限。

文件系统所有权也是运行时需要考虑的问题。即使声明已处于 Bound 状态并已挂载，以非 root UID 运行的进程仍可能遇到 permission denied。安全上下文设置和存储驱动程序行为都会影响所有权处理。如果任务要求证明存储可用，请以应用的身份进行一次受控的小规模写入，确认访问正常。API 报告 Pod 已挂载，并不等于应用能够持久化数据。

## 实际操作

服务负责人提供了声明名称 `queue-data`，请求 8 GiB，并确认集群有默认 StorageClass。命名空间是 `clinic`。先检查类和声明，然后创建 PVC，并在修改 Deployment 之前验证其状态。

```bash
kubectl get storageclass
kubectl -n clinic get pvc
kubectl -n clinic apply -f queue-pvc.yaml
kubectl -n clinic describe pvc queue-data
```

```yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: queue-data
  namespace: clinic
spec:
  accessModes:
    - ReadWriteOnce
  resources:
    requests:
      storage: 8Gi
```

在 Pod 模板中添加一个卷，并将其挂载到应用文档规定的数据目录。卷名称可以任意指定，但在两个位置必须一致。

```yaml
spec:
  template:
    spec:
      containers:
        - name: worker
          image: registry.example.invalid/clinic/queue-worker:v4
          volumeMounts:
            - name: queue
              mountPath: /var/lib/queue
      volumes:
        - name: queue
          persistentVolumeClaim:
            claimName: queue-data
```

应用工作负载变更，等待新 Pod 启动，检查事件，并通过应用常规健康检查或诊断路径验证写入。如果 PVC 仍处于 Pending，请先诊断声明和存储类，再修改 Pod。如果 Pod 处于 Running 状态但写入失败，请检查挂载位置、进程身份和卷事件。仅凭一次滚动更新无法证明数据路径正常。

| 选项 | 生命周期和耦合关系 | 适用场景 |
|---|---|---|
| PVC 支持的卷 | 数据独立于 Pod 管理；持久性由后端行为决定 | 必须在 Pod 生命周期结束后继续保留的队列、上传文件或数据库文件 |
| `emptyDir` | 为 Pod 创建，并在该 Pod 从其节点移除时删除 | 同一 Pod 中多个容器共享的临时空间 |
| `hostPath` | 直接绑定到节点路径及其本地状态 | 范围有限的节点级集成场景，并需明确其可移植性风险 |

PVC 不是备份。复制、快照、恢复测试和保留策略属于独立的运维控制措施。考试可能会问哪种机制能在 Pod 替换后保留数据，但实际运维还要考虑后端故障后如何恢复数据。应将它们视为不同的问题，不要根据 Bound 状态推断已有备份保障。

:::predict `queue-data` 声明处于 `Bound`，Pod 也处于 Running，但 worker 在写入 `/var/lib/queue` 时报告 `permission denied`；进程以 UID 1001 运行，卷也挂载在该路径。哪些证据可以区分绑定失败和应用访问失败？
检查 Pod 的卷挂载和事件，然后将挂载目录的所有权与权限同 UID 1001 及存储驱动程序行为进行对照。`Bound` 表示声明已匹配存储，Running 表示 Pod 已启动，但两者都不能证明进程可以写入。挂载路径仍可能有误，不过报告路径与声明的挂载位置一致时，应优先检查文件系统访问。先以应用身份进行受控写入验证，再考虑更改声明容量、访问模式或删除数据。
:::

:::warning 常见问题
- **习惯性地为临时数据选择 PVC。** 临时缓存可以使用 `emptyDir`；持久化配置会增加生命周期和调度方面的约束。
- **认为 Bound 就能证明应用可以访问。** 检查 Pod 挂载，并验证一次具有代表性的应用写入。
- **假设每个集群都会通过声明创建磁盘。** 动态配置需要适用的 StorageClass 和配置程序。
- **删除故障 Pod 时一并删除声明。** 声明可能持有有价值的状态，删除它可能触发回收行为。
- **让独立副本共用一个声明。** 共享写入前，请确认访问语义和应用一致性。
- **挂载到已打包的应用文件目录上。** 选择不会遮蔽镜像必需内容的数据路径。
:::

:::exam-lens 考试重点
- 区分命名空间级别的 PVC 请求和集群级别的 PV 资源。
- 判断是否可以通过 StorageClass 使用动态配置。
- 通过 Pod 卷和名称匹配的容器挂载来连接声明。
- 根据存储类、容量、访问模式和事件诊断 Pending 声明。
- 区分 Pod 替换、声明删除和备份策略。
:::

## 总结

- 声明用于请求存储，它本身不是存储后端。
- StorageClass 可以支持动态配置；静态绑定使用预先创建的 PV。
- Pod 通过名称引用其所在命名空间中的 PVC。
- 同时验证绑定状态和应用是否成功访问存储。
- 删除声明及后端回收行为需要谨慎处理。
