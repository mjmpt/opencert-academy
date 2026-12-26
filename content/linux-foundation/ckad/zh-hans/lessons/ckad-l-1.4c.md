---
id: ckad-l-1.4c
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-1.4
lang: zh-hans
title: 用于临时工作区和共享文件的临时卷
summary: 为一次性数据选择 Pod 级存储，并了解哪些临时卷类型有各自独立的生命周期规则。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/storage/ephemeral-volumes/
  title: Ephemeral volumes (Kubernetes)
  checked: '2026-12-12'
  expect:
  - Ephemeral volumes are specified inline in the Pod spec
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
媒体团队为一个 API Pod 添加了一个生成缩略图的 sidecar。API 将源文件写入共享临时目录，sidecar 在上传前读取这些文件。Pod 被移除后，团队不再需要这些临时文件，但 Pod 运行期间两个容器都必须能看到相同的文件。变更评审必须选择合适的临时卷，并说明它为什么不能替代 API 的持久上传存储。
:::

## 需要了解的内容

### Pod 卷为容器提供共享的文件系统视图

卷属于一个 Pod，并挂载到一个或多个容器中。同一 Pod 内的容器可以通过卷共享文件，即使它们各自的容器文件系统彼此独立。Pod 级卷适用于文件交接、临时工作，以及生命周期应随 Pod 变化的文件。卷名称在 `spec.volumes` 下声明一次；每个参与的容器都将该名称挂载到自己的路径。路径可以不同，但底层指向同一个卷。

常见的 `emptyDir` 卷会在 Pod 被分配到节点时创建。该 Pod 中的容器可以访问其中的内容；Pod 从节点移除时，这些内容也会被删除。容器重启本身不会移除 Pod，因此 `emptyDir` 可以在容器进程重启后继续存在，但无法在 Pod 被替换后保留。在节点排空和控制器滚动更新期间，这一区别很重要：替换后的 Pod 会获得新的临时目录。

### 内存支持的临时空间有不同的资源压力表现

`emptyDir` 默认可以使用节点存储，也可以将内存用作存储介质。内存支持的目录会消耗内存，写入量计入执行写入的容器的内存限制。它不是免费的性能升级。大型临时输出可能造成内存压力并导致容器终止。应将它用于大小可控且已知的临时数据，并为工作负载设置合适的资源请求和限制。

不要将内存支持的卷意外用作持久化层。它与其他 `emptyDir` 卷具有相同的 Pod 生命周期边界。它还会使临时文件的增长直接影响可用内存。对于生成短期缩略图的渲染器，可以通过大小限制为本地使用量设定上限，同时仍需通过监控确认应用是否接近该上限。

### 其他临时卷有各自的管理模型

Kubernetes 还支持生命周期行为超出 `emptyDir` 范围的临时卷源。通用临时卷会在 Pod 规范中嵌入一个声明模板。控制器会为该 Pod 创建 PVC，且该声明的生命周期与 Pod 关联。这种方式可以通过 StorageClass 请求存储，同时让请求与单个 Pod 绑定。它不同于应用有意在 Pod 替换后继续复用的独立 PVC。

某些卷类型会从容器镜像之外提供配置或数据，例如 ConfigMap、Secret 和投射卷。它们通过 Pod 卷机制挂载，但用途不是通用临时存储。Secret 卷用于提供敏感配置，并不是持久化 Secret 存储。ConfigMap 卷用于提供非机密配置。选择卷源时应依据数据的归属和生命周期，而不能仅仅因为它们都出现在 `volumes` 下就视为相同。

### 调度取决于卷源

普通的 `emptyDir` 位于分配给 Pod 的节点上。如果 Pod 被重新调度，其替换 Pod 会获得一个新目录。PVC 支持的卷可能会根据存储系统带来拓扑或挂载约束。通用临时声明会继承其 StorageClass 的置备和调度特性。这些差异可能影响启动时间和节点放置。如果工作负载无法承受临时文件丢失，那么这些文件实际上就不是临时文件，需要明确设计持久化方案。

要让 sidecar 与应用容器共享工作文件，两个容器都要挂载同一个卷名称。应谨慎选择每个容器的路径和挂载模式。只读挂载可以保护输入内容，避免意外修改。sidecar 过早删除文件可能会与主进程发生竞态。Kubernetes 提供共享路径；应用团队仍需负责该路径内的协调、命名和清理。

## 实际工作方式

API 将生成的缩略图写入 `/work/out`，sidecar 从该目录读取文件。Pod 中包含这两个容器，因此单个 `emptyDir` 就可以提供共享的临时工作区。只需声明一次卷，并将其挂载到两个容器中。

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: thumbnail-api
  namespace: media
