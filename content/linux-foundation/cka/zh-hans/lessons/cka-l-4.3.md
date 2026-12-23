---
id: cka-l-4.3
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-4.3]
lang: zh-hans
title: "管理 PersistentVolume 与 PersistentVolumeClaim"
summary: "将 claim 绑定到 volume，排查绑定失败，并安全管理 PV 生命周期。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/
    title: "Persistent Volumes (Kubernetes)"
    checked: 2026-12-23
    expect: ["PersistentVolume"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/storage-classes/
    title: "Storage Classes (Kubernetes)"
    checked: 2026-12-23
    expect: ["StorageClass provides a way for administrators to describe the classes of storage they offer"]
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/storage/volumes/
    title: "Volumes (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["where to mount those volumes"]
---

:::brief 新报表 Pod 无法挂载预期的导出
数据团队通过 NFS 导出已有数据集。平台为它创建静态 PV，应用团队在 reporting 命名空间申请 PVC。PVC 处于 Pending，但 PV 显示 Available。应用清单省略了类名，API 保存的 PVC 被分配了集群默认 StorageClass。定位类名不匹配，并记录绑定后怎样证明应用确实读到了目标导出。
:::

## 比较 PVC 和指定的 PV

PersistentVolume 属于集群范围。PersistentVolumeClaim 属于命名空间，Pod 引用与它同命名空间的 PVC。一个 PV 同一时间绑定一个 PVC，即便它的访问模式允许多个 Pod 挂载。读取 PVC 中保存的类名、容量请求、访问模式和卷模式，对照 PV 上的字段。一般匹配要求 PV 容量至少等于请求值，并提供 PVC 所申请的全部访问模式。类名和卷模式也要相容。如果 PVC 含标签 selector，则静态 PV 必须具有相应标签。带有非空 selector 的 PVC 不能依赖动态配置。

这次工单中的 PV 没有类名。省略 `storageClassName` 时，系统可以分配默认类。显式写 `storageClassName: ""` 则请求没有类名的 PV。先读已保存的 PVC 再判断原因。部署日志可能只有提交时的清单，而控制平面用于匹配的是 API 已经保存的对象。

修正前确认命名空间和负责团队。若错误的 PVC 尚未绑定且没有承载数据，可和负责人计划替换成正确的 PVC。已经使用的 PVC 应另行制定迁移计划，避免影响数据或可用性。若 PVC 由 controller 负责生成，还要修订其模板等源配置，以免 controller 重复生成同一个错误。

| 观察结果 | 要收集的证据 | 可能所在的层次 |
|---|---|---|
| PVC Pending，静态 PV Available | 对比类名、容量、访问模式、卷模式和标签 | 绑定 |
| PVC 选用动态类并等待消费 Pod | 读取 StorageClass 的绑定模式和 Pod 事件 | 调度 |
| PVC Bound，但 Pod 事件报挂载失败 | 核对绑定 PV、Pod 事件和节点上的前置条件 | 附加或挂载 |
| PV Released 并仍有原 claim reference | 确认策略、后端资源身份和原数据负责人 | 回收 |
| PV 显示 Failed | 读取 PV 事件以及 provisioner 或回收日志 | 自动回收 |

## 为练习命名空间预留静态导出

该清单改写自 [Kubernetes PV 文档](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/)中的两个例子。[预留示例](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#reserving-a-persistentvolume)将 PVC 的 `volumeName` 与 PV 的 `claimRef` 配合使用。[NFS 示例](https://v1-37.docs.kubernetes.io/docs/concepts/storage/persistent-volumes/#persistent-volumes)给出了 server 和导出路径的写法。下文的名称、容量、访问模式和回收策略按报表工单设置。服务器地址是文档占位地址。在有授权的练习集群动手时，先创建 `reporting` 命名空间，替换为你管理的 NFS 服务器与只读导出，并确认 worker 节点已经安装所需的 NFS 客户端。

```yaml
apiVersion: v1
kind: PersistentVolume
metadata:
  name: report-export
spec:
  capacity:
    storage: 5Gi
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  persistentVolumeReclaimPolicy: Retain
  storageClassName: ""
  claimRef:
    name: report-input
    namespace: reporting
  nfs:
    server: 192.0.2.10
    path: /exports/reports
    readOnly: true
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: report-input
  namespace: reporting
spec:
  volumeName: report-export
  storageClassName: ""
  accessModes:
    - ReadOnlyMany
  volumeMode: Filesystem
  resources:
    requests:
      storage: 2Gi
```

PVC 请求指定 PV，PV 则按命名空间和 PVC 名预留给它，使另一个符合条件的 PVC 无法抢先绑定。Kubernetes 仍会检查类、容量与访问模式。预绑定可能跳过 node affinity 等部分匹配条件。使用本地或分可用区的 PV 时，还应核对使用该 PVC 的 Pod 能否调度到可以访问卷的位置。两个 API 对象的绑定关系是独占的，访问模式另外决定怎么挂载。请求 2 GiB 的 PVC 可以绑定完整的 5 GiB PV。这个容量声明本身不会在 NFS 服务端执行导出配额。

## 查出当前阻塞点

```oca-lab
{
  "id": "cka-l-4-3-pv-binding",
  "type": "branch",
  "title": "从 PVC 的绑定追踪到挂载",
  "prompt": "报表读取程序仍然无法访问数据集。请为当前阶段选择要检查的证据。",
  "trademark": "基于 Kubernetes 文档的浏览器模拟。Kubernetes 是 The Linux Foundation 的商标。OpenCert Academy 与 The Linux Foundation 无隶属关系。",
  "start": "pending",
  "nodes": {
    "pending": {
      "prompt": "PVC 为 Pending，目标 PV 为 Available，容量足够且访问模式相同。改配置之前先检查什么？",
      "choices": [
        {"label":"比较已保存的 StorageClass 并读取 PVC 事件","next":"mount","verdict":"best","outcome":"已保存的 PVC 采用默认类","explain":"PV 没有类。在这个模拟中，未绑定的 PVC 没有数据。负责人验证替换 PVC 显式使用空类名后，绑定成功。"},
        {"label":"增加 PV 容量","verdict":"avoid","outcome":"类名仍然不同","explain":"容量充足不会让匹配流程忽略类名。"}
      ]
    },
    "mount": {
      "prompt":"修改后的 PVC 为 Bound。Pod 报告 NFS 挂载失败。接下来检查什么？",
      "choices": [
        {"label":"查看 Pod 事件并在 worker 节点验证 NFS 访问","verdict":"best","outcome":"取得了挂载阶段的证据","explain":"在修改存储对象前，确认导出、网络连通性和节点客户端所需条件。"},
        {"label":"清空 PV 的 claim reference","verdict":"avoid","outcome":"挂载问题仍未解决","explain":"PVC 已经绑定。改绑定关系可能影响 PVC 对应的存储，而且解决不了挂载错误。"}
      ]
    }
  }
}
```

## 验证绑定关系和应用路径

前两条命令分别读取绑定两端，第三条查看 workload 事件。最后一条假设 `report-reader` Pod 已经把 PVC 挂载在 `/reports`，容器内有 `test` 命令，导出目录包含用于验证读取权限的 `validation.txt`。命令不读取文件内容。

```bash
kubectl get pvc report-input -n reporting -o jsonpath='{.status.phase}{" "}{.spec.volumeName}{"\n"}'
kubectl get pv report-export -o jsonpath='{.spec.claimRef.namespace}{"/"}{.spec.claimRef.name}{"\n"}'
kubectl describe pod report-reader -n reporting
kubectl exec -n reporting report-reader -- test -r /reports/validation.txt
```

完成绑定后，前两条命令应分别显示 `Bound report-export` 和 `reporting/report-input`。在读取 Pod 的 volumes 中指定 `persistentVolumeClaim.claimName: report-input`，并把容器内的 mount 配置成只读。Bound 说明 Kubernetes 已为 PVC 和 PV 建立配对。workload 检查则能确认读取程序访问目标路径。若 Pod 有多个容器，用 `kubectl exec -c` 选中挂载该导出的容器。还应在 Pod spec 中核对 mount 来源确实是该 PVC，之后再采用测试文件的结果。

根据故障阶段来选证据。Pending 的 PVC 可能使 Pod 无法调度，也可能在两个对象上产生事件。确认 controller 是否已有时间完成协调，并核对事件属于当前资源，避免把旧工单的事件当成当前证据。如果已经绑定才出现挂载错误，重点核对访问路径、导出权限、网络和节点的 NFS 客户端。挂载成功后进程仍报权限错误，则核对容器的用户和导出文件权限。每项观察都对应请求推进到的一个步骤。

如果要验证替换 Pod 后还能读到数据，在可丢弃的练习环境中用正常的 workload controller。不要写入只读导出，确认替换 Pod 使用同一 PVC 读取预先准备的测试文件。记录原 Pod 和替换 Pod 的名称、没有变化的 PVC 名以及解析出的 PV 名。这样可以区分存储连续性与单个 Pod 的成功。如果 workload 会跨节点运行，要在预期的节点位置验证；只测一个节点可能遗漏其他节点的导出权限或防火墙差异。确认文件确实来自该导出，并存在于挂载路径，避免把容器镜像内碰巧存在的同名文件误认为验证成功。

动态 PVC 绑定后也可以按相同的关系检查。区别在于 provisioner 和 StorageClass 提供新卷，管理员不需要先手工建 PV。工单要求按需配置卷时，应先看 StorageClass 和 controller 事件。指定 PV 的预留用于请求明确指向已有存储，或恢复计划要求使用特定存储的情形。

:::exam-lens 从 PVC 追到使用它的 workload
查看 `spec.volumeName`、PV 的 `claimRef` 和 Pod 的 PVC 引用。区分绑定事件和挂载事件，并确认保留的 PV 是否仍由之前的数据恢复流程负责。
:::
