---
id: cka-l-2.1b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: zh-hans
title: "回滚 Deployment 并查看 rollout 历史"
summary: "使用 kubectl rollout undo 撤销失败的 rollout、检查 revision 历史并安全暂停 rollout。"
origin: ai-draft
sources:
  - url: https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments, rollback and revision retention (Kubernetes v1.37)"
    checked: 2026-12-23
    expect: ["revisionHistoryLimit", "You cannot rollback a paused Deployment"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_history/
    title: "kubectl rollout history"
    checked: 2026-12-23
    expect: ["--revision"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_rollout/kubectl_rollout_undo/
    title: "kubectl rollout undo"
    checked: 2026-12-23
    expect: ["--to-revision", "--dry-run"]
---

:::brief 发布故障：Pod 已就绪，结账仍然报错
`stage` 命名空间中的 `checkout` Deployment 更新到修订版本 12 后有三个可用副本，但一笔正常的测试订单返回应用错误。发布负责人批准恢复已验证的修订版本 11 所用的模板。工单还要求保留故障证据，防止流水线重新上线故障版本，并证明恢复后同一笔测试订单能够成功。
:::

## 选择回滚版本前先确定变更内容

先读取当前 kubeconfig 上下文和工单所指命名空间中的 Deployment。记录正在使用的模板配置、镜像和发布注解。如果不清楚使用了哪个镜像，从 Deployment 查看它管理的 ReplicaSet。对照故障时间、滚动更新和流水线记录。滚动更新成功表明控制器满足了完成条件，应用仍需通过实际请求验证。

用 `kubectl rollout history` 查看目标 Deployment 当前可以使用的修订版本。再加上 `--revision` 查看一个候选版本，输出会显示保存的 Pod 模板。即使变更说明为空，也可以用镜像名、环境变量和卷引用区分两次发布。变更说明来自发布注解，记录的准确性取决于发布流程。查阅工单或代码仓库，确认该候选模板曾通过相关功能测试。

Kubernetes 将修订历史保留在旧 ReplicaSet 中。`revisionHistoryLimit` 控制要保留的旧 ReplicaSet 数，默认值为 10。清理在 Deployment 达到完成状态后开始，因此连续失败的滚动更新可能暂时留下更多 ReplicaSet。设为 0 时，清理完成后无法利用旧历史回滚。如果所需修订版本已经消失，就从版本库取回批准的清单，并确认对应镜像和配置仍然存在。仅凭编号选择倒数第二个版本，可能会重新引入另一个故障。

| 证据 | 可以确定什么 | 接下来检查什么 |
|---|---|---|
| `kubectl rollout history` | 目标 Deployment 有哪些修订版本 | 查看选定版本的模板 |
| `kubectl rollout status` | 所监视滚动更新的进展 | 发出应用层测试请求 |
| `kubectl get replicasets` | 每个模板的副本数和就绪情况 | 核对使用中的镜像和端点 |
| 流水线日志和清单仓库 | 交付工具会应用什么期望状态 | 把恢复措施同步到配置源 |

## 恢复选定的 Pod 模板

Kubernetes 的[滚动更新回滚示例](https://v1-37.docs.kubernetes.io/docs/concepts/workloads/controllers/deployment/#rolling-back-a-deployment)用 `--to-revision` 选择一个修订版本。这里将目标改为 `stage` 中的 `checkout`，对象名和编号都是示例。在获得授权的实验环境中，换成已经确认的 Deployment 和修订版本。历史命令只读取数据。省略 `--dry-run` 的撤销命令会修改 Deployment，并可能替换 Pod。

```bash
kubectl config current-context
kubectl -n stage rollout history deployment/checkout
kubectl -n stage rollout history deployment/checkout --revision=11
kubectl -n stage rollout undo deployment/checkout --to-revision=11 --dry-run=server
kubectl -n stage rollout undo deployment/checkout --to-revision=11
kubectl -n stage rollout status deployment/checkout --timeout=2m
```

服务器端试运行让 API 校验请求，且不持久化这项修改。它不能验证 Pod 启动、镜像拉取、数据库迁移兼容性或就绪状态。发送实际请求前，要看清将要恢复的修订版本。如果交付工具持续应用错误版本，则应与工具的负责人制定回滚顺序，或者让该工具应用修复。否则手工回滚成功之后，下一次同步可能再次部署故障版本。

执行撤销会使用旧 Pod 模板开始一次新的滚动更新。它不会还原 Deployment 中的所有字段，也不会恢复命名空间中的其他对象。比如回滚前已经扩容到五个副本，就应单独核对期望副本数，不能假定撤销会回到三个。如果旧模板也引用同名的可变 ConfigMap，替换后的 Pod 仍会读取当前的 ConfigMap。还原 Pod 模板也不会撤销数据库架构迁移。在把请求交给较早的应用版本前，确认兼容性，或者按照应用的恢复流程处理数据。

:::predict 修订版本 11 引用了 `checkout-settings`。发布修订版本 12 时，团队只修改了该 ConfigMap 的内容，保留其名称。撤销能恢复旧的配置值吗？
不能。撤销恢复的是旧模板中保存的引用。ConfigMap 是独立的 API 对象，恢复值需要单独应用批准的配置版本。
:::

## 暂停适用于集中准备多项变更

暂停 Deployment 后，可以先编辑多处 Pod 模板，再集中开始滚动更新。暂停期间的模板修改不会立即开始新的滚动更新，直到 Deployment 恢复。GitOps 控制器或流水线还可能操作 Deployment，必须与对应工具单独协调。暂停本身不会停止 Pod 上的流量，也不会撤销客户端已经感受到的变更。

处于暂停状态的 Deployment 必须恢复后才能回滚。先查看暂停期间积累了哪些模板修改，因为恢复可能触发这些修改的滚动更新。和发布负责人确认恢复目标和执行顺序。出现故障时，先查哪些 ReplicaSet 正在提供端点，以及已有的变更。看到 `ProgressDeadlineExceeded` 时，记录状态再排查原因。Kubernetes 将状态报告给客户端和其他控制器，状态本身不会触发自动回滚。

## 分别验证控制器收敛和应用恢复

执行撤销后，在同一上下文和命名空间监视 Deployment。按工单核对期望、已更新和可用副本数。查看当前模板的镜像字段，不能认为回滚后修订编号仍等于旧编号。恢复曾记录为修订版本 11 的模板后，当前历史可以显示一个更高的编号。如果镜像使用可变标签，核对运行 Pod 使用的镜像摘要能更准确地验证实际运行的构件。

如果进度监视超时，检查 Deployment 的当前条件，确认返回的 Pod 能启动并就绪。比如，注册表可能已删除以前批准的镜像。原发布记录中的摘要可以帮助确认缺失的构件。调整探针不能让不存在的镜像运行。应按注册表流程恢复构件，或与发布负责人协调另一个兼容版本。

需要的 Pod 全部可用后，发送故障前同样的测试订单。记录请求路径、结果和时间，避免在工单中复制客户信息。确认交付源已经体现恢复后的模板，并确认流水线不会下一次又上线错误版本。期望配置、实际部署和应用功能应当分别验证。

:::exam-lens 按目标选择命令
用 `history --revision` 查看保存的模板，用 `undo --to-revision` 重新应用它，用 `status` 观察收敛。在目标命名空间确认结果模板和副本状态。恢复 ConfigMap 值或数据库状态需要另行处理。
:::
