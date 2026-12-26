---
id: cks-l-039
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-6.4
lang: zh-hans
title: 保持运行时文件系统不可变
summary: 使应用容器在运行时处于只读状态，并且仅提供其所需的明确可写路径。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Configure a Security Context for a Pod or Container (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Mounts the container's root filesystem as read-only
  - readOnlyRootFilesystem
- url: https://kubernetes.io/docs/concepts/storage/volumes/
  title: Kubernetes volumes
  checked: '2026-12-13'
  expect:
  - A volume is a directory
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
一家区域性支付处理商在一次生产事故后收到审计问题：一个 Web 容器在事故期间将诊断脚本写入了自身的镜像文件系统。该工作负载以非 root UID 运行，但这个身份仍然可以更改可写镜像目录中的文件。平台团队需要确保部署从已知镜像启动，并将运行时写入限制在经过审核的临时位置或数据位置。
:::

## 需要了解的内容

### 不可变性保护什么

容器镜像是打包好的起点，并不能保证正在运行的容器保持不变。可写根文件系统允许进程在容器的可写层中创建、替换或删除文件。这会使事件响应更加复杂，因为调查人员无法假设运行中的进程仍然只使用经批准镜像提供的文件。意外写入也会在该容器的整个生命周期内持续存在，尽管替换容器可能会再次从原始镜像启动。

Kubernetes 在容器安全上下文中提供 `readOnlyRootFilesystem`。将其设为 `true` 会以只读方式挂载容器根文件系统。这是一项运行时控制。它不会重新构建或签署镜像，也不会阻止写入单独挂载的可写卷。应将它视为纵深防御的一部分，同时还需采用可信镜像交付、最小权限、资源隔离和监控。

此设置属于单个容器。Pod 可以包含多个容器，包括边车容器和 init 容器。应检查每个容器的安全上下文，而不要假设 Pod 级设置会自动约束每个容器。即使应用容器为只读，仍可写入自身根文件系统的边车容器也可能引入可变状态。

### 提供有意设置的可写路径

有些程序需要临时文件、套接字、缓存或持久应用数据。只读根文件系统会让未记录的写入假设变成明显的启动或运行时错误。正确的做法是找出确切路径及其用途，然后在该路径挂载卷。对于 Pod 删除时可以丢弃的数据，适合使用 `emptyDir`。对于生命周期必须长于 Pod 的数据，应使用持久卷。投射卷可以提供配置或凭据，不应将其用作应用临时空间。

只挂载所需的最小目录。如果应用需要 `/var/cache/service`，在整个 `/var` 上挂载卷会隐藏更多镜像目录树内容，并扩大可写范围。将可执行文件目录、软件包数据库和应用代码等敏感路径保留在可写挂载之外。检查镜像预期的所有权和容器运行时 UID，确保进程无需 root 即可写入目标卷。

只读挂载并不意味着挂载内的数据不可变。它表示底层根文件系统受到保护，而单独挂载的路径遵循自身的访问模式和权限。检查挂载的 `readOnly` 字段、卷类型和生命周期。可写的 `emptyDir` 是临时的，但在 Pod 生命周期内仍可能存放攻击者控制的内容。持久卷则可能在重启后保留这些内容。应根据数据敏感性和保留需求选择卷。

### 将不可变性与 Pod 安全性结合起来

运行时文件系统保护是其他容器控制的补充，但不能替代它们。以非 root 用户身份运行的进程仍可能修改该 UID 所拥有的文件。删除 Linux 功能可降低内核权限，但不会使文件系统变为只读。Seccomp 会过滤系统调用，AppArmor 可以限制程序行为，但两者都不能确保镜像路径无法更改。每种控制措施解决的问题各不相同。

Pod Security Standards 定义了命名空间准入级别和对 Pod 规范的限制。它们有助于执行广泛的基线要求，但应用团队仍需测试工作负载在根文件系统只读且仅挂载范围狭窄的可写卷时能否正常运行。策略拒绝可在推出之前提供有用反馈。成功通过准入并不能证明应用的运行时行为安全或运行正确。

进程报告“只读文件系统”时，不要立即放宽设置。先从应用日志中找出路径，然后确定该写入是否符合预期。如果是临时写入，就挂载专用临时目录。如果是日志目标，在平台日志管道会收集标准输出和标准错误的情况下，优先使用它们。如果是应用状态，则应判断它是否应该存放在持久化存储中，而不是容器层中。

## 实际运行方式

一个团队在非生产命名空间中测试服务。该服务会在 `/run/renderer` 下写入短期存在的渲染模板，并通过对象存储集成保存持久上传内容。其镜像代码和可执行文件应保持不变。团队为渲染器挂载一个以内存为后端的临时目录，并将上传内容保存在容器文件系统之外。

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: report-api
  namespace: billing
spec:
  replicas: 2
  selector:
    matchLabels:
      app: report-api
  template:
    metadata:
      labels:
        app: report-api
    spec:
      containers:
      - name: api
        image: registry.example.invalid/billing/report-api:v4.8.2
        securityContext:
          runAsNonRoot: true
          readOnlyRootFilesystem: true
          allowPrivilegeEscalation: false
        volumeMounts:
        - name: renderer-tmp
          mountPath: /run/renderer
      volumes:
      - name: renderer-tmp
        emptyDir:
          medium: Memory
```

镜像引用仅供说明，必须替换为组织批准的不可变镜像引用。应用更改前，检查 Deployment 并确认选择器仍与 Pod 模板标签匹配。在测试命名空间中应用更改，并等待推出完成。然后检查 Pod 事件和应用日志。启用只读模式后出现的崩溃循环通常能指出未记录的写入路径。不要仅凭通用错误推断路径；应捕获确切路径名，并使用相同镜像和运行时设置重现问题。

```sh
kubectl apply -f report-api.yaml
kubectl -n billing rollout status deployment/report-api
kubectl -n billing get pods -l app=report-api
kubectl -n billing logs deployment/report-api
```

测试正常请求、启动、就绪检查、关闭钩子和计划任务。确认应用可以写入 `/run/renderer`，无法修改其应用文件，也不依赖可写主目录或 `/tmp`。精简镜像中可能没有基于 shell 的检查，因此优先使用应用健康检查，或使用经批准且共享目标挂载的诊断容器。不要仅仅为了测试此属性而向生产镜像添加调试工具。

测试后，检查实际生效的 Pod 规范，而不要只依赖源清单。准入控制器可能会修改字段，Helm chart 或部署控制器也可能生成其他容器。检查每个容器的 `securityContext` 和 `volumeMounts`。同时检查挂载是否遮蔽了启动所需的镜像内容。在非空镜像目录上挂载卷，可能会使进程无法看到其中原有的文件。

| 设计选择 | 适用场景 | 审核问题 |
|---|---|---|
| 只读根文件系统 | 可执行文件和镜像提供的配置 | 是否有进程需要修改此路径？ |
| 内存后端 `emptyDir` | 小型临时运行时文件 | Pod 删除时数据丢失是否可以接受？ |
| 磁盘后端 `emptyDir` | 可能超出内存预算的临时文件 | 敏感数据是否可能留在节点存储中？ |
| 持久卷 | 必须在 Pod 替换后保留的数据 | 是否定义了保留期限和访问控制？ |
| 对象或数据库服务 | 共享的持久应用数据 | 访问是否经过身份验证且范围受限？ |

```oca-lab
{
  "id": "cks-l-039-branch-lab",
  "type": "branch",
  "title": "不可变文件系统诊断",
  "prompt": "应用在文档所述的临时渲染路径报告 EROFS。",
  "start": "triage",
  "nodes": {
    "triage": {
      "prompt": "应用在文档所述的临时渲染路径报告 EROFS。",
      "choices": [
        {"label": "在 /run/renderer 挂载专用临时卷，并在根文件系统仍为只读时重复启动、渲染和重启检查。", "next": "resolution", "verdict": "best", "outcome": "只有文档所述的临时路径可写", "explain": "狭窄挂载满足已观察到的需求，同时保护可执行文件和配置路径。"},
        {"label": "对 Pod 中每个容器都禁用 readOnlyRootFilesystem。", "verdict": "avoid", "outcome": "缺少证据却扩大了可写范围", "explain": "一个路径失败不足以成为放宽所有容器文件系统的理由。"}
      ]
    },
    "resolution": {
      "prompt": "渲染测试通过。推出记录应包含什么？",
      "choices": [
        {"label": "只记录 Pod 已变为 Ready。", "verdict": "avoid", "outcome": "就绪状态不能说明可写路径或替换后的持久性。", "explain": "就绪状态缺少安全细节"},
        {"label": "记录挂载路径、卷生命周期、安全上下文、渲染和重启结果，以及其余可写路径。", "verdict": "best", "outcome": "运维边界可供审查", "explain": "审查者可以检查确切例外及其数据生命周期。"}
      ]
    }
  }
}
```

:::predict 非 root 的 report-api 容器设置了 readOnlyRootFilesystem=true，在 /run/renderer/job-17 创建文件时报告 EROFS；该路径是文档所述的临时目录，上传已使用对象存储。什么狭窄变更符合证据？

在 /run/renderer 挂载专用可写临时卷，并在保持根文件系统只读的情况下重新测试。故障指向临时路径，而上传已有持久化目标。
:::

:::warning 常见问题
- **启用设置却不测试写入。** 列出运行时路径，并在推出前测试启动、请求、维护任务和关闭流程。
- **将宽泛目录设为可写。** 只挂载应用所需的子目录，以免遭到入侵的进程修改附近的镜像文件。
- **误以为非 root 就意味着不可变。** 非 root 进程可以更改其拥有的文件。应使用明确的文件系统设置并设置合适的所有权。
- **让边车容器不受约束。** 应分别检查每个容器，包括 init 容器和注入的代理。
- **意外持久化临时数据。** 应根据数据的生命周期和敏感性选择临时卷或持久卷。
- **为消除错误而禁用保护。** 使用日志和可重现测试找出所需路径；如果理由充分，再添加范围狭窄的挂载。
:::

:::exam-lens 考试重点
- 识别 `readOnlyRootFilesystem` 是容器级安全上下文控制项。
- 区分容器根文件系统与单独挂载的可写卷。
- 为所需写入选择合适的临时位置或持久位置。
- 通过找出确切写入路径来诊断工作负载故障，然后再更改策略。
:::

## 总结

- 只读根文件系统可将运行时写入限制在镜像支持的容器层之外。
- 工作负载仍可通过单独挂载的可写卷进行写入。
- 应为 Pod 中的每个容器应用并测试此控制。
- 将可写挂载限制在狭窄范围内，并有意选择其生命周期。
- 将写入失败视为需要审核的应用需求证据。
