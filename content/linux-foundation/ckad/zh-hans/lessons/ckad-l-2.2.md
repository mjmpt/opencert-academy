---
id: ckad-l-2.2
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.2
lang: zh-hans
title: 管理 Deployment 和滚动更新
summary: 安全地更改 Deployment 模板、监控发布进度，并从有问题的修订版本恢复。
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments (Kubernetes)
  checked: '2026-12-12'
  expect:
  - A Deployment provides declarative updates for Pods and ReplicaSets
  - maxUnavailable
- url: https://kubernetes.io/docs/concepts/workloads/controllers/replicaset/
  title: ReplicaSets (Kubernetes)
  checked: '2026-12-12'
  expect:
  - maintain a stable set of replica Pods running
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
支付团队在计划的维护窗口期间更改 API 镜像。清单顺利应用，但新 Pod 因镜像使用了重命名后的健康检查端点而未能通过就绪检查。管理员需要了解 Deployment 与 ReplicaSet 的关系、检查发布状态，并恢复到上一个正常工作的修订版本，而无需手动删除健康的 Pod。本课使用声明式更新和控制器证据，使更改过程可供审查。
:::

## 需要了解的内容

### Deployment 模板是修订版本的边界

Deployment 描述一组 Pod 的期望状态。它管理 ReplicaSet，由 ReplicaSet 维护一组稳定且匹配的副本。当 Pod 模板字段发生变化时，Deployment 会创建新的 ReplicaSet，并在扩展新 ReplicaSet 的同时缩减先前的 ReplicaSet。仅更改副本数量不会改变 Pod 模板修订版本。更改容器镜像、命令、标签或其他模板字段则会改变。

Pod 模板是审查的基本单位。Deployment 选择器必须匹配其 Pod 模板中的标签，并且创建后应保持不变。仅更改镜像的更新仍会创建新的模板修订版本。添加到模板的标签可能影响 Service 和其他选择器，因此请检查完整差异，而不要只关注镜像字符串。使用声明式清单，让期望状态清晰可见且可重现。

### 滚动更新在可用性和速度之间取得平衡

对于使用 RollingUpdate 策略的 Deployment，`maxSurge` 限制更新期间超过期望副本数的 Pod 数量。`maxUnavailable` 限制更新期间不可用的副本数量。这些值可以是绝对数量或百分比。如果省略，则会应用 API 默认值；请检查渲染后的对象，而不要依赖记忆中的默认值。两者都设为零是无效的，因为控制器将无法添加或移除 Pod。

可用性取决于副本数、调度容量、镜像拉取时间、就绪探针以及应用行为。新 Pod 未能通过就绪检查时，发布可能会暂停。Deployment 控制器会继续协调，但进度截止时间可能导致系统报告发布停滞状态。命令 `kubectl rollout status` 会等待发布状态，但不会修复故障镜像或探针。进度停止时，请诊断新的 ReplicaSet 和 Pod。

### 修订版本历史支持受控回滚

Pod 模板发生变化时，Deployment 控制器会记录修订版本。`kubectl rollout history` 会列出修订版本，`kubectl rollout undo` 会恢复到先前的模板修订版本。撤销操作会创建一个朝先前模板更新的新过程，不会抹去事件历史。请验证最终镜像和发布状态。回滚不会回滚应用数据。如果新版本写入了不兼容的持久化数据，恢复旧容器可能无法恢复服务。

也可以在组装多项模板编辑时暂停发布，然后恢复发布，让控制器应用合并后的更改。暂停操作应当审慎且时间短。暂停的 Deployment 不会按预期推进，因此变更流程必须记录由谁负责恢复发布。对于简单的考试任务，直接更新镜像并检查状态通常更清晰，除非题目要求将多项编辑组合处理。

### 按顺序诊断控制器链

先检查 Deployment 的期望副本数、可用副本数、策略和状态条件。然后检查其 ReplicaSet，以识别旧修订版本和新修订版本。最后检查由新 ReplicaSet 管理的 Pod，查看调度失败、镜像拉取错误、容器退出和就绪检查失败。这一顺序遵循所有权链，有助于缩小问题范围。删除故障 Pod 通常会导致 ReplicaSet 使用相同的故障模板创建另一个 Pod。

成功后，旧 ReplicaSet 可能仍会保留，但副本数已缩减，以便 Deployment 支持回滚。不要将它的存在误认为存在重复的活动工作负载。请比较期望、当前、就绪和可用副本数，并观察发布直至控制器稳定。如果容量不足导致突增 Pod 无法调度，只有在了解对可用性的影响后才调整更新策略。匆忙增加不可用副本数，可能会把可恢复的错误发布变成服务中断。

## 实际工作原理

