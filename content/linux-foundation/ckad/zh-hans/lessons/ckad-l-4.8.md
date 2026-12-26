---
id: ckad-l-4.8
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-4.8
lang: zh-hans
title: 使用安全上下文限制容器
summary: 使用安全上下文限制容器。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-12'
  expect:
  - allowPrivilegeEscalation
  - capabilities
  - readOnlyRootFilesystem
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-12'
  expect:
  - The Pod Security Standards define three different policies
  - Restricted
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
维护窗口期间，目录工作进程改用了非 root UID。健康检查仍能得到响应，但进程无法创建临时文件。镜像将缓存写入 `/var/cache/catalog`。请保留身份限制，只恢复必要路径的写入能力。
:::

## 在正确的层级配置控制

安全上下文可在 Pod 规范中设置 Linux 进程和容器限制。有些控制在 Pod 级别设置，并为其中的容器提供默认值。其他控制属于单个容器，因为不同进程可能需要不同设置。考试任务通常要求您在保留应用行为的同时修改清单，因此请先确定哪个进程需要限制，以及它仍需写入哪些路径。

Pod 级字段包括 `runAsUser`、`runAsGroup`、`runAsNonRoot`、`fsGroup` 和 `seccompProfile`。容器级字段包括 `allowPrivilegeEscalation`、`readOnlyRootFilesystem`、`privileged` 和 `capabilities`。容器级设置可以覆盖适用的 Pod 默认值。不了解字段作用范围时，请勿将每个字段都复制到两个层级。默认值或准入变更可能影响最终对象，因此请检查已准入的 Pod。

`runAsUser` 为进程选择数字 UID。`runAsGroup` 设置进程的主组。`runAsNonRoot: true` 是一项安全检查，可在容器的有效身份为 root 时阻止其启动；它本身不会选择特定 UID。清单可以显式指定 UID，也可以依赖镜像元数据，但镜像文件必须满足该身份所需的读写权限。`fsGroup` 可以影响对受支持挂载卷的组访问权限。它不会递归修复镜像内的所有权限，而且卷的行为取决于卷类型和驱动程序。

## 降低权限且不破坏进程

Linux capabilities 将某些特权操作划分为具名权限。某项操作失败，并不意味着容器需要广泛的 root 权限。`capabilities.drop: ["ALL"]` 会移除 capabilities，狭窄的 `add` 列表则可恢复已知操作所需的 capability。许多应用不需要任何 capability。例如，根据运行时和应用配置，绑定 1024 以下的端口可能需要 `NET_BIND_SERVICE`。更改网络接口或路由是另一种操作，可能需要其他 capabilities。请测试具体需求，而不是添加一整套通用权限。

`allowPrivilegeEscalation: false` 可防止进程通过 set-user-ID 可执行文件等机制获取更高权限。Kubernetes 也将此控制视为与 Linux `no_new_privs` 相关。它不能替代移除不需要的 capabilities、选择非 root 身份或禁止写入文件系统。`privileged: true` 的权限范围大得多，不应被用来消除无法解释的错误。

只读根文件系统会将容器镜像文件系统设为只读，但不会将所有挂载都设为只读。如果程序会写入缓存文件或临时转换输出，请在所需目录挂载显式可写卷。请将可写区域保持在较小范围内，并在 Pod 设计中明确标出。可写的 `emptyDir` 适合临时暂存数据；Pod 删除时，这些数据也会消失。持久化结果应存放在适当管理的持久卷中，而不是意外写入可写层。

seccomp 配置文件会限制系统调用。`RuntimeDefault` 会选择容器运行时的默认配置文件。受支持时，它是一个实用的基线，但不能保证与所有应用兼容。如果配置文件阻止了必需的调用，可能会导致难以理解的启动或运行时错误。请诊断被拒绝的操作，并使用工作负载测试该配置文件。seccomp 不会设置文件权限、授予 API 访问权限，也不会控制网络策略。

## Pod Security Admission

Pod Security Standards 定义了 Privileged、Baseline 和 Restricted 配置文件。Pod Security Admission 可以对命名空间中的选定配置文件执行强制检查、审计或警告，通常还会使用版本标签来固定策略预期。Restricted 会强制执行一系列要求，包括对权限、身份、capabilities、seccomp 和其他字段的控制。通过 `runAsNonRoot` 这样的单项检查，并不能证明整个 Pod 符合 Restricted 配置文件。

准入拒绝会发生在工作负载启动之前。请阅读错误消息并找出具体字段或策略要求。安全的修正方式可能是设置显式的 seccomp 配置文件、移除 capabilities、设置非 root UID，或移除禁止的设置。请勿仅为了让一个 Pod 被接受，就将命名空间的强制级别改得更宽松。准入通过也不能证明应用可以正常运行，或每个可写挂载都是安全的；它只表示该对象通过了已配置的准入检查。

## 示例：媒体转换 Deployment

媒体处理器只会在 `/work` 下写入临时输出，不需要特殊 capability，并且可以使用 UID 10001 和组 10001 运行。此 Deployment 将镜像根文件系统设为只读，并提供一个临时工作目录。运行时默认 seccomp 配置文件和禁用权限提升进一步限制了进程行为。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: media-converter
  namespace: media
spec:
  replicas: 2
  selector:
    matchLabels:
      app: media-converter
  template:
    metadata:
      labels:
        app: media-converter
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      containers:
      - name: converter
        image: registry.example.invalid/media/converter:v3
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities:
            drop: ["ALL"]
        volumeMounts:
        - name: work
          mountPath: /work
      volumes:
      - name: work
        emptyDir: {}
