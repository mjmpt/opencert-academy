---
id: cks-l-028
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-4.1
lang: zh-hans
title: 满足工作负载模板中的 Restricted Pod 要求
summary: 应用满足 Restricted 策略的 Pod 级安全设置，并诊断容器模板中的准入失败。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/pod-security-standards/
  title: Pod Security Standards (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Containers must be required to run as non-root users
  - Privilege escalation
  - Capabilities
- url: https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
  title: Container security context
  checked: '2026-12-13'
  expect:
  - runAsUser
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
一家软件公司已在其 payments 命名空间中启用 Restricted 警告。下一版本包含一个仍以 root 身份运行的 init 容器，而应用容器为旧启动脚本请求了一项 Linux capability。部署团队需要更新 Pod 模板、保持服务行为不变，并了解哪些字段会在每个容器中进行检查。
:::


:::predict 某 Deployment 在 Restricted 策略下被拒绝；准入信息指出缺少 seccomp 配置文件，且容器允许权限提升，而镜像以非 root UID 运行。模板需要做的最小有效修正是什么？
在 Pod 模板中指定符合要求的 seccomp 配置文件，并设置 `allowPrivilegeEscalation: false`。保留现有非 root UID 设置，再用准入检查验证模板。
:::

## 需要了解的内容

### 要求适用于整个 Pod

Restricted 策略包含所有 Baseline 检查，并增加了强化控制。它会检查 Pod 规范，包括常规容器、init 容器，以及适用该控制的临时容器。只要有一个容器不合规，Pod 就可能无法通过验证。不要只检查主应用容器。Sidecar 和初始化步骤都属于同一个安全边界。

标准允许在 Pod 级别指定某些字段，使所有容器继承预期设置。也可以通过容器级设置表达有意的选择。设置了 Pod 级值时，应避免容器值与其冲突。在模板中明确策略可以简化审查，并减少工作负载之间的配置偏差。

### 非 root 执行和权限提升

Restricted 要求容器以非 root 身份运行。`runAsNonRoot: true` 表示运行时不得以 UID 0 启动容器。镜像声明非 root 用户很有帮助，但符合策略的 Pod 应明确写出预期约束。如果镜像使用数字用户 ID，请确保配置的身份适用于该镜像及其文件权限。

Restricted 还要求 Linux 容器设置 `allowPrivilegeEscalation: false`。这会限制进程通过 set-user-ID 或 set-group-ID 文件等机制获得高于其父进程的权限。但这并不意味着每个进程都无害，也不意味着容器无法访问挂载的数据。应将其与非 root 身份、最小权限和经过谨慎选择的挂载结合使用。

### Seccomp 和 Linux capabilities

Restricted 要求显式指定 seccomp 配置文件。允许的类型为 `RuntimeDefault` 和 `Localhost`。运行时默认配置文件会应用容器运行时的默认配置文件。Localhost 配置文件会指定节点上安装的配置文件。只有在节点配置流程能可靠分发该配置文件时，才选择 Localhost。未设置配置文件或使用 `Unconfined` 都不符合 Restricted 要求。

容器必须丢弃 `ALL` capabilities。Restricted 仅允许重新添加 `NET_BIND_SERVICE`。Linux capabilities 将特定特权操作划分为更细的单元，但每添加一项 capability 都会扩大进程的能力范围。如果应用请求其他 capability，应调查能否通过更改端口、文件所有权或设计来满足需求。不要在不了解操作的情况下，仅为消除启动错误而添加 capability。

### 其他重要检查

Restricted 会限制共享主机命名空间、hostPath 卷、主机端口和卷类型。允许的卷类型包括 ConfigMap、CSI、DownwardAPI、emptyDir、ephemeral、persistentVolumeClaim 和 projected 等常见类型。即使安全上下文正确，使用不支持的卷类型也可能导致 Pod 失败。该配置文件还涉及 proc 挂载行为和卷组处理等字段。请检查当前版本的要求，不要假设记忆中的列表完整无遗漏。

策略强制执行与运行时行为是两回事。Pod 可能通过准入检查，但随后因镜像在非 root UID 下无法写入数据目录而失败。请在有代表性的环境中验证文件系统所有权和应用启动情况。反过来，通过授予更广泛权限来让应用正常工作，可能会削弱安全控制。优先调整镜像或挂载路径，以支持所选身份。

## 实际操作方式

payments 团队检查 init 容器、应用容器和 sidecar。他们移除了需要特权访问的过时启动步骤，更新镜像以使用稳定的非 root 身份运行，并指定共享的 Pod 默认设置。精简后的模板如下：

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: payments-check
spec:
  securityContext:
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
  - name: app
    image: registry.example.invalid/payments/app:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
  initContainers:
  - name: prepare
    image: registry.example.invalid/payments/prepare:4.2
    securityContext:
      allowPrivilegeEscalation: false
      capabilities:
        drop:
        - ALL
      runAsUser: 10001
```

该示例声明了非 root 的 Pod 默认设置，并为每个容器指定非 root 数字用户 ID。两个容器都禁用了权限提升，并丢弃所有 capabilities。Pod 级 seccomp 设置为未覆盖该设置的容器提供配置文件。团队仍需确认这些镜像确实支持 UID 10001，并检查是否有任何 init 步骤需要使用其他可写目录。

在启用强制执行之前，请将模板应用到带有 Restricted 警告和审计标签的命名空间中。检查警告输出和服务器事件，然后测试工作负载的就绪状态和文件写入。如果 Pod 被拒绝，请阅读准入消息，并将其中提到的字段与适用配置文件进行比较。如果 Pod 获准但发生崩溃，请检查容器日志和文件系统权限。这是两类不同的故障，需要采用不同的修复方式。

通过受控发布检查 Deployment 的滚动更新。确认新的 ReplicaSet 中有就绪 Pod，验证服务健康状况，并保留之前已知良好的镜像以便回滚。命名空间准备就绪后，将其策略更改为强制执行所选版本的 Restricted。也要测试临时调试工作流，因为调试容器仍是 Pod 容器，可能受相同要求约束。

## 对比

| 控制项 | Restricted 预期要求 | 运维检查 |
|---|---|---|
| 用户身份 | 要求以非 root 身份运行 | 确认镜像和卷权限支持该 UID |
| 权限提升 | 将 `allowPrivilegeEscalation` 设置为 false | 移除对 set-user-ID 行为的依赖 |
| Seccomp | 设置 `RuntimeDefault` 或 `Localhost` | 确保每个目标节点上都存在指定的 Localhost 配置文件 |
| Capabilities | 丢弃 `ALL`；仅在需要时添加 `NET_BIND_SERVICE` | 更改应用前，明确具体操作 |
| 卷 | 使用策略允许的类型 | 检查 Pod 卷以及容器设置 |

:::warning 常见陷阱
- **只强化主容器。** 也要检查 init、sidecar 和临时容器。
- **设置非 root 后不测试写入。** 验证镜像所有权和挂载目录权限。
- **未设置 seccomp。** Restricted 要求在 Pod 或容器范围内显式指定允许的配置文件。
- **只在一个容器中丢弃 capabilities。** 检查所有容器，并仅保留有具体理由且允许的 capability。
- **将准入成功与应用健康混为一谈。** 策略检查后，验证就绪状态和服务行为。
- **使用 Localhost 配置文件但未确保节点一致。** 先通过节点管理分发并验证该配置文件。
:::

:::exam-lens 考试重点
- 将 Restricted 要求对应到用户身份、权限提升、seccomp、capabilities 和卷。
- 判断为何任何一个包含的容器违反要求都可能导致 Pod 失败。
- 区分准入拒绝与运行时启动或权限问题。
- 选择能够保持最小权限的安全修复方案，而不是授予广泛访问权限。
:::

## 总结

- Restricted 会检查完整的 Pod，包括其中的容器和卷。
- 设置非 root 执行、禁用权限提升、配置 seccomp，并丢弃不必要的 capabilities。
- 启用强制执行前，验证镜像和卷权限。
- 策略失败时查看准入消息；应用失败时查看运行时证据。
- 在策略发布期间确认服务健康状况和回滚准备情况。