检查当前镜像和发布状态，然后通过 Deployment 接口更新模板。示例使用 `prod` 命名空间中已存在的 Deployment `payments-api`。

```bash
kubectl -n prod get deployment payments-api -o wide
kubectl -n prod rollout status deployment/payments-api
kubectl -n prod set image deployment/payments-api api=registry.example.invalid/payments/api:v12
kubectl -n prod rollout status deployment/payments-api --timeout=120s
kubectl -n prod get deployment,replicaset,pods -l app=payments-api
```

如果发布停滞，请检查事件和新 Pod，再决定是否撤销更新。

```bash
kubectl -n prod describe deployment payments-api
kubectl -n prod get pods -l app=payments-api
kubectl -n prod describe pod <new-pod-name>
kubectl -n prod rollout history deployment/payments-api
kubectl -n prod rollout undo deployment/payments-api
kubectl -n prod rollout status deployment/payments-api --timeout=120s
```

撤销命令会恢复先前的 Pod 模板。请确认最终镜像是已知正常工作的镜像，并且可用副本数已恢复。如果故障原因是探针路径不匹配，事件和容器日志会指出这一原因。请在变更记录中保留失败修订版本的证据；控制器历史和时间戳有助于事件审查。

| 策略 | 替换行为 | 适用场景 |
|---|---|---|
| `RollingUpdate` | 在突增和不可用数量限制内添加和移除 Pod | 版本可短暂共存的常规更新 |
| `Recreate` | 先终止旧 Pod，再创建新 Pod | 版本无法安全地同时运行且可接受停机 |
| 手动删除 Pod | 控制器会根据相同模板重新创建 Pod | 从单个 Pod 故障中恢复，不适用于回滚模板 |

更改 Deployment 镜像会更新模板并启动发布。删除一个运行异常的 Pod 不会更改模板，也无法修复镜像、命令或探针。Recreate 策略可以避免新旧版本重叠运行，但替代 Pod 启动期间会出现服务间隙。滚动策略可以维持可用性，但需要足够的容量，并要求新旧版本在重叠期间保持向后兼容。

控制器根据期望状态执行操作，而不是根据发布工单或镜像仓库事件执行。更新 Pod template 会创建新的 ReplicaSet 并启动协调过程。调整 Deployment 的副本数只会改变期望副本数，本身不会创建新 revision。如果新 Pod 无法变为 ready，或 quota 阻止其调度，rollout 可能因进度停滞而暂停。修改策略前，先查看 Deployment conditions 和 ReplicaSet events。rolling update 中，`maxUnavailable` 和 `maxSurge` 用于限制可用性变化与额外 Pod 数量之间的取舍。其值应符合副本数和集群可用容量。两个字段设为零时的行为并不相同，因此应查阅 API 文档，不能假设含义一致。

:::predict 新 Deployment 修订版本已出现在 ReplicaSet 列表中，但其 Pod 未处于 Ready 状态，滚动更新也停止了。镜像拉取成功，事件显示就绪探针失败。回滚是首要诊断步骤吗？
不是。现有证据指向一个正在运行但就绪条件失败的修订版本，而不是镜像缺失。先检查 Pod 事件、配置的路径和端口，以及应用响应。如果确认该修订版本有问题，或变更窗口要求恢复，再有计划地回滚，然后修正模板。仅凭修订版本号无法解释故障。
:::

:::warning 常见问题
- **把成功应用配置视为成功发布。** 请等待发布状态，并检查可用副本数。
- **反复删除失败的 Pod。** 它们所属的 ReplicaSet 会使用相同的故障模板重新创建 Pod。
- **未检查数据影响就撤销更新。** 模板回滚不会撤销数据库或队列中的更改。
- **假设每次编辑都对应一个历史修订版本。** 模板更改会创建修订版本，单独更改副本数则不会。
- **设置激进的可用性边界以加快发布。** 更多副本不可用会降低服务容量。
- **在更新期间更改 Deployment 选择器。** 选择器是稳定的所有权契约，不应修改。
:::

:::exam-lens 考试重点
- 沿着 ReplicaSet 到 Pod 的关系追踪 Deployment 的所有权。
- 判断哪些编辑会创建新的 Pod 模板修订版本。
- 说明突增和不可用数量限制如何影响滚动更新。
- 使用发布状态和历史记录验证更新或从更新中恢复。
- 区分删除 Pod 与恢复 Deployment 模板。
:::

## 总结

- Deployment 管理 ReplicaSet，ReplicaSet 维护匹配的 Pod。
- 模板更改会触发新的修订版本和替换流程。
- 滚动更新的数量限制会在发布速度和可用性之间产生权衡。
- 发布状态报告进度，事件和 Pod 详情说明故障原因。
- 撤销更新会恢复模板修订版本，不会回滚外部应用数据。