```

此镜像仓库引用仅供说明，必须替换为真实且已批准的镜像。部署前，请确认镜像以 UID 10001 启动，并且 `/work` 是唯一必需的可写路径。如果程序在 `/root/.cache` 下创建缓存时启动失败，优先将缓存移动到 `/work/cache`，而不是将根文件系统改为可写。如果应用会写入其他路径，请判断该路径是否确实需要，并提供所有权合适的狭窄挂载。请勿通过添加 capabilities 来掩盖文件系统权限错误。

通过控制器应用清单，然后等待 Deployment 完成滚动更新。检查生成的 Pod 中保存的 securityContext 和卷挂载。获准时，使用 `kubectl exec` 检查进程 UID 和写入行为；仅成功提交清单无法证明这两者。检查事件和容器日志，查找 `permission denied`、被阻止的系统调用或镜像假设。如果集群的 Pod Security Admission 拒绝该 Pod，请将策略版本和报告的要求与所请求的控制进行比较。只修改导致问题的具体字段，然后再次检查滚动更新。

## 比较各项控制的职责

| 控制 | 主要作用 | 无法证明 |
|---|---|---|
| `runAsUser` / `runAsGroup` | 选择进程 UID 和主 GID | 镜像中每个文件和挂载文件都具有正确的所有权 |
| `runAsNonRoot` | 拒绝有效身份为 root 的进程 | 指定某个非 root UID，或满足完整的 restricted 配置文件 |
| `allowPrivilegeEscalation: false` | 阻止进程执行路径中的权限提升 | 移除已有 capabilities 或禁止文件系统写入 |
| `capabilities.drop` | 移除选定的 Linux capability 权限 | 只读存储或系统调用过滤 |
| `readOnlyRootFilesystem` | 阻止写入容器根文件系统 | 单独挂载的卷也为只读 |
| `seccompProfile` | 过滤系统调用 | 文件权限、API 授权或网络访问 |
| Pod Security Admission | 在准入阶段依据命名空间策略检查对象 | Pod 被准入后的运行时正确性 |

:::warning 常见问题
- **只设置 `runAsNonRoot`。** 请指定或确认有效 UID，并确保镜像权限支持该身份。
- **认为 `fsGroup` 会修复镜像目录的所有权。** 请检查受影响的路径属于挂载卷还是镜像的一部分。
- **将权限提升控制等同于移除 capabilities。** 请根据两者各自的作用分别配置。
- **将根文件系统设为只读，却不映射写入路径。** 请为必需的暂存数据提供专用可写挂载。
- **通过添加 capability 解决文件所有权问题。** 请先验证失败的操作，再更改进程权限。
- **将准入成功视为运行时安全行为的证明。** 滚动更新后，请确认进程身份、写入情况和应用日志。
:::

:::exam-lens 考试重点
- 根据字段的文档行为，将字段放在 Pod 级或容器级。
- 区分 UID 选择与 `runAsNonRoot` 检查。
- 将移除 capability 与权限提升控制用作不同的限制措施。
- 根文件系统设为只读时，通过显式挂载保留必需的写入能力。
- 解读 Pod Security Admission 消息并验证生成的 Pod。
:::

## 总结

- Pod 和容器安全上下文会在不同作用范围应用控制。
- 进程身份、capabilities、权限提升、文件系统访问和 seccomp 解决的是不同问题。
- 只读根文件系统可以与范围明确的可写暂存挂载共存。
- Pod Security Admission 会在对象准入时强制执行配置文件。
- 滚动更新后，请验证已准入的 Pod 和应用行为。

:::predict 容器现在以 UID 10001 运行，并使用只读根文件系统。它在写入 `/var/cache/catalog` 时因权限错误退出；镜像以前以 root 身份写入该路径。UID 设置和文件系统设置中，哪一项更能解释问题？应收集什么证据？

只读根文件系统可以直接解释该路径的写入失败。检查容器安全上下文和挂载列表；如果应用需要缓存路径，则在该路径提供专用可写卷。保留非 root 身份，并在发布后验证所有权和写入成功。
:::

```oca-lab
{
  "id": "ckad-security-context-write-path",
  "type": "branch",
  "title": "恢复一个必需的写入路径",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "非 root worker 除缓存写入外运行正常。Pod 使用只读根文件系统。在修改安全上下文前，选择下一步证据检查。",
      "choices": [
        {
          "label": "检查运行中 Pod 中确切被拒绝的路径、有效 UID 和已挂载卷。",
          "verdict": "best",
          "outcome": "可确定缓存所在的文件系统。",
          "explain": "这可以确认故障来自只读根文件系统还是路径所有权。如果证据表明缓存路径缺少可写挂载，请继续到第二个节点。",
          "next": "resolution"
        },
        {
          "label": "设置 `privileged: true` 并重启 Pod。",
          "verdict": "avoid",
          "outcome": "容器获得了与缓存无关的权限。",
          "explain": "这会在尚未证实原因时授予广泛特权，并削弱预期的限制。"
        }
      ]
    },
    "resolution": {
      "prompt": "进程以 UID 10001 运行。`/var/cache/catalog` 位于只读根文件系统上，且该路径没有挂载卷。哪项变更符合证据？",
      "choices": [
        {
          "label": "将整个根文件系统改为可写，并以 UID 0 运行。",
          "verdict": "avoid",
          "outcome": "UID 限制和只读根文件系统均被取消。",
          "explain": "这会移除两项控制措施，超出已证明的应用需求。"
        },
        {
          "label": "在 `/var/cache/catalog` 挂载专用可写卷，保留非 root 运行方式，并验证缓存写入。",
          "verdict": "best",
          "outcome": "缓存有了独立的可写路径。",
          "explain": "范围明确的可写挂载可以处理观察到的路径，同时保留身份和根文件系统限制。"
        }
      ]
    }
  }
}
```