spec:
  containers:
    - name: api
      image: registry.example.invalid/media/api:v3
      volumeMounts:
        - name: work
          mountPath: /work/out
    - name: publisher
      image: registry.example.invalid/media/publisher:v2
      volumeMounts:
        - name: work
          mountPath: /incoming
          readOnly: true
  volumes:
    - name: work
      emptyDir:
        sizeLimit: 256Mi
```

两个路径名称不同，但两个挂载点显示的是同一批文件。publisher 以只读方式访问目录，从而减少意外修改。大小限制约束卷的请求大小，但不会创建持久化存储。创建后，应验证 Pod 规范并检查容器。可以进行受控测试：在 API 容器中创建标记文件，在 sidecar 中读取该文件，然后移除 Pod，并确认设计并不依赖保留该标记文件。

```bash
kubectl -n media apply -f thumbnail-api.yaml
kubectl -n media get pod thumbnail-api -o yaml
kubectl -n media exec thumbnail-api -c api -- sh -c 'printf sample > /work/out/check.txt'
kubectl -n media exec thumbnail-api -c publisher -- cat /incoming/check.txt
```

选择卷之前，应针对每条数据路径确认其所有者、保留需求和使用者。如果已完成的上传必须保留，应将其写入外部持久化服务或由 PVC 支持的存储中。不要悄悄把临时文件变成业务记录。

| 卷源 | 数据生命周期 | 适用场景 |
|---|---|---|
| `emptyDir` | 在分配到的节点上随 Pod 存续 | 临时文件或容器间交接 |
| 通用临时卷 | 为 Pod 创建的声明，其生命周期与 Pod 关联 | 可随 Pod 丢弃的、按 Pod 置备的块存储或文件系统存储 |
| PVC 引用 | 声明拥有独立生命周期，Pod 替换后可能继续复用 | 工作负载必须在单个 Pod 生命周期之外保留的数据 |
| ConfigMap 或 Secret 卷 | 投射到 Pod 中的配置源 | 设置或凭据，不适用于应用数据存储 |

滚动更新可能会在旧 Pod 仍处于终止过程中时创建新 Pod。每个 Pod 都有独立的 `emptyDir`，因此进行中的交接数据不会自动转移到新版本。如果 sidecar 必须跨越滚动更新边界完成工作，就要明确持久化队列，或协调关闭和排空行为。卷源本身不提供应用级的交付保证。

:::predict 缩略图发布 sidecar 在 API 容器仍运行时可以读取 `/incoming/check.txt`，但 Pod 在滚动更新期间重新创建后，该文件消失了。这说明共享挂载损坏，还是符合预期的 `emptyDir` 生命周期？
这是符合预期的生命周期。两个容器共享 Pod 时能够成功读取，说明它们的挂载指向同一个卷。重新创建 Pod 会生成新的 `emptyDir`，先前的文件不会转移。如果文件必须在替换后保留，应将其存入持久化系统，并将临时交接数据与之分开。
:::

:::warning 常见误区
- **认为容器重启意味着临时空间会更新。** Pod 可能在容器重启期间继续存在，应依据 Pod 生命周期来判断。
- **认为临时空间在重新调度后仍会保留。** 替换 Pod 会获得不同的 `emptyDir`。
- **认为内存介质没有上限。** 它会消耗内存，并影响容器限制和节点压力。
- **将 Secret 或 ConfigMap 用作数据目录。** 这些数据源用于配置，而不是可变的工作输出。
- **默认允许两个容器都进行写入。** 只读挂载可以限制辅助容器能够更改的内容。
- **因为 sidecar 能读取临时输出，就认为它是持久数据。** 共享可见性不会延长卷的生命周期。
:::

:::exam-lens 考试重点
- 临时文件只需保留在单个 Pod 生命周期内时，选择 `emptyDir`。
- 说明多个容器如何将同一卷挂载到不同路径。
- 区分通用临时声明和可复用的 PVC。
- 考虑内存支持卷的内存消耗和节点放置。
- 识别何时所谓的临时存储需求实际上是持久性需求。
:::

## 总结

- Pod 卷是同一 Pod 内容器之间共享文件的机制。
- `emptyDir` 可在容器重启后保留，但不会在 Pod 替换后保留。
- 通用临时存储可以置备一个生命周期与 Pod 关联的声明。
- ConfigMap 和 Secret 卷用于提供配置，而不是持久化应用文件。
- 将每条路径明确归类为临时空间、配置或保留数据。
